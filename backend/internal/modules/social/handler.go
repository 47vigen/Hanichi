package social

import (
	"context"
	"errors"
	"net/http"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type SocialHandler struct{ svc *Service }

func NewHandler(svc *Service) *SocialHandler { return &SocialHandler{svc: svc} }

var unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}

func (h *SocialHandler) GetMyPublicProfile(ctx context.Context, _ api.GetMyPublicProfileRequestObject) (api.GetMyPublicProfileResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetMyPublicProfile401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	profile, err := h.svc.GetMine(ctx, user.ID)
	return api.GetMyPublicProfile200JSONResponse(profile), err
}

func (h *SocialHandler) UpdateMyPublicProfile(ctx context.Context, req api.UpdateMyPublicProfileRequestObject) (api.UpdateMyPublicProfileResponseObject, error) {
	user, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateMyPublicProfile401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return badRequest("اطلاعات نمایه را وارد کنید."), nil
	}
	profile, err := h.svc.Update(ctx, user.ID, *req.Body)
	var invalid inputError
	switch {
	case errors.As(err, &invalid):
		return badRequest(invalid.Error()), nil
	case errors.Is(err, errHandleTaken):
		return api.UpdateMyPublicProfile409JSONResponse{Code: "handle_taken", Message: errHandleTaken.Error()}, nil
	case err != nil:
		return nil, err
	}
	return api.UpdateMyPublicProfile200JSONResponse(profile), nil
}

func (h *SocialHandler) GetPublicProfile(ctx context.Context, req api.GetPublicProfileRequestObject) (api.GetPublicProfileResponseObject, error) {
	profile, err := h.svc.GetPublic(ctx, req.Handle)
	if errors.Is(err, errProfileNotFound) {
		return api.GetPublicProfile404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse{Code: "not_found", Message: errProfileNotFound.Error()},
		}, nil
	}
	return api.GetPublicProfile200JSONResponse(profile), err
}

func badRequest(message string) api.UpdateMyPublicProfile400JSONResponse {
	return api.UpdateMyPublicProfile400JSONResponse{
		BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: message},
	}
}

// PublicProfileHeaders ensures a cached profile cannot outlive its sharing settings.
func PublicProfileHeaders(next api.StrictHandlerFunc, operation string) api.StrictHandlerFunc {
	if operation != "GetPublicProfile" {
		return next
	}
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		w.Header().Set("Cache-Control", "no-store")
		return next(ctx, w, r, request)
	}
}
