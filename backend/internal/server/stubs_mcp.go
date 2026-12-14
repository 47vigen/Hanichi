// Code placeholder: replaced by the mcp implementation. Delete this file once every method is implemented.
package server

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

var errNotImplementedMcp = errors.New("not implemented")

func (handlers) ListMcpTokens(ctx context.Context, request api.ListMcpTokensRequestObject) (api.ListMcpTokensResponseObject, error) {
	return nil, errNotImplementedMcp
}

func (handlers) CreateMcpToken(ctx context.Context, request api.CreateMcpTokenRequestObject) (api.CreateMcpTokenResponseObject, error) {
	return nil, errNotImplementedMcp
}

func (handlers) RevokeMcpToken(ctx context.Context, request api.RevokeMcpTokenRequestObject) (api.RevokeMcpTokenResponseObject, error) {
	return nil, errNotImplementedMcp
}

func (handlers) GetMcpStatus(ctx context.Context, request api.GetMcpStatusRequestObject) (api.GetMcpStatusResponseObject, error) {
	return nil, errNotImplementedMcp
}

func (handlers) UpdateMcpSettings(ctx context.Context, request api.UpdateMcpSettingsRequestObject) (api.UpdateMcpSettingsResponseObject, error) {
	return nil, errNotImplementedMcp
}

func (handlers) ListAgentJobs(ctx context.Context, request api.ListAgentJobsRequestObject) (api.ListAgentJobsResponseObject, error) {
	return nil, errNotImplementedMcp
}
