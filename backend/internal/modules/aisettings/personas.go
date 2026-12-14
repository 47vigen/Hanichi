package aisettings

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/modules/auth"
)

var personaNotFound = api.NotFoundJSONResponse{Code: "not_found", Message: ai.ErrPersonaNotFound.Error()}

func personaBadRequest(message string) api.BadRequestJSONResponse {
	return api.BadRequestJSONResponse{Code: "invalid_persona", Message: message}
}

func (h *AISettingsHandler) ListAiPersonas(ctx context.Context, _ api.ListAiPersonasRequestObject) (api.ListAiPersonasResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListAiPersonas401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.personas.List(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return api.ListAiPersonas200JSONResponse(out), nil
}

func (h *AISettingsHandler) SetActiveAiPersona(ctx context.Context, req api.SetActiveAiPersonaRequestObject) (api.SetActiveAiPersonaResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.SetActiveAiPersona401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil || req.Body.PersonaId == "" {
		return api.SetActiveAiPersona400JSONResponse{BadRequestJSONResponse: personaBadRequest("شناسهٔ شخصیت را وارد کنید.")}, nil
	}
	out, err := h.personas.SetActive(ctx, u.ID, req.Body.PersonaId)
	switch {
	case err == nil:
		return api.SetActiveAiPersona200JSONResponse(out), nil
	case errors.Is(err, ai.ErrPersonaNotFound):
		return api.SetActiveAiPersona404JSONResponse{NotFoundJSONResponse: personaNotFound}, nil
	default:
		return nil, err
	}
}

func (h *AISettingsHandler) CreateAiPersona(ctx context.Context, req api.CreateAiPersonaRequestObject) (api.CreateAiPersonaResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateAiPersona401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.CreateAiPersona400JSONResponse{BadRequestJSONResponse: personaBadRequest("مشخصات شخصیت را وارد کنید.")}, nil
	}
	out, err := h.personas.Create(ctx, u.ID, *req.Body)
	var validation *ai.ValidationError
	switch {
	case err == nil:
		return api.CreateAiPersona201JSONResponse(out), nil
	case errors.As(err, &validation):
		return api.CreateAiPersona400JSONResponse{BadRequestJSONResponse: personaBadRequest(validation.Message)}, nil
	default:
		return nil, err
	}
}

func (h *AISettingsHandler) UpdateAiPersona(ctx context.Context, req api.UpdateAiPersonaRequestObject) (api.UpdateAiPersonaResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateAiPersona401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.UpdateAiPersona400JSONResponse{BadRequestJSONResponse: personaBadRequest("مشخصات شخصیت را وارد کنید.")}, nil
	}
	out, err := h.personas.Update(ctx, u.ID, req.PersonaId, *req.Body)
	var validation *ai.ValidationError
	switch {
	case err == nil:
		return api.UpdateAiPersona200JSONResponse(out), nil
	case errors.As(err, &validation):
		return api.UpdateAiPersona400JSONResponse{BadRequestJSONResponse: personaBadRequest(validation.Message)}, nil
	case errors.Is(err, ai.ErrPersonaNotFound):
		return api.UpdateAiPersona404JSONResponse{NotFoundJSONResponse: personaNotFound}, nil
	default:
		return nil, err
	}
}

func (h *AISettingsHandler) DeleteAiPersona(ctx context.Context, req api.DeleteAiPersonaRequestObject) (api.DeleteAiPersonaResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteAiPersona401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.personas.Delete(ctx, u.ID, req.PersonaId)
	var validation *ai.ValidationError
	switch {
	case err == nil:
		return api.DeleteAiPersona204Response{}, nil
	case errors.As(err, &validation):
		return api.DeleteAiPersona400JSONResponse{BadRequestJSONResponse: personaBadRequest(validation.Message)}, nil
	case errors.Is(err, ai.ErrPersonaNotFound):
		return api.DeleteAiPersona404JSONResponse{NotFoundJSONResponse: personaNotFound}, nil
	default:
		return nil, err
	}
}
