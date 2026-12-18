// Package projects implements learning projects, their sources and documents.
package projects

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/filestore"
	"github.com/mahtifarahani/hanichi/backend/internal/ingest"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

var (
	// ErrNotFound covers rows that do not exist and rows that belong to someone else.
	ErrNotFound = errors.New("projects: not found")
	// ErrNotFailed is returned when retrying a source that is not in the failed state.
	ErrNotFailed = errors.New("projects: source is not failed")
)

// ValidationError carries a Persian message that is safe to show to the user.
type ValidationError struct{ Code, Message string }

func (e *ValidationError) Error() string { return e.Message }

func invalid(code, msg string) error { return &ValidationError{Code: code, Message: msg} }

// Service holds the project logic. Every method takes the signed-in user's id and
// only ever touches that user's rows.
type Service struct {
	pool      *pgxpool.Pool
	q         *sqlc.Queries
	jobs      jobs.Enqueuer
	uploads   filestore.Store
	log       *slog.Logger
	discovery sourceDiscovery
}

func NewService(pool *pgxpool.Pool, enq jobs.Enqueuer, store filestore.Store, log *slog.Logger, options ...func(*Service)) *Service {
	s := &Service{pool: pool, q: sqlc.New(pool), jobs: enq, uploads: store, log: log}
	for _, option := range options {
		option(s)
	}
	s.discovery.setDefaults()
	return s
}

