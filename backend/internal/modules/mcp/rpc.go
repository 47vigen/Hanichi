package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/assessment"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/projects"
)

const protocolVersion = "2025-06-18"
const memoryURI = "hanichi://learner/memory"
const planURIPrefix = "hanichi://projects/"

const serverInstructions = "You are connected to Hanichi (هنی‌چی), a Persian personal learning coach. " +
	"CRITICAL — Agent generation loop: when the user has no server AI model configured (or is in agent mode), the server CANNOT run AI generations on its own. " +
	"Any AI-backed step — start_assessment (mapping), submit_assessment (questioning / grading), start_plan (generating), prepare_ahead (lessons / quizzes / cards / exercises) — queues an agent job and waits in a loading state until YOU complete it. " +
	"Whenever an assessment is in status mapping/questioning/grading, a plan is in status generating, or after calling create_project/start_assessment/submit_assessment/start_plan/prepare_ahead, ALWAYS call list_agent_jobs, then for each pending job call get_agent_job (to claim it and read instructions, input, and exact jsonSchema), generate the answer yourself, and call submit_agent_job. Repeat until no pending jobs remain for that flow, then re-read get_assessment or get_plan. Never sit polling get_assessment without checking list_agent_jobs. " +
	"Project creation rules: BEFORE calling create_project, ask the user how urgent (urgency: low|normal|high) and how important (importance: low|normal|high) the project is unless they already told you. Keep `goal` concise (1-2 short sentences, ideally under 220 characters) — do NOT dump a full multi-phase syllabus into `goal`. Use add_source to attach documentation URLs or study notes to a project."

type streamHandler struct {
	svc      *Service
	services Services
	log      *slog.Logger
	origin   string
	tools    []tool
}

// StreamHandler serves stateless Streamable HTTP with one JSON response per POST.
func StreamHandler(svc *Service, services Services, log *slog.Logger) http.Handler {
	endpoint, _ := url.Parse(svc.url)
	var origin string
	if endpoint != nil {
		origin = endpoint.Scheme + "://" + endpoint.Host
	}
	return &streamHandler{svc: svc, services: services, log: log, origin: origin, tools: toolsFor(svc, services)}
}

type rpcRequest struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

func (h *streamHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if origin := r.Header.Get("Origin"); origin != "" && !strings.EqualFold(origin, h.origin) {
		http.Error(w, "Forbidden origin", http.StatusForbidden)
		return
	}
	scheme, secret, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		secret = ""
	}
	token, err := h.svc.authenticate(r.Context(), secret)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		w.Header().Set("WWW-Authenticate", `Bearer realm="hanichi"`)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	case errors.Is(err, errRateLimit):
		w.Header().Set("Retry-After", "60")
		http.Error(w, "Too many requests", http.StatusTooManyRequests)
		return
	case err != nil:
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if version := r.Header.Get("MCP-Protocol-Version"); version != "" && version != protocolVersion {
		http.Error(w, "Unsupported protocol version", http.StatusBadRequest)
		return
	}
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}
	if !acceptsJSON(r.Header.Get("Accept")) {
		http.Error(w, "Client must accept application/json", http.StatusNotAcceptable)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024*1024))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
			return
		}
		writeRPC(w, http.StatusBadRequest, nil, nil, &rpcError{-32700, "Parse error"})
		return
	}
	if !json.Valid(body) {
		writeRPC(w, http.StatusBadRequest, nil, nil, &rpcError{-32700, "Parse error"})
		return
	}
	var req rpcRequest
	if err := json.Unmarshal(body, &req); err != nil || req.Version != "2.0" || req.Method == "" {
		writeRPC(w, http.StatusBadRequest, nil, nil, &rpcError{-32600, "Invalid request"})
		return
	}
	if len(req.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if !validRPCID(req.ID) {
		writeRPC(w, http.StatusBadRequest, nil, nil, &rpcError{-32600, "Invalid request ID"})
		return
	}
	result, rpcErr := h.dispatch(r.Context(), token, req)
	writeRPC(w, http.StatusOK, req.ID, result, rpcErr)
}

func acceptsJSON(header string) bool {
	if header == "" {
		return true
	}
	for part := range strings.SplitSeq(header, ",") {
		media, params, err := mime.ParseMediaType(strings.TrimSpace(part))
		if err == nil && params["q"] != "0" && (media == "application/json" || media == "application/*" || media == "*/*") {
			return true
		}
	}
	return false
}

func validRPCID(id json.RawMessage) bool {
	var number json.Number
	var name string
	return id[0] == '"' && json.Unmarshal(id, &name) == nil ||
		json.Unmarshal(id, &number) == nil && number != "" && !strings.ContainsAny(string(number), ".eE")
}

func writeRPC(w http.ResponseWriter, status int, id json.RawMessage, result any, err *rpcError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(rpcResponse{Version: "2.0", ID: id, Result: result, Error: err})
}

func allowed(token sqlc.FindMCPTokenRow, scope api.McpScope) bool {
	return slices.Contains(token.Scopes, string(scope))
}

