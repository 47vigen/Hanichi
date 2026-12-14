package progress

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/modules/auth"
)

type ProgressHandler struct{ svc *Service }

func NewHandler(svc *Service) *ProgressHandler { return &ProgressHandler{svc: svc} }

var (
	unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}
	notFound     = api.NotFoundJSONResponse{Code: "not_found", Message: errNotFound.Error()}
)

func (h *ProgressHandler) PostHeartbeat(ctx context.Context, req api.PostHeartbeatRequestObject) (api.PostHeartbeatResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.PostHeartbeat401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.PostHeartbeat400JSONResponse{BadRequestJSONResponse: badRequest(errHeartbeat)}, nil
	}
	err := h.svc.Heartbeat(ctx, u.ID, *req.Body)
	switch err {
	case nil:
		return api.PostHeartbeat204Response{}, nil
	case errNotFound:
		return api.PostHeartbeat404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errHeartbeat, errTimezone, errProjectMismatch:
		return api.PostHeartbeat400JSONResponse{BadRequestJSONResponse: badRequest(err)}, nil
	default:
		return nil, err
	}
}

func (h *ProgressHandler) GetProgress(ctx context.Context, req api.GetProgressRequestObject) (api.GetProgressResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetProgress401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Get(ctx, u.ID, req.Params)
	switch {
	case err == nil:
		return api.GetProgress200JSONResponse(out), nil
	case errors.Is(err, errNotFound):
		return api.GetProgress404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.Is(err, errTimezone) || errors.Is(err, errRange):
		return api.GetProgress400JSONResponse{BadRequestJSONResponse: badRequest(err)}, nil
	default:
		return nil, err
	}
}

func badRequest(err error) api.BadRequestJSONResponse {
	code := "invalid_request"
	if err == errTimezone {
		code = "invalid_timezone"
	}
	return api.BadRequestJSONResponse{Code: code, Message: err.Error()}
}

func (h *ProgressHandler) ListBadges(ctx context.Context, req api.ListBadgesRequestObject) (api.ListBadgesResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListBadges401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.ListBadges(ctx, u.ID, req.Params.Tz)
	switch {
	case err == nil:
		return api.ListBadges200JSONResponse(out), nil
	case errors.Is(err, errTimezone):
		return api.ListBadges400JSONResponse{BadRequestJSONResponse: badRequest(err)}, nil
	default:
		return nil, err
	}
}

func (h *ProgressHandler) MarkBadgeSeen(ctx context.Context, req api.MarkBadgeSeenRequestObject) (api.MarkBadgeSeenResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.MarkBadgeSeen401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.MarkBadgeSeen(ctx, u.ID, req.BadgeKey)
	switch {
	case err == nil:
		return api.MarkBadgeSeen204Response{}, nil
	case errors.Is(err, errBadgeNotFound):
		return api.MarkBadgeSeen404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse{
			Code: "not_found", Message: err.Error(),
		}}, nil
	default:
		return nil, err
	}
}
