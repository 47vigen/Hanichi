// Package server wires the module handlers into one HTTP handler.
package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	oapimw "github.com/oapi-codegen/nethttp-middleware"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/crypto"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/filestore"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/aisettings"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/assessment"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/chat"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/comments"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/health"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/learner"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/mcp"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/notifications"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/plan"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/podcast"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/practice"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/profile"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/progress"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/projects"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/reader"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/social"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/starters"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/teams"
	"github.com/mahtifarahani/hanichi/backend/internal/realtime"
)

// handlers composes every module's handler into api.StrictServerInterface.
// Add a module by embedding its *<Name>Handler here.
type handlers struct {
	*health.HealthHandler
	*auth.AuthHandler
	*profile.ProfileHandler
	*aisettings.AISettingsHandler
	*projects.ProjectsHandler
	*assessment.AssessmentHandler
	*plan.PlanHandler
	*podcast.PodcastHandler
	*reader.ReaderHandler
	*teams.TeamsHandler
	*practice.PracticeHandler
	*progress.ProgressHandler
	*learner.LearnerHandler
	*starters.StartersHandler
	*mcp.MCPHandler
	*social.SocialHandler
	*chat.ChatHandler
	*comments.CommentsHandler
	*notifications.NotificationsHandler
}

var _ api.StrictServerInterface = handlers{}

type Server struct {
	Handler http.Handler
	Auth    *auth.Service
	// Hub holds this process's WebSocket connections (GET /api/ws).
	Hub  *realtime.Hub
	pool *pgxpool.Pool
}

// StartRealtime starts the Postgres LISTEN loop that feeds the hub; it stops when ctx ends.
// The API server calls it once at startup. Without it sockets still connect and answer pings,
// but events published by REST handlers or the worker are not delivered.
func (s *Server) StartRealtime(ctx context.Context) {
	go s.Hub.Listen(ctx, s.pool)
}