func (h *streamHandler) dispatch(ctx context.Context, token sqlc.FindMCPTokenRow, req rpcRequest) (any, *rpcError) {
	switch req.Method {
	case "initialize", "ping", "tools/list", "tools/call", "prompts/list", "prompts/get", "resources/list", "resources/templates/list", "resources/read":
		h.log.InfoContext(ctx, "MCP request", "token_id", token.ID, "user_id", token.UserID, "method", req.Method)
	}
	var named struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
		URI       string          `json:"uri"`
	}
	if len(req.Params) != 0 {
		params := bytes.TrimSpace(req.Params)
		if len(params) == 0 || params[0] != '{' || json.Unmarshal(params, &named) != nil {
			return nil, &rpcError{-32602, "Invalid params"}
		}
	}

	switch req.Method {
	case "initialize":
		base := h.svc.appBaseURL()
		instructions := serverInstructions +
			" Reference links: ALWAYS include the direct Hanichi page link in your reply whenever you create a project, start/update/complete an assessment, generate a plan/step/lesson/quiz/exercise/cards, or call submit_agent_job (use `pageUrl` returned by submit_agent_job/get_agent_job or construct it from " + base + "): " +
			"Today=" + base + "/, Project/Plan=" + base + "/projects/{projectId}, Step=" + base + "/projects/{projectId}?step={stepId}, Assessment=" + base + "/projects/{projectId}/assessment, Task/Lesson=" + base + "/tasks/{taskId}, Quiz=" + base + "/projects/{projectId}/quiz, Flashcards=" + base + "/projects/{projectId}/cards, Exercise=" + base + "/exercises/{exerciseId}, Memory=" + base + "/memory."
		return schema{"protocolVersion": protocolVersion, "serverInfo": schema{"name": "hanichi", "version": "1.0.0"},
			"capabilities": schema{"tools": schema{}, "prompts": schema{}, "resources": schema{}},
			"instructions": instructions}, nil
	case "ping":
		return schema{}, nil
	case "tools/list":
		visible := []tool{}
		for _, t := range h.tools {
			if allowed(token, t.scope) {
				visible = append(visible, t)
			}
		}
		return schema{"tools": visible}, nil
	case "tools/call":
		for _, t := range h.tools {
			if t.Name != named.Name {
				continue
			}
			if !allowed(token, t.scope) {
				return toolError("این توکن دسترسی لازم برای اجرای ابزار را ندارد."), nil
			}
			result, err := t.run(ctx, token.UserID, named.Arguments)
			h.log.InfoContext(ctx, "MCP tool call", "token_id", token.ID, "user_id", token.UserID, "tool", t.Name, "success", err == nil)
			if err != nil {
				return toolError(publicToolError(err)), nil
			}
			raw, err := json.Marshal(result)
			if err != nil {
				return nil, &rpcError{-32603, "Internal error"}
			}
			out := schema{"content": []schema{{"type": "text", "text": string(raw)}}}
			if len(raw) > 0 && raw[0] == '{' {
				out["structuredContent"] = json.RawMessage(raw)
			}
			return out, nil
		}
		return nil, &rpcError{-32602, "Unknown tool"}
	case "prompts/list":
		prompts := []prompt{}
		for _, p := range promptDefinitions {
			if p.allowed(token) {
				prompts = append(prompts, p)
			}
		}
		return schema{"prompts": prompts}, nil
	case "prompts/get":
		return getPrompt(token, named.Name, named.Arguments)
	case "resources/list":
		resources := []schema{}
		if allowed(token, api.McpScopeRead) {
			resources = append(resources, schema{"name": "Learner memory", "uri": memoryURI, "mimeType": "application/json"})
		}
		return schema{"resources": resources}, nil
	case "resources/templates/list":
		templates := []schema{}
		if allowed(token, api.McpScopeRead) {
			templates = append(templates, schema{"name": "Project plan", "uriTemplate": planURIPrefix + "{projectId}/plan", "mimeType": "application/json"})
		}
		return schema{"resourceTemplates": templates}, nil
	case "resources/read":
		return h.resource(ctx, token, named.URI)
	default:
		return nil, &rpcError{-32601, "Method not found"}
	}
}

func toolError(message string) schema {
	return schema{"isError": true, "content": []schema{{"type": "text", "text": message}}}
}

func publicToolError(err error) string {
	var projectError *projects.ValidationError
	var assessmentConflict *assessment.ConflictError
	var assessmentInput *assessment.ValidationError
	var public interface{ ToolMessage() string }
	switch {
	case errors.As(err, &public):
		return public.ToolMessage()
	case errors.Is(err, pgx.ErrNoRows):
		return "مورد درخواستی پیدا نشد."
	case errors.Is(err, errToolArguments), errors.Is(err, errAgentOutput), errors.Is(err, errAgentClosed),
		errors.Is(err, errTimeZone), errors.Is(err, errPrepareDays),
		errors.As(err, &projectError), errors.As(err, &assessmentConflict), errors.As(err, &assessmentInput):
		return err.Error()
	default:
		return "عملیات انجام نشد. ورودی‌ها و وضعیت پروژه را بررسی کنید."
	}
}

func (h *streamHandler) resource(ctx context.Context, token sqlc.FindMCPTokenRow, uri string) (any, *rpcError) {
	missing := &rpcError{-32002, "Resource not found"}
	if !allowed(token, api.McpScopeRead) {
		return nil, missing
	}
	var value any
	var err error
	if uri == memoryURI {
		value, err = h.services.Learner.Memory(ctx, token.UserID)
	} else {
		project, ok := strings.CutPrefix(uri, planURIPrefix)
		project, hasPlan := strings.CutSuffix(project, "/plan")
		id, parseErr := uuid.Parse(project)
		if !ok || !hasPlan || parseErr != nil {
			return nil, missing
		}
		value, err = h.services.Plan.Get(ctx, token.UserID, id)
	}
	if err != nil {
		return nil, missing
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, &rpcError{-32603, "Internal error"}
	}
	return schema{"contents": []schema{{"uri": uri, "mimeType": "application/json", "text": string(raw)}}}, nil
}
