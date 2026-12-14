package teams

import (
	"context"
	"net/http"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

func (h *TeamsHandler) ExploreGroups(ctx context.Context, req api.ExploreGroupsRequestObject) (api.ExploreGroupsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ExploreGroups401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Explore(ctx, u.ID, req.Params)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusBadRequest:
			return api.ExploreGroups400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.ExploreGroups200JSONResponse(out), nil
}

func (h *TeamsHandler) ListGroupCategories(ctx context.Context, req api.ListGroupCategoriesRequestObject) (api.ListGroupCategoriesResponseObject, error) {
	_, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListGroupCategories401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.GroupCategories(ctx)
	if err != nil {
		return nil, err
	}
	return api.ListGroupCategories200JSONResponse(out), nil
}

func (h *TeamsHandler) GetGroup(ctx context.Context, req api.GetGroupRequestObject) (api.GetGroupResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetGroup401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Group(ctx, req.TeamId, u.ID)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusNotFound:
			return api.GetGroup404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.GetGroup200JSONResponse(out), nil
}

func (h *TeamsHandler) JoinGroup(ctx context.Context, req api.JoinGroupRequestObject) (api.JoinGroupResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.JoinGroup401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.JoinGroup(ctx, req.TeamId, u.ID)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusNotFound:
			return api.JoinGroup404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case http.StatusConflict:
			return api.JoinGroup409JSONResponse(body), nil
		}
		return nil, err
	}
	return api.JoinGroup200JSONResponse(out), nil
}

func (h *TeamsHandler) RequestToJoinGroup(ctx context.Context, req api.RequestToJoinGroupRequestObject) (api.RequestToJoinGroupResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RequestToJoinGroup401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	var body api.JoinRequestCreate
	if req.Body != nil {
		body = *req.Body
	}
	out, err := h.svc.RequestToJoinGroup(ctx, req.TeamId, u.ID, body)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusBadRequest:
			return api.RequestToJoinGroup400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case http.StatusNotFound:
			return api.RequestToJoinGroup404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case http.StatusConflict:
			return api.RequestToJoinGroup409JSONResponse(body), nil
		case http.StatusTooManyRequests:
			return api.RequestToJoinGroup429JSONResponse{QuotaExceededJSONResponse: api.QuotaExceededJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.RequestToJoinGroup201JSONResponse(out), nil
}

func (h *TeamsHandler) RateGroup(ctx context.Context, req api.RateGroupRequestObject) (api.RateGroupResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RateGroup401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.RateGroup400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	out, err := h.svc.RateGroup(ctx, req.TeamId, u.ID, *req.Body)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusBadRequest:
			return api.RateGroup400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case http.StatusForbidden:
			return api.RateGroup403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case http.StatusNotFound:
			return api.RateGroup404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.RateGroup200JSONResponse(out), nil
}

func (h *TeamsHandler) DeleteGroupRating(ctx context.Context, req api.DeleteGroupRatingRequestObject) (api.DeleteGroupRatingResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteGroupRating401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.DeleteGroupRating(ctx, req.TeamId, u.ID)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusNotFound:
			return api.DeleteGroupRating404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.DeleteGroupRating204Response{}, nil
}

func (h *TeamsHandler) ListGroupRatings(ctx context.Context, req api.ListGroupRatingsRequestObject) (api.ListGroupRatingsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListGroupRatings401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.GroupRatings(ctx, req.TeamId, u.ID)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusForbidden:
			return api.ListGroupRatings403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case http.StatusNotFound:
			return api.ListGroupRatings404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.ListGroupRatings200JSONResponse(out), nil
}

func (h *TeamsHandler) CloneGroupProject(ctx context.Context, req api.CloneGroupProjectRequestObject) (api.CloneGroupProjectResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CloneGroupProject401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.CloneGroupProject(ctx, req.TeamId, req.TeamProjectId, u.ID)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusForbidden:
			return api.CloneGroupProject403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case http.StatusNotFound:
			return api.CloneGroupProject404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case http.StatusTooManyRequests:
			return api.CloneGroupProject429JSONResponse{QuotaExceededJSONResponse: api.QuotaExceededJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.CloneGroupProject201JSONResponse(out), nil
}

func (h *TeamsHandler) ListTeamJoinRequests(ctx context.Context, req api.ListTeamJoinRequestsRequestObject) (api.ListTeamJoinRequestsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListTeamJoinRequests401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.TeamJoinRequests(ctx, req.TeamId, u.ID)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusForbidden:
			return api.ListTeamJoinRequests403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case http.StatusNotFound:
			return api.ListTeamJoinRequests404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.ListTeamJoinRequests200JSONResponse(out), nil
}

func (h *TeamsHandler) ApproveTeamJoinRequest(ctx context.Context, req api.ApproveTeamJoinRequestRequestObject) (api.ApproveTeamJoinRequestResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ApproveTeamJoinRequest401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.DecideJoinRequest(ctx, req.TeamId, u.ID, req.RequestId, api.JoinRequestStatusApproved)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusForbidden:
			return api.ApproveTeamJoinRequest403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case http.StatusNotFound:
			return api.ApproveTeamJoinRequest404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case http.StatusConflict:
			return api.ApproveTeamJoinRequest409JSONResponse(body), nil
		}
		return nil, err
	}
	return api.ApproveTeamJoinRequest200JSONResponse(out), nil
}

func (h *TeamsHandler) RejectTeamJoinRequest(ctx context.Context, req api.RejectTeamJoinRequestRequestObject) (api.RejectTeamJoinRequestResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RejectTeamJoinRequest401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.DecideJoinRequest(ctx, req.TeamId, u.ID, req.RequestId, api.JoinRequestStatusRejected)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusForbidden:
			return api.RejectTeamJoinRequest403JSONResponse{ForbiddenJSONResponse: api.ForbiddenJSONResponse(body)}, nil
		case http.StatusNotFound:
			return api.RejectTeamJoinRequest404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case http.StatusConflict:
			return api.RejectTeamJoinRequest409JSONResponse(body), nil
		}
		return nil, err
	}
	return api.RejectTeamJoinRequest200JSONResponse(out), nil
}

func (h *TeamsHandler) ListMyJoinRequests(ctx context.Context, req api.ListMyJoinRequestsRequestObject) (api.ListMyJoinRequestsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListMyJoinRequests401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.MyJoinRequests(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return api.ListMyJoinRequests200JSONResponse(out), nil
}

func (h *TeamsHandler) CancelMyJoinRequest(ctx context.Context, req api.CancelMyJoinRequestRequestObject) (api.CancelMyJoinRequestResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CancelMyJoinRequest401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.CancelJoinRequest(ctx, req.RequestId, u.ID)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusNotFound:
			return api.CancelMyJoinRequest404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.CancelMyJoinRequest204Response{}, nil
}

func (h *TeamsHandler) ConvertProjectToGroup(ctx context.Context, req api.ConvertProjectToGroupRequestObject) (api.ConvertProjectToGroupResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ConvertProjectToGroup401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.ConvertProjectToGroup400JSONResponse{BadRequestJSONResponse: invalidBody}, nil
	}
	out, err := h.svc.ConvertProjectToGroup(ctx, req.ProjectId, u.ID, *req.Body)
	if err != nil {
		status, body := responseError(err)
		switch status {
		case http.StatusBadRequest:
			return api.ConvertProjectToGroup400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		case http.StatusNotFound:
			return api.ConvertProjectToGroup404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
		case http.StatusConflict:
			return api.ConvertProjectToGroup409JSONResponse(body), nil
		}
		return nil, err
	}
	return api.ConvertProjectToGroup201JSONResponse(out), nil
}
