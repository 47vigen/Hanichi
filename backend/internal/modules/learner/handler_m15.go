package learner

import (
	"context"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

var forbidden = api.ForbiddenJSONResponse{Code: errForbidden.code, Message: errForbidden.message}

func (h *LearnerHandler) UpdateLearnerCard(ctx context.Context, req api.UpdateLearnerCardRequestObject) (api.UpdateLearnerCardResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateLearnerCard401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.UpdateLearnerCard400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	}
	out, err := h.svc.UpdateCard(ctx, u.ID, *req.Body)
	switch err {
	case nil:
		return api.UpdateLearnerCard200JSONResponse(out), nil
	case errInvalid:
		return api.UpdateLearnerCard400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) ListMemoryQuestions(ctx context.Context, _ api.ListMemoryQuestionsRequestObject) (api.ListMemoryQuestionsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListMemoryQuestions401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.ListQuestions(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return api.ListMemoryQuestions200JSONResponse(out), nil
}

func (h *LearnerHandler) AskMemory(ctx context.Context, req api.AskMemoryRequestObject) (api.AskMemoryResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.AskMemory401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil {
		return api.AskMemory400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	}
	out, err := h.svc.AskMemory(ctx, u.ID, *req.Body)
	switch err {
	case nil:
		return api.AskMemory202JSONResponse(out), nil
	case errInvalid:
		return api.AskMemory400JSONResponse{BadRequestJSONResponse: badRequest}, nil
	case errQuota:
		return api.AskMemory429JSONResponse{QuotaExceededJSONResponse: quotaExceeded}, nil
	case errAskLimit:
		return api.AskMemory429JSONResponse{QuotaExceededJSONResponse: api.QuotaExceededJSONResponse{Code: errAskLimit.code, Message: errAskLimit.message}}, nil
	case errAI:
		return api.AskMemory409JSONResponse{Code: errAI.code, Message: errAI.message}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) GetMemoryQuestion(ctx context.Context, req api.GetMemoryQuestionRequestObject) (api.GetMemoryQuestionResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetMemoryQuestion401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.GetQuestion(ctx, u.ID, req.QuestionId)
	switch err {
	case nil:
		return api.GetMemoryQuestion200JSONResponse(out), nil
	case errMissing:
		return api.GetMemoryQuestion404JSONResponse{NotFoundJSONResponse: notFound}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) DeleteMemoryQuestion(ctx context.Context, req api.DeleteMemoryQuestionRequestObject) (api.DeleteMemoryQuestionResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteMemoryQuestion401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.DeleteQuestion(ctx, u.ID, req.QuestionId)
	switch err {
	case nil:
		return api.DeleteMemoryQuestion204Response{}, nil
	case errMissing:
		return api.DeleteMemoryQuestion404JSONResponse{NotFoundJSONResponse: notFound}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) GetTeamProjectInsights(ctx context.Context, req api.GetTeamProjectInsightsRequestObject) (api.GetTeamProjectInsightsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetTeamProjectInsights401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Insights(ctx, req.TeamId, req.TeamProjectId, u.ID)
	switch err {
	case nil:
		return api.GetTeamProjectInsights200JSONResponse(out), nil
	case errMissing:
		return api.GetTeamProjectInsights404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errForbidden:
		return api.GetTeamProjectInsights403JSONResponse{ForbiddenJSONResponse: forbidden}, nil
	default:
		return nil, err
	}
}

func (h *LearnerHandler) RefreshTeamProjectInsights(ctx context.Context, req api.RefreshTeamProjectInsightsRequestObject) (api.RefreshTeamProjectInsightsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RefreshTeamProjectInsights401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.RefreshInsights(ctx, req.TeamId, req.TeamProjectId, u.ID)
	switch err {
	case nil:
		return api.RefreshTeamProjectInsights202JSONResponse(out), nil
	case errMissing:
		return api.RefreshTeamProjectInsights404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errForbidden:
		return api.RefreshTeamProjectInsights403JSONResponse{ForbiddenJSONResponse: forbidden}, nil
	case errQuota:
		return api.RefreshTeamProjectInsights429JSONResponse{QuotaExceededJSONResponse: quotaExceeded}, nil
	case errAI, errInsightsUpdating:
		p := err.(*problem)
		return api.RefreshTeamProjectInsights409JSONResponse{Code: p.code, Message: p.message}, nil
	default:
		return nil, err
	}
}
