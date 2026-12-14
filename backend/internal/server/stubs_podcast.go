// Code placeholder: replaced by the podcast implementation. Delete this file once every method is implemented.
package server

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
)

var errNotImplementedPodcast = errors.New("not implemented")

func (handlers) GetVoiceSettings(ctx context.Context, request api.GetVoiceSettingsRequestObject) (api.GetVoiceSettingsResponseObject, error) {
	return nil, errNotImplementedPodcast
}

func (handlers) UpdateVoiceSettings(ctx context.Context, request api.UpdateVoiceSettingsRequestObject) (api.UpdateVoiceSettingsResponseObject, error) {
	return nil, errNotImplementedPodcast
}

func (handlers) TestVoice(ctx context.Context, request api.TestVoiceRequestObject) (api.TestVoiceResponseObject, error) {
	return nil, errNotImplementedPodcast
}

func (handlers) GetVoiceSample(ctx context.Context, request api.GetVoiceSampleRequestObject) (api.GetVoiceSampleResponseObject, error) {
	return nil, errNotImplementedPodcast
}

func (handlers) GetStepPodcast(ctx context.Context, request api.GetStepPodcastRequestObject) (api.GetStepPodcastResponseObject, error) {
	return nil, errNotImplementedPodcast
}

func (handlers) CreateStepPodcast(ctx context.Context, request api.CreateStepPodcastRequestObject) (api.CreateStepPodcastResponseObject, error) {
	return nil, errNotImplementedPodcast
}

func (handlers) GetPodcastAudio(ctx context.Context, request api.GetPodcastAudioRequestObject) (api.GetPodcastAudioResponseObject, error) {
	return nil, errNotImplementedPodcast
}
