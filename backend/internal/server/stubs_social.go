// Code placeholder: replaced by the social implementation. Delete this file once every method is implemented.
package server

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

var errNotImplementedSocial = errors.New("not implemented")

func (handlers) GetMyPublicProfile(ctx context.Context, request api.GetMyPublicProfileRequestObject) (api.GetMyPublicProfileResponseObject, error) {
	return nil, errNotImplementedSocial
}

func (handlers) UpdateMyPublicProfile(ctx context.Context, request api.UpdateMyPublicProfileRequestObject) (api.UpdateMyPublicProfileResponseObject, error) {
	return nil, errNotImplementedSocial
}

func (handlers) GetPublicProfile(ctx context.Context, request api.GetPublicProfileRequestObject) (api.GetPublicProfileResponseObject, error) {
	return nil, errNotImplementedSocial
}