func (s *Service) inTx(ctx context.Context, fn func(q *sqlc.Queries, tx pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := fn(s.q.WithTx(tx), tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// --- projects ---

// Create starts a project from the goal. A goal that is one URL also becomes a crawled URL source.
// When roadmapText is supplied, it is stored verbatim as the project's roadmap source in the same transaction.
func (s *Service) Create(ctx context.Context, userID uuid.UUID, in api.ProjectCreate) (api.Project, error) {
	goal := strings.TrimSpace(ingest.Clean(in.Goal))
	if goal == "" {
		return api.Project{}, invalid("invalid_goal", "هدف یادگیری را بنویسید.")
	}
	if utf8.RuneCountInString(goal) > 2000 {
		return api.Project{}, invalid("invalid_goal", "هدف یادگیری باید حداکثر ۲۰۰۰ نویسه باشد؛ برای نقشهٔ راه کامل از بخش «نقشهٔ راه» استفاده کنید.")
	}
	urgency, importance, err := projectPriorities(in.Urgency, in.Importance)
	if err != nil {
		return api.Project{}, err
	}
	dailyMin, daysPerWk, targetDate, err := validateSchedule(in.DailyMinutes, in.StudyDaysPerWeek, in.TargetDate)
	if err != nil {
		return api.Project{}, err
	}
	var roadmapBody, roadmapTitle string
	if in.RoadmapText != nil {
		roadmapBody = strings.TrimSpace(ingest.Clean(*in.RoadmapText))
		if utf8.RuneCountInString(roadmapBody) > 100000 {
			return api.Project{}, invalid("invalid_roadmap", "متن نقشهٔ راه بیش از حد طولانی است (حداکثر ۱۰۰ هزار نویسه).")
		}
		if in.RoadmapTitle != nil {
			roadmapTitle = oneLine(*in.RoadmapTitle)
		}
		if roadmapTitle == "" && roadmapBody != "" {
			roadmapTitle = "نقشهٔ راه پروژه"
		}
	}
	var id uuid.UUID
	err = s.inTx(ctx, func(q *sqlc.Queries, tx pgx.Tx) error {
		p, err := q.CreateProject(ctx, sqlc.CreateProjectParams{
			UserID: userID, Title: DeriveTitle(goal), Goal: goal, Urgency: urgency, Importance: importance,
			DailyMinutes: dailyMin, StudyDaysPerWeek: daysPerWk, TargetDate: targetDate,
		})
		if err != nil {
			return err
		}
		id = p.ID
		if roadmapBody != "" {
			if err := s.newSource(ctx, q, tx, sqlc.CreateSourceParams{
				ProjectID: id, UserID: userID, Kind: "text", Role: text("roadmap"),
				Title: roadmapTitle, RawText: text(roadmapBody),
			}); err != nil {
				return err
			}
		}
		if u, ok := GoalURL(goal); ok {
			if err := s.newSource(ctx, q, tx, sqlc.CreateSourceParams{
				ProjectID: id, UserID: userID, Kind: "url", Role: text("reference"), Title: URLSourceTitle(u),
				Url: text(u.String()), Crawl: true,
			}); err != nil {
				return err
			}
		}
		return s.jobs.EnqueueTitle(ctx, tx, userID, id)
	})
	if err != nil {
		return api.Project{}, err
	}
	return s.Get(ctx, userID, id)
}

// newSource inserts a source and its ingestion job in the caller's transaction.
func (s *Service) newSource(ctx context.Context, q *sqlc.Queries, tx pgx.Tx, p sqlc.CreateSourceParams) error {
	id, err := q.CreateSource(ctx, p)
	if err != nil {
		return err
	}
	return s.jobs.EnqueueIngest(ctx, tx, p.UserID, id)
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]api.ProjectSummary, error) {
	rows, err := s.q.ListProjects(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]api.ProjectSummary, len(rows))
	for i, r := range rows {
		out[i] = api.ProjectSummary{
			Id: r.ID, Title: r.Title, Goal: r.Goal, Status: api.ProjectStatus(r.Status),
			Pinned: r.PinnedAt != nil, Urgency: api.PriorityLevel(r.Urgency), Importance: api.PriorityLevel(r.Importance),
			DailyMinutes: intPtr(r.DailyMinutes), StudyDaysPerWeek: intPtr(r.StudyDaysPerWeek), TargetDate: datePtr(r.TargetDate),
			SourceCount: int(r.SourceCount), DocumentCount: int(r.DocumentCount), HasRoadmap: r.HasRoadmap,
			CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		}
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (api.Project, error) {
	p, err := s.q.GetProject(ctx, sqlc.GetProjectParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Project{}, ErrNotFound
	}
	if err != nil {
		return api.Project{}, err
	}
	rows, err := s.q.ListSources(ctx, sqlc.ListSourcesParams{ProjectID: id, UserID: userID})
	if err != nil {
		return api.Project{}, err
	}
	sources := make([]api.Source, len(rows))
	for i, r := range rows {
		sources[i] = toSource(r.ID, r.Kind, r.Role, r.Title, r.Url, r.Status, r.Error, r.Progress, r.CreatedAt, r.DocumentCount)
	}
	return api.Project{
		Id: p.ID, Title: p.Title, Goal: p.Goal, Status: api.ProjectStatus(p.Status),
		Pinned: p.PinnedAt != nil, Urgency: api.PriorityLevel(p.Urgency), Importance: api.PriorityLevel(p.Importance),
		DailyMinutes: intPtr(p.DailyMinutes), StudyDaysPerWeek: intPtr(p.StudyDaysPerWeek), TargetDate: datePtr(p.TargetDate),
		SourceCount: int(p.SourceCount), DocumentCount: int(p.DocumentCount), HasRoadmap: p.HasRoadmap,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, Sources: sources,
	}, nil
}

// Update changes the project's metadata. A new title is the user's own from then on.
func (s *Service) Update(ctx context.Context, userID, id uuid.UUID, in api.ProjectUpdate) (api.Project, error) {
	urgency, importance, err := projectPriorities(in.Urgency, in.Importance)
	if err != nil {
		return api.Project{}, err
	}
	dailyMin, daysPerWk, targetDate, err := validateSchedule(in.DailyMinutes, in.StudyDaysPerWeek, in.TargetDate)
	if err != nil {
		return api.Project{}, err
	}
	arg := sqlc.UpdateProjectParams{
		ID: id, UserID: userID, Urgency: urgency, Importance: importance,
		DailyMinutes: dailyMin, StudyDaysPerWeek: daysPerWk, TargetDate: targetDate,
	}
	if in.ClearTargetDate != nil && *in.ClearTargetDate {
		arg.ClearTargetDate = pgtype.Bool{Bool: true, Valid: true}
	}
	if in.Pinned != nil {
		arg.Pinned = pgtype.Bool{Bool: *in.Pinned, Valid: true}
	}
	if in.Title != nil {
		t := oneLine(*in.Title)
		if t == "" {
			return api.Project{}, invalid("invalid_title", "عنوان نمی‌تواند خالی باشد.")
		}
		arg.Title = pgtype.Text{String: t, Valid: true}
	}
	if in.Goal != nil {
		g := strings.TrimSpace(ingest.Clean(*in.Goal))
		if g == "" {
			return api.Project{}, invalid("invalid_goal", "هدف یادگیری نمی‌تواند خالی باشد.")
		}
		if utf8.RuneCountInString(g) > 2000 {
			return api.Project{}, invalid("invalid_goal", "هدف یادگیری باید حداکثر ۲۰۰۰ نویسه باشد.")
		}
		arg.Goal = pgtype.Text{String: g, Valid: true}
	}
	if _, err := s.q.UpdateProject(ctx, arg); errors.Is(err, pgx.ErrNoRows) {
		return api.Project{}, ErrNotFound
	} else if err != nil {
		return api.Project{}, err
	}
	return s.Get(ctx, userID, id)
}

func projectPriorities(urgency, importance *api.PriorityLevel) (pgtype.Text, pgtype.Text, error) {
	var u, i pgtype.Text
	if urgency != nil {
		if !urgency.Valid() {
			return u, i, invalid("invalid_urgency", "فوریت پروژه معتبر نیست.")
		}
		u = text(string(*urgency))
	}
	if importance != nil {
		if !importance.Valid() {
			return u, i, invalid("invalid_importance", "اهمیت پروژه معتبر نیست.")
		}
		i = text(string(*importance))
	}
	return u, i, nil
}

// Delete removes the project, everything under it, and its uploaded files.
func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	var files []string
	err := s.inTx(ctx, func(q *sqlc.Queries, _ pgx.Tx) error {
		paths, err := q.ListProjectUploadPaths(ctx, sqlc.ListProjectUploadPathsParams{ProjectID: id, UserID: userID})
		if err != nil {
			return err
		}
		for _, p := range paths {
			files = append(files, p.String)
		}
		n, err := q.DeleteProject(ctx, sqlc.DeleteProjectParams{ID: id, UserID: userID})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.removeFiles(files)
	return nil
}

func (s *Service) removeFiles(rels []string) {
	if err := s.uploads.Remove(rels...); err != nil {
		// The rows are gone already; an orphaned file is only wasted disk.
		s.log.Warn("remove uploaded files", "err", err)
	}
}

// --- sources ---

// AddSource adds a URL or a pasted text and queues its ingestion.
func (s *Service) AddSource(ctx context.Context, userID, projectID uuid.UUID, in api.SourceCreate) (api.Source, error) {
	title := ""
	if in.Title != nil {
		title = oneLine(*in.Title)
	}
	role := "reference"
	if in.Role != nil && *in.Role != "" {
		if *in.Role != api.SourceRoleReference && *in.Role != api.SourceRoleRoadmap {
			return api.Source{}, invalid("invalid_source", "نقش منبع معتبر نیست.")
		}
		role = string(*in.Role)
	}
	arg := sqlc.CreateSourceParams{ProjectID: projectID, UserID: userID, Role: text(role)}
	switch in.Kind {
	case api.SourceCreateKindUrl:
		if in.Url == nil {
			return api.Source{}, invalid("invalid_source", "نشانی (URL) را وارد کنید.")
		}
		u, err := ingest.ParseStartURL(*in.Url)
		if err != nil || len(*in.Url) > 2000 {
			return api.Source{}, invalid("invalid_source", "نشانی باید یک لینک معتبر http یا https باشد.")
		}
		if title == "" {
			title = URLSourceTitle(u)
		}
		arg.Kind, arg.Url, arg.Title = "url", text(u.String()), title
		arg.Crawl = in.Crawl == nil || *in.Crawl
	case api.SourceCreateKindText:
		body := ""
		if in.Text != nil {
			body = strings.TrimSpace(ingest.Clean(*in.Text))
		}
		if body == "" {
			return api.Source{}, invalid("invalid_source", "متن را وارد کنید.")
		}
		if title == "" {
			title = TextSourceTitle(body)
		}
		arg.Kind, arg.RawText, arg.Title = "text", text(body), title
	default:
		return api.Source{}, invalid("invalid_source", "نوع منبع معتبر نیست.")
	}
	return s.createSource(ctx, userID, projectID, arg)
}

// AddPDF registers an uploaded file (already stored at rel) and queues its ingestion.
func (s *Service) AddPDF(ctx context.Context, userID, projectID uuid.UUID, title, rel string) (api.Source, error) {
	return s.createSource(ctx, userID, projectID, sqlc.CreateSourceParams{
		ProjectID: projectID, UserID: userID, Kind: "pdf", Role: text("reference"), Title: title, FilePath: text(rel),
	})
}

func (s *Service) createSource(ctx context.Context, userID, projectID uuid.UUID, arg sqlc.CreateSourceParams) (api.Source, error) {
	var id uuid.UUID
	err := s.inTx(ctx, func(q *sqlc.Queries, tx pgx.Tx) error {
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: projectID, UserID: userID}); errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if arg.Role.String == "roadmap" {
			if err := q.DemoteProjectRoadmapSources(ctx, sqlc.DemoteProjectRoadmapSourcesParams{ProjectID: projectID, UserID: userID}); err != nil {
				return err
			}
		}
		var err error
		if id, err = q.CreateSource(ctx, arg); err != nil {
			return err
		}
		if err := q.TouchProject(ctx, sqlc.TouchProjectParams{ID: projectID, UserID: userID}); err != nil {
			return err
		}
		return s.jobs.EnqueueIngest(ctx, tx, userID, id)
	})
	if isForeignKeyViolation(err) {
		err = ErrNotFound // the project was deleted meanwhile
	}
	if err != nil {
		return api.Source{}, err
	}
	return s.source(ctx, userID, projectID, id)
}

func (s *Service) source(ctx context.Context, userID, projectID, id uuid.UUID) (api.Source, error) {
	r, err := s.q.GetSource(ctx, sqlc.GetSourceParams{ID: id, ProjectID: projectID, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Source{}, ErrNotFound
	}
	if err != nil {
		return api.Source{}, err
	}
	return toSource(r.ID, r.Kind, r.Role, r.Title, r.Url, r.Status, r.Error, r.Progress, r.CreatedAt, r.DocumentCount), nil
}

// ProjectExists reports whether the project exists and is the user's.
func (s *Service) ProjectExists(ctx context.Context, userID, id uuid.UUID) error {
	if _, err := s.q.GetProject(ctx, sqlc.GetProjectParams{ID: id, UserID: userID}); errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	} else {
		return err
	}
}

func (s *Service) DeleteSource(ctx context.Context, userID, projectID, id uuid.UUID) error {
	var file pgtype.Text
	err := s.inTx(ctx, func(q *sqlc.Queries, _ pgx.Tx) error {
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: projectID, UserID: userID}); errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		var err error
		file, err = q.GetSourceFile(ctx, sqlc.GetSourceFileParams{ID: id, ProjectID: projectID, UserID: userID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		n, err := q.DeleteSource(ctx, sqlc.DeleteSourceParams{ID: id, ProjectID: projectID, UserID: userID})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return q.TouchProject(ctx, sqlc.TouchProjectParams{ID: projectID, UserID: userID})
	})
	if err != nil {
		return err
	}
	if file.Valid {
		s.removeFiles([]string{file.String})
	}
	return nil
}

// RetrySource queues a failed source again.
func (s *Service) RetrySource(ctx context.Context, userID, projectID, id uuid.UUID) (api.Source, error) {
	err := s.inTx(ctx, func(q *sqlc.Queries, tx pgx.Tx) error {
		if _, err := q.GetSource(ctx, sqlc.GetSourceParams{ID: id, ProjectID: projectID, UserID: userID}); errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		n, err := q.RequeueFailedSource(ctx, sqlc.RequeueFailedSourceParams{ID: id, ProjectID: projectID, UserID: userID})
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFailed
		}
		return s.jobs.EnqueueIngest(ctx, tx, userID, id)
	})
	if err != nil {
		return api.Source{}, err
	}
	return s.source(ctx, userID, projectID, id)
}

// --- documents ---

func (s *Service) ListDocuments(ctx context.Context, userID, projectID uuid.UUID) ([]api.DocumentSummary, error) {
	if err := s.ProjectExists(ctx, userID, projectID); err != nil {
		return nil, err
	}
	rows, err := s.q.ListDocuments(ctx, sqlc.ListDocumentsParams{ProjectID: projectID, UserID: userID})
	if err != nil {
		return nil, err
	}
	out := make([]api.DocumentSummary, len(rows))
	for i, r := range rows {
		out[i] = api.DocumentSummary{
			Id: r.ID, SourceId: r.SourceID, Title: r.Title, Url: textPtr(r.Url),
			Position: int(r.Position), CharCount: int(r.CharCount), Lang: textPtr(r.Lang),
		}
	}
	return out, nil
}

func (s *Service) GetDocument(ctx context.Context, userID, id uuid.UUID) (api.Document, error) {
	r, err := s.q.GetDocument(ctx, sqlc.GetDocumentParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Document{}, ErrNotFound
	}
	if err != nil {
		return api.Document{}, err
	}
	return api.Document{
		Id: r.ID, SourceId: r.SourceID, Title: r.Title, Url: textPtr(r.Url),
		Position: int(r.Position), CharCount: int(r.CharCount), Lang: textPtr(r.Lang),
		Format: api.Markdown, Content: r.Content,
	}, nil
}

// --- helpers ---

func toSource(id uuid.UUID, kind, role, title string, u pgtype.Text, status string, errMsg, progress pgtype.Text, createdAt time.Time, docs int32) api.Source {
	if role == "" {
		role = "reference"
	}
	return api.Source{
		Id: id, Kind: api.SourceKind(kind), Role: api.SourceRole(role), Title: title, Url: textPtr(u), Status: api.SourceStatus(status),
		Error: textPtr(errMsg), Progress: textPtr(progress), DocumentCount: int(docs), CreatedAt: createdAt,
	}
}

func validateSchedule(daily, daysPerWk *int, target *openapi_types.Date) (pgtype.Int4, pgtype.Int4, *time.Time, error) {
	var dm, dp pgtype.Int4
	var td *time.Time
	if daily != nil {
		if *daily < 15 || *daily > 360 {
			return dm, dp, td, invalid("invalid_schedule", "زمان مطالعهٔ روزانه باید بین ۱۵ تا ۳۶۰ دقیقه باشد.")
		}
		dm = pgtype.Int4{Int32: int32(*daily), Valid: true}
	}
	if daysPerWk != nil {
		if *daysPerWk < 1 || *daysPerWk > 7 {
			return dm, dp, td, invalid("invalid_schedule", "تعداد روزهای مطالعه در هفته باید بین ۱ تا ۷ باشد.")
		}
		dp = pgtype.Int4{Int32: int32(*daysPerWk), Valid: true}
	}
	if target != nil && !target.Time.IsZero() {
		t := target.Time
		td = &t
	}
	return dm, dp, td, nil
}

func intPtr(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}

func datePtr(d *time.Time) *openapi_types.Date {
	if d == nil {
		return nil
	}
	return &openapi_types.Date{Time: *d}
}

func text(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(ingest.Clean(s)), " ")
	if utf8.RuneCountInString(s) > sourceTitleRunes {
		s = string([]rune(s)[:sourceTitleRunes])
	}
	return s
}

func isForeignKeyViolation(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23503"
}
