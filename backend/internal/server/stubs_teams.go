// Code placeholder: replaced by the teams implementation. Delete this file once every method is implemented.
package server

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

var errNotImplementedTeams = errors.New("not implemented")

func (handlers) ListTeams(ctx context.Context, request api.ListTeamsRequestObject) (api.ListTeamsResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) CreateTeam(ctx context.Context, request api.CreateTeamRequestObject) (api.CreateTeamResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) GetTeam(ctx context.Context, request api.GetTeamRequestObject) (api.GetTeamResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) UpdateTeam(ctx context.Context, request api.UpdateTeamRequestObject) (api.UpdateTeamResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) DeleteTeam(ctx context.Context, request api.DeleteTeamRequestObject) (api.DeleteTeamResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) CreateTeamInvite(ctx context.Context, request api.CreateTeamInviteRequestObject) (api.CreateTeamInviteResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) RevokeTeamInvite(ctx context.Context, request api.RevokeTeamInviteRequestObject) (api.RevokeTeamInviteResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) GetInvite(ctx context.Context, request api.GetInviteRequestObject) (api.GetInviteResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) AcceptInvite(ctx context.Context, request api.AcceptInviteRequestObject) (api.AcceptInviteResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) UpdateTeamMember(ctx context.Context, request api.UpdateTeamMemberRequestObject) (api.UpdateTeamMemberResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) RemoveTeamMember(ctx context.Context, request api.RemoveTeamMemberRequestObject) (api.RemoveTeamMemberResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) AddTeamProject(ctx context.Context, request api.AddTeamProjectRequestObject) (api.AddTeamProjectResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) RemoveTeamProject(ctx context.Context, request api.RemoveTeamProjectRequestObject) (api.RemoveTeamProjectResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) GetTeamProjectProgress(ctx context.Context, request api.GetTeamProjectProgressRequestObject) (api.GetTeamProjectProgressResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) AddPlanStep(ctx context.Context, request api.AddPlanStepRequestObject) (api.AddPlanStepResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) UpdatePlanStep(ctx context.Context, request api.UpdatePlanStepRequestObject) (api.UpdatePlanStepResponseObject, error) {
	return nil, errNotImplementedTeams
}

func (handlers) DeletePlanStep(ctx context.Context, request api.DeletePlanStepRequestObject) (api.DeletePlanStepResponseObject, error) {
	return nil, errNotImplementedTeams
}
