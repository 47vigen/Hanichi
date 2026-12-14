package teams

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type TeamsHandler struct{ svc *Service }

func NewHandler(svc *Service) *TeamsHandler { return &TeamsHandler{svc: svc} }

var (
	unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}
	invalidBody  = api.BadRequestJSONResponse{Code: "invalid_request", Message: "بدنه‌ی درخواست لازم است."}
)

func responseError(err error) (int, api.Error) {
	var e *teamError
	if errors.As(err, &e) {
		return e.status, api.Error{Code: e.code, Message: e.message}
	}
	return 0, api.Error{}
}

// The generated PATCH response omits the last-owner conflict.
type updateTeamMemberConflict api.Error

func (r updateTeamMemberConflict) VisitUpdateTeamMemberResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	return json.NewEncoder(w).Encode(api.Error(r))
}

type listTeamsResponse []TeamSummary

func (r listTeamsResponse) VisitListTeamsResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(r)
}

func (h *TeamsHandler) ListTeams(ctx context.Context, req api.ListTeamsRequestObject) (api.ListTeamsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListTeams401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	result, err := h.svc.List(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return listTeamsResponse(result), nil
}

func (h *TeamsHandler) CreateTeam(ctx context.Context, req api.CreateTeamRequestObject) (api.CreateTeamResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateTeam401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.CreateTeam400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	result, err := h.svc.Create(ctx, u.ID, *req.Body)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 400:
			return api.CreateTeam400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.CreateTeam201JSONResponse(result), nil
}

func (h *TeamsHandler) GetTeam(ctx context.Context, req api.GetTeamRequestObject) (api.GetTeamResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetTeam401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	result, err := h.svc.Get(ctx, req.TeamId, u.ID)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 404:
			return api.GetTeam404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.GetTeam200JSONResponse(result), nil
}

func (h *TeamsHandler) UpdateTeam(ctx context.Context, req api.UpdateTeamRequestObject) (api.UpdateTeamResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateTeam401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.UpdateTeam400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	result, err := h.svc.Update(ctx, req.TeamId, u.ID, *req.Body)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 400:
			return api.UpdateTeam400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case 403:
			return api.UpdateTeam403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.UpdateTeam404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.UpdateTeam200JSONResponse(result), nil
}

func (h *TeamsHandler) DeleteTeam(ctx context.Context, req api.DeleteTeamRequestObject) (api.DeleteTeamResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteTeam401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.Delete(ctx, req.TeamId, u.ID)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 403:
			return api.DeleteTeam403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.DeleteTeam404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.DeleteTeam204Response{}, nil
}

func (h *TeamsHandler) CreateTeamInvite(ctx context.Context, req api.CreateTeamInviteRequestObject) (api.CreateTeamInviteResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateTeamInvite401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.CreateTeamInvite400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	result, err := h.svc.CreateInvite(ctx, req.TeamId, u.ID, *req.Body)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 400:
			return api.CreateTeamInvite400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case 403:
			return api.CreateTeamInvite403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.CreateTeamInvite404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.CreateTeamInvite201JSONResponse(result), nil
}

func (h *TeamsHandler) RevokeTeamInvite(ctx context.Context, req api.RevokeTeamInviteRequestObject) (api.RevokeTeamInviteResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RevokeTeamInvite401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.RevokeInvite(ctx, req.TeamId, u.ID, req.InviteId)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 403:
			return api.RevokeTeamInvite403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.RevokeTeamInvite404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.RevokeTeamInvite204Response{}, nil
}

func (h *TeamsHandler) GetInvite(ctx context.Context, req api.GetInviteRequestObject) (api.GetInviteResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetInvite401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	result, err := h.svc.PreviewInvite(ctx, u.ID, req.Token)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 404:
			return api.GetInvite404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.GetInvite200JSONResponse(result), nil
}

func (h *TeamsHandler) AcceptInvite(ctx context.Context, req api.AcceptInviteRequestObject) (api.AcceptInviteResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.AcceptInvite401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	result, err := h.svc.AcceptInvite(ctx, u.ID, req.Token)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 404:
			return api.AcceptInvite404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case 409:
			return api.AcceptInvite409JSONResponse(body), nil
		}
		return nil, err
	}
	return api.AcceptInvite200JSONResponse(result), nil
}

func (h *TeamsHandler) UpdateTeamMember(ctx context.Context, req api.UpdateTeamMemberRequestObject) (api.UpdateTeamMemberResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateTeamMember401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.UpdateTeamMember400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	result, err := h.svc.UpdateMember(ctx, req.TeamId, u.ID, req.UserId, *req.Body)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 400:
			return api.UpdateTeamMember400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case 403:
			return api.UpdateTeamMember403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.UpdateTeamMember404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case 409:
			return updateTeamMemberConflict(body), nil
		}
		return nil, err
	}
	return api.UpdateTeamMember200JSONResponse(result), nil
}

func (h *TeamsHandler) RemoveTeamMember(ctx context.Context, req api.RemoveTeamMemberRequestObject) (api.RemoveTeamMemberResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RemoveTeamMember401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.RemoveMember(ctx, req.TeamId, u.ID, req.UserId)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 403:
			return api.RemoveTeamMember403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.RemoveTeamMember404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case 409:
			return api.RemoveTeamMember409JSONResponse(body), nil
		}
		return nil, err
	}
	return api.RemoveTeamMember204Response{}, nil
}

func (h *TeamsHandler) AddTeamProject(ctx context.Context, req api.AddTeamProjectRequestObject) (api.AddTeamProjectResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.AddTeamProject401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.AddTeamProject400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	result, err := h.svc.AddProject(ctx, req.TeamId, u.ID, req.Body.ProjectId)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 400:
			return api.AddTeamProject400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case 403:
			return api.AddTeamProject403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.AddTeamProject404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case 409:
			return api.AddTeamProject409JSONResponse(body), nil
		}
		return nil, err
	}
	return api.AddTeamProject201JSONResponse(result), nil
}

func (h *TeamsHandler) RemoveTeamProject(ctx context.Context, req api.RemoveTeamProjectRequestObject) (api.RemoveTeamProjectResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RemoveTeamProject401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.RemoveProject(ctx, req.TeamId, u.ID, req.TeamProjectId)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 403:
			return api.RemoveTeamProject403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case 404:
			return api.RemoveTeamProject404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.RemoveTeamProject204Response{}, nil
}

func (h *TeamsHandler) GetTeamProjectProgress(ctx context.Context, req api.GetTeamProjectProgressRequestObject) (api.GetTeamProjectProgressResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetTeamProjectProgress401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	result, err := h.svc.Progress(ctx, req.TeamId, u.ID, req.TeamProjectId)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case 404:
			return api.GetTeamProjectProgress404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.GetTeamProjectProgress200JSONResponse(result), nil
}
