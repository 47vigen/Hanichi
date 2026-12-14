package server

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

// TODO(M14): replace stubs.
var errM14NotImplemented = errors.New("m14: not implemented")

func (handlers) GetShareReadiness(ctx context.Context, request api.GetShareReadinessRequestObject) (api.GetShareReadinessResponseObject, error) {
	return nil, errM14NotImplemented
}

func (handlers) GenerateAllContent(ctx context.Context, request api.GenerateAllContentRequestObject) (api.GenerateAllContentResponseObject, error) {
	return nil, errM14NotImplemented
}
