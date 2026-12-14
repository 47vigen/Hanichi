package server

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

// TODO(M13): replace stubs.
var errM13NotImplemented = errors.New("m13: not implemented")

func (handlers) ListProjectStarters(ctx context.Context, request api.ListProjectStartersRequestObject) (api.ListProjectStartersResponseObject, error) {
	return nil, errM13NotImplemented
}

func (handlers) FindSimilarGroups(ctx context.Context, request api.FindSimilarGroupsRequestObject) (api.FindSimilarGroupsResponseObject, error) {
	return nil, errM13NotImplemented
}
