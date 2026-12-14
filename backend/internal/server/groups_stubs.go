package server

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

// TODO(M11): replace stubs with the groups module.
var errGroupsNotImplemented = errors.New("groups: not implemented")

func (handlers) ExploreGroups(ctx context.Context, request api.ExploreGroupsRequestObject) (api.ExploreGroupsResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) ListGroupCategories(ctx context.Context, request api.ListGroupCategoriesRequestObject) (api.ListGroupCategoriesResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) GetGroup(ctx context.Context, request api.GetGroupRequestObject) (api.GetGroupResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) JoinGroup(ctx context.Context, request api.JoinGroupRequestObject) (api.JoinGroupResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) RequestToJoinGroup(ctx context.Context, request api.RequestToJoinGroupRequestObject) (api.RequestToJoinGroupResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) RateGroup(ctx context.Context, request api.RateGroupRequestObject) (api.RateGroupResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) DeleteGroupRating(ctx context.Context, request api.DeleteGroupRatingRequestObject) (api.DeleteGroupRatingResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) ListGroupRatings(ctx context.Context, request api.ListGroupRatingsRequestObject) (api.ListGroupRatingsResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) CloneGroupProject(ctx context.Context, request api.CloneGroupProjectRequestObject) (api.CloneGroupProjectResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) ListTeamJoinRequests(ctx context.Context, request api.ListTeamJoinRequestsRequestObject) (api.ListTeamJoinRequestsResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) ApproveTeamJoinRequest(ctx context.Context, request api.ApproveTeamJoinRequestRequestObject) (api.ApproveTeamJoinRequestResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) RejectTeamJoinRequest(ctx context.Context, request api.RejectTeamJoinRequestRequestObject) (api.RejectTeamJoinRequestResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) ListMyJoinRequests(ctx context.Context, request api.ListMyJoinRequestsRequestObject) (api.ListMyJoinRequestsResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) CancelMyJoinRequest(ctx context.Context, request api.CancelMyJoinRequestRequestObject) (api.CancelMyJoinRequestResponseObject, error) {
	return nil, errGroupsNotImplemented
}

func (handlers) ConvertProjectToGroup(ctx context.Context, request api.ConvertProjectToGroupRequestObject) (api.ConvertProjectToGroupResponseObject, error) {
	return nil, errGroupsNotImplemented
}