func New(cfg config.Config, pool *pgxpool.Pool, log *slog.Logger) (*Server, error) {
	q := sqlc.New(pool)

	authSvc, err := auth.NewService(q, cfg.SessionTTL)
	if err != nil {
		return nil, err
	}

	keys, err := crypto.NewKeyring(cfg.AIMasterKey)
	if err != nil {
		return nil, err
	}
	aiSvc, err := ai.NewService(q, keys, cfg.AI)
	if err != nil {
		return nil, err
	}

	inserter, err := jobs.NewInserter(pool, log)
	if err != nil {
		return nil, err
	}
	projectsSvc := projects.NewService(pool, inserter, filestore.Store{Dir: cfg.UploadDir}, log,
		projects.WithDiscovery(aiSvc, nil, ""))

	progressSvc := progress.NewService(pool)
	learnerSvc := learner.NewService(pool, inserter, aiSvc)
	assessmentSvc := assessment.NewService(pool, inserter, aiSvc)
	planSvc := plan.NewService(pool, inserter, aiSvc)
	practiceSvc := practice.NewService(pool, inserter, aiSvc)
	mcpSvc := mcp.NewService(pool, aiSvc, inserter, cfg.PublicBaseURL)
	hub := realtime.NewHub(log)
	hub.Unread = func(ctx context.Context, userID uuid.UUID) (api.UnreadCounts, error) {
		return notifications.Counts(ctx, pool, userID)
	}
	hub.LoadMessage = func(ctx context.Context, id uuid.UUID) (api.ChatMessage, error) {
		return chat.LoadMessage(ctx, pool, id)
	}
	hub.OriginPatterns = originPatterns(cfg.PublicBaseURL)
	impl := handlers{
		LearnerHandler:    learner.NewHandler(learnerSvc),
		StartersHandler:   starters.NewHandler(starters.NewService(pool, inserter, aiSvc)),
		MCPHandler:        mcp.NewHandler(mcpSvc),
		HealthHandler:     health.NewHandler(pool),
		AuthHandler:       auth.NewHandler(authSvc, auth.Cookies{Secure: cfg.CookieSecure, TTL: cfg.SessionTTL}),
		ProfileHandler:    profile.NewHandler(profile.NewService(q)),
		AISettingsHandler: aisettings.NewHandler(aiSvc, ai.NewPersonaService(pool), log),
		ProjectsHandler:   projects.NewHandler(projectsSvc),
		AssessmentHandler: assessment.NewHandler(assessmentSvc),
		PodcastHandler:    podcast.NewHandler(podcast.NewService(pool, inserter, aiSvc, keys, cfg.TTSURL, cfg.UploadDir)),
		PlanHandler:       plan.NewHandler(planSvc),
		TeamsHandler:      teams.NewHandler(teams.NewService(pool, inserter, cfg.PublicBaseURL)),
		ReaderHandler:     reader.NewHandler(reader.NewService(pool, inserter, aiSvc)),
		PracticeHandler:   practice.NewHandler(practiceSvc),
		ProgressHandler:   progress.NewHandler(progressSvc),
		SocialHandler:     social.NewHandler(social.NewService(pool, progressSvc)),
		ChatHandler:       chat.NewHandler(chat.NewService(pool)),
		CommentsHandler:   comments.NewHandler(comments.NewService(pool)),

		NotificationsHandler: notifications.NewHandler(notifications.NewService(pool)),
	}

	strict := api.NewStrictHandlerWithOptions(impl, []api.StrictMiddlewareFunc{social.PublicProfileHeaders, podcast.AudioRequest}, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			log.ErrorContext(r.Context(), "handler error", "err", err, "path", requestLogPath(r.URL.Path))
			writeError(w, http.StatusInternalServerError, "internal", "خطای داخلی سرور.")
		},
	})

	spec, err := api.GetSwagger()
	if err != nil {
		return nil, err
	}

	// Routes under /api: validated against the spec, then dispatched to the strict handlers.
	apiRouter := chi.NewRouter()
	apiRouter.Use(auth.Middleware(authSvc))
	apiRouter.Use(limitUploadBody)
	apiRouter.Use(oapimw.OapiRequestValidatorWithOptions(spec, &oapimw.Options{
		// The validator would parse the whole multipart body in memory. The upload handler
		// streams and validates the file itself; path parameters are still checked by the router.
		Skipper: projects.IsPDFUpload,
		Options: openapi3filter.Options{
			// Sessions are resolved by auth.Middleware; handlers enforce them.
			AuthenticationFunc: func(context.Context, *openapi3filter.AuthenticationInput) error { return nil },
		},
		ErrorHandlerWithOpts: apiValidationError,
	}))
	apiRouter.Use(plan.ManualStepPosition)
	apiRouter.Use(teams.TeamDescriptionField)
	api.HandlerWithOptions(strict, api.ChiServerOptions{
		BaseRouter: apiRouter,
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		},
	})

	root := chi.NewRouter()
	root.Use(middleware.RequestID, middleware.RealIP, requestLogger(log), middleware.Recoverer)
	root.Get("/api/docs", swaggerUI)
	root.Get("/api/openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(spec)
	})
	root.Handle("/mcp", mcp.StreamHandler(mcpSvc, mcp.Services{
		Projects: projectsSvc, Learner: learnerSvc, Assessment: assessmentSvc,
		Plan: planSvc, Practice: practiceSvc, Progress: progressSvc,
	}, log))
	// The WebSocket is a raw route outside the OpenAPI spec; it authenticates with the session cookie.
	root.With(auth.Middleware(authSvc)).Get("/api/ws", hub.Handler())
	root.Mount("/api", apiRouter)

	return &Server{Handler: root, Auth: authSvc, Hub: hub, pool: pool}, nil
}

// originPatterns lets the public site's host (with port) open WebSockets even when a proxy rewrites Host.
func originPatterns(publicBaseURL string) []string {
	u, err := url.Parse(publicBaseURL)
	if err != nil || u.Host == "" {
		return nil
	}
	return []string{u.Host}
}

// limitUploadBody caps the size of a PDF upload request before anything reads it.
func limitUploadBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if projects.IsPDFUpload(r) {
			r.Body = http.MaxBytesReader(w, r.Body, projects.MaxUploadBody)
		}
		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(api.Error{Code: code, Message: message})
}

func requestLogPath(path string) string {
	if rest, ok := strings.CutPrefix(path, "/api/invites/"); ok {
		if _, suffix, found := strings.Cut(rest, "/"); found && suffix == "accept" {
			return "/api/invites/{token}/accept"
		}
		return "/api/invites/{token}"
	}
	return path
}

func requestLogger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			log.InfoContext(r.Context(), "http",
				"method", r.Method, "path", requestLogPath(r.URL.Path), "status", ww.Status(),
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", middleware.GetReqID(r.Context()))
		})
	}
}

const swaggerHTML = `<!doctype html>
<html><head><meta charset="utf-8"><title>Hanichi API</title>
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui.css"></head>
<body><div id="ui"></div>
<script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
<script>SwaggerUIBundle({url: "/api/openapi.json", dom_id: "#ui"})</script>
</body></html>`

func swaggerUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(swaggerHTML))
}
