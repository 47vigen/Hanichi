package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type MCPHandler struct{ svc *Service }

func NewHandler(svc *Service) *MCPHandler { return &MCPHandler{svc: svc} }

var unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد حساب شوید."}

func (h *MCPHandler) ListMcpTokens(ctx context.Context, _ api.ListMcpTokensRequestObject) (api.ListMcpTokensResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListMcpTokens401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	tokens, err := h.svc.ListTokens(ctx, user.ID)
	return api.ListMcpTokens200JSONResponse(tokens), err
}

func (h *MCPHandler) CreateMcpToken(ctx context.Context, req api.CreateMcpTokenRequestObject) (api.CreateMcpTokenResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateMcpToken401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.CreateMcpToken400JSONResponse{BadRequestJSONResponse: invalid(errTokenInput)}, nil
	}
	created, err := h.svc.CreateToken(ctx, user.ID, *req.Body)
	if errors.Is(err, errTokenInput) || errors.Is(err, errTokenLimit) {
		return api.CreateMcpToken400JSONResponse{BadRequestJSONResponse: invalid(err)}, nil
	}
	return createdTokenResponse(created), err
}

type createdTokenResponse api.CreateMcpToken201JSONResponse

func (response createdTokenResponse) VisitCreateMcpTokenResponse(w http.ResponseWriter) error {
	w.Header().Set("Cache-Control", "no-store")
	return api.CreateMcpToken201JSONResponse(response).VisitCreateMcpTokenResponse(w)
}

func (h *MCPHandler) RevokeMcpToken(ctx context.Context, req api.RevokeMcpTokenRequestObject) (api.RevokeMcpTokenResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RevokeMcpToken401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	found, err := h.svc.RevokeToken(ctx, user.ID, req.TokenId)
	if err != nil {
		return nil, err
	}
	if !found {
		return api.RevokeMcpToken404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse{
			Code: "not_found", Message: "توکن پیدا نشد.",
		}}, nil
	}
	return api.RevokeMcpToken204Response{}, nil
}

func (h *MCPHandler) GetMcpStatus(ctx context.Context, req api.GetMcpStatusRequestObject) (api.GetMcpStatusResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetMcpStatus401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	status, err := h.svc.Status(ctx, user.ID, zoneOrDefault(req.Params.Tz))
	if errors.Is(err, errTimeZone) {
		return invalidTimezone{}, nil
	}
	return api.GetMcpStatus200JSONResponse(status), err
}

type invalidTimezone struct{}

func (invalidTimezone) VisitGetMcpStatusResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	return json.NewEncoder(w).Encode(invalid(errTimeZone))
}

func (h *MCPHandler) UpdateMcpSettings(ctx context.Context, req api.UpdateMcpSettingsRequestObject) (api.UpdateMcpSettingsResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateMcpSettings401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil || !req.Body.Mode.Valid() {
		return api.UpdateMcpSettings400JSONResponse{BadRequestJSONResponse: invalid(errors.New("حالت تولید معتبر نیست."))}, nil
	}
	if err := h.svc.q.SetMCPMode(ctx, sqlc.SetMCPModeParams{UserID: user.ID, Mode: string(req.Body.Mode)}); err != nil {
		return nil, err
	}
	status, err := h.svc.Status(ctx, user.ID, defaultZone)
	return api.UpdateMcpSettings200JSONResponse(status), err
}

func (h *MCPHandler) ListAgentJobs(ctx context.Context, _ api.ListAgentJobsRequestObject) (api.ListAgentJobsResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListAgentJobs401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	list, err := h.svc.ListJobs(ctx, user.ID)
	return api.ListAgentJobs200JSONResponse(list), err
}

func invalid(err error) api.BadRequestJSONResponse {
	return api.BadRequestJSONResponse{Code: "invalid_request", Message: err.Error()}
}

func zoneOrDefault(zone *string) string {
	if zone == nil {
		return defaultZone
	}
	return *zone
}
