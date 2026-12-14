package profile

import (
	"context"
	"errors"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/modules/auth"
)

// ProfileHandler implements the learner-profile operations of api.StrictServerInterface.
type ProfileHandler struct {
	svc *Service
}

func NewHandler(svc *Service) *ProfileHandler { return &ProfileHandler{svc: svc} }

var unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}

func toAPI(p sqlc.LearnerProfile) api.LearnerProfile {
	out := api.LearnerProfile{
		StudyHabit:     api.StudyHabit(p.StudyHabit),
		PreferredTimes: fromStrings[api.StudyTime](p.PreferredTimes),
		DailyMinutes:   api.LearnerProfileDailyMinutes(p.DailyMinutes),
		Seriousness:    api.Seriousness(p.Seriousness),
		Structure:      api.PlanStructure(p.Structure),
		Methods:        fromStrings[api.LearningMethod](p.Methods),
		KnownTopics:    p.KnownTopics,
		UpdatedAt:      p.UpdatedAt,
	}
	if p.Deadline != nil {
		out.Deadline = &openapi_types.Date{Time: *p.Deadline}
	}
	return out
}

func fromStrings[T ~string](in []string) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
	}
	return out
}

func (h *ProfileHandler) GetProfile(ctx context.Context, _ api.GetProfileRequestObject) (api.GetProfileResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetProfile401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	p, err := h.svc.Get(ctx, u.ID)
	if errors.Is(err, ErrNotFound) {
		return api.GetProfile404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse{Code: "profile_not_found", Message: "هنوز پروفایل یادگیری ساخته نشده است."}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetProfile200JSONResponse(toAPI(p)), nil
}

func (h *ProfileHandler) PutProfile(ctx context.Context, req api.PutProfileRequestObject) (api.PutProfileResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.PutProfile401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	p, err := h.svc.Save(ctx, u.ID, *req.Body)
	var ve *ValidationError
	if errors.As(err, &ve) {
		return api.PutProfile400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_profile", Message: ve.Message}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.PutProfile200JSONResponse(toAPI(p)), nil
}
