package starters

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type StartersHandler struct{ svc *Service }

func NewHandler(svc *Service) *StartersHandler { return &StartersHandler{svc: svc} }

func (h *StartersHandler) ListProjectStarters(ctx context.Context, req api.ListProjectStartersRequestObject) (api.ListProjectStartersResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListProjectStarters401JSONResponse{UnauthorizedJSONResponse: api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}}, nil
	}
	refresh := req.Params.Refresh != nil && *req.Params.Refresh
	out, err := h.svc.List(ctx, u.ID, refresh)
	var p *problem
	switch {
	case err == nil:
		return api.ListProjectStarters200JSONResponse(out), nil
	case errors.As(err, &p):
		return api.ListProjectStarters429JSONResponse{QuotaExceededJSONResponse: api.QuotaExceededJSONResponse{Code: p.code, Message: p.message}}, nil
	default:
		return nil, err
	}
}
