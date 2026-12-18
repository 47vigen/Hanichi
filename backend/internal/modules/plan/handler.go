package plan

import (
	"context"
	"errors"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

type PlanHandler struct{ svc *Service }

func NewHandler(svc *Service) *PlanHandler { return &PlanHandler{svc: svc} }

var (
	unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}
	strongQuota  = api.QuotaExceededJSONResponse{Code: "quota_exceeded", Message: "سهمیه‌ی رایگان امروز برای مدل قوی تمام شده است؛ کلید API خودتان را وارد کنید یا فردا دوباره تلاش کنید."}
	mediumQuota  = api.QuotaExceededJSONResponse{Code: "quota_exceeded", Message: "سهمیه‌ی رایگان امروز برای مدل متوسط تمام شده است؛ کلید API خودتان را وارد کنید یا فردا دوباره تلاش کنید."}
)

func errorBody(err error, expected ...*apiError) (api.Error, bool) {
	for _, e := range expected {
		if errors.Is(err, e) {
			return api.Error{Code: e.code, Message: e.message}, true
		}
	}
	return api.Error{}, false
}

func (h *PlanHandler) GetPlan(ctx context.Context, req api.GetPlanRequestObject) (api.GetPlanResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetPlan401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	p, err := h.svc.Get(ctx, u.ID, req.ProjectId)
	if body, ok := errorBody(err, errProject, errPlan); ok {
		return api.GetPlan404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetPlan200JSONResponse(p), nil
}

func (h *PlanHandler) GetPlanFeasibility(ctx context.Context, req api.GetPlanFeasibilityRequestObject) (api.GetPlanFeasibilityResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetPlanFeasibility401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	params := FeasibilityParams{
		DailyMinutes:     req.Params.DailyMinutes,
		StudyDaysPerWeek: req.Params.StudyDaysPerWeek,
		TargetDate:       req.Params.TargetDate,
		ClearTargetDate:  req.Params.ClearTargetDate != nil && *req.Params.ClearTargetDate,
	}
	if req.Params.Tz != nil {
		params.Timezone = *req.Params.Tz
	}
	res, err := h.svc.Feasibility(ctx, u.ID, req.ProjectId, params)
	if body, ok := errorBody(err, errProject); ok {
		return api.GetPlanFeasibility404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errTimezone, errInvalidSchedule); ok {
		return api.GetPlanFeasibility400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetPlanFeasibility200JSONResponse(res), nil
}

func (h *PlanHandler) CreatePlan(ctx context.Context, req api.CreatePlanRequestObject) (api.CreatePlanResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreatePlan401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	p, err := h.svc.Start(ctx, u.ID, req.ProjectId, false, req.Body)
	if body, ok := errorBody(err, errProject); ok {
		return api.CreatePlan404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errInvalidSchedule); ok {
		return api.CreatePlan400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errAssessment, errSourcesPending, errGenerating, errSharedInTeam, errStrongKey); ok {
		return api.CreatePlan409JSONResponse(body), nil
	}
	if errors.Is(err, ai.ErrQuotaExceeded) {
		return api.CreatePlan429JSONResponse{QuotaExceededJSONResponse: strongQuota}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.CreatePlan202JSONResponse(p), nil
}

func (h *PlanHandler) RestorePreviousPlan(ctx context.Context, req api.RestorePreviousPlanRequestObject) (api.RestorePreviousPlanResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RestorePreviousPlan401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	p, err := h.svc.RestorePrevious(ctx, u.ID, req.ProjectId)
	if body, ok := errorBody(err, errProject, errPlan); ok {
		return api.RestorePreviousPlan404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errRestoreStage); ok {
		return api.RestorePreviousPlan409JSONResponse(body), nil
	}
	if err != nil {
		return nil, err
	}
	return api.RestorePreviousPlan200JSONResponse(p), nil
}

func (h *PlanHandler) RetryPlan(ctx context.Context, req api.RetryPlanRequestObject) (api.RetryPlanResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RetryPlan401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	p, err := h.svc.Start(ctx, u.ID, req.ProjectId, true, nil)
	if body, ok := errorBody(err, errProject, errPlan); ok {
		return api.RetryPlan404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errWrongStage, errRetryAssessment, errStrongKey); ok {
		return api.RetryPlan409JSONResponse(body), nil
	}
	if errors.Is(err, ai.ErrQuotaExceeded) {
		return api.RetryPlan429JSONResponse{QuotaExceededJSONResponse: strongQuota}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.RetryPlan202JSONResponse(p), nil
}

func (h *PlanHandler) GetTask(ctx context.Context, req api.GetTaskRequestObject) (api.GetTaskResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetTask401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	task, err := h.svc.GetTask(ctx, u.ID, req.TaskId)
	if body, ok := errorBody(err, errTask); ok {
		return api.GetTask404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetTask200JSONResponse(task), nil
}

func (h *PlanHandler) PutTaskNote(ctx context.Context, req api.PutTaskNoteRequestObject) (api.PutTaskNoteResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.PutTaskNote401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.PutTaskNote(ctx, u.ID, req.TaskId, req.Body.Body)
	if body, ok := errorBody(err, errTask); ok {
		return api.PutTaskNote404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errNoteLength); ok {
		return api.PutTaskNote400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.PutTaskNote200JSONResponse(*req.Body), nil
}

func (h *PlanHandler) PutStepFeedback(ctx context.Context, req api.PutStepFeedbackRequestObject) (api.PutStepFeedbackResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.PutStepFeedback401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.PutStepFeedback(ctx, u.ID, req.StepId, *req.Body)
	if body, ok := errorBody(err, errStep); ok {
		return api.PutStepFeedback404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errFeedbackRating, errFeedbackComment); ok {
		return api.PutStepFeedback400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.PutStepFeedback200JSONResponse(out), nil
}

func (h *PlanHandler) SetTaskDone(ctx context.Context, req api.SetTaskDoneRequestObject) (api.SetTaskDoneResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.SetTaskDone401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	task, err := h.svc.SetDone(ctx, u.ID, req.TaskId, req.Body.Done)
	if body, ok := errorBody(err, errTask); ok {
		return api.SetTaskDone404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.SetTaskDone200JSONResponse(task), nil
}

func (h *PlanHandler) GenerateLesson(ctx context.Context, req api.GenerateLessonRequestObject) (api.GenerateLessonResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GenerateLesson401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	task, err := h.svc.GenerateLesson(ctx, u.ID, req.TaskId)
	if body, ok := errorBody(err, errTask); ok {
		return api.GenerateLesson404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errNotLesson, errMediumKey, errGroupPending); ok {
		return api.GenerateLesson409JSONResponse(body), nil
	}
	if errors.Is(err, ai.ErrQuotaExceeded) {
		return api.GenerateLesson429JSONResponse{QuotaExceededJSONResponse: mediumQuota}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GenerateLesson202JSONResponse(task), nil
}

func (h *PlanHandler) GetToday(ctx context.Context, req api.GetTodayRequestObject) (api.GetTodayResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetToday401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	zone := defaultZone
	if req.Params.Tz != nil {
		zone = *req.Params.Tz
	}
	today, err := h.svc.Today(ctx, u.ID, zone)
	if body, ok := errorBody(err, errTimezone); ok {
		return api.GetToday400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetToday200JSONResponse(today), nil
}

func (h *PlanHandler) GetShareReadiness(ctx context.Context, req api.GetShareReadinessRequestObject) (api.GetShareReadinessResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetShareReadiness401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.ShareReadiness(ctx, u.ID, req.ProjectId)
	if body, ok := errorBody(err, errProject); ok {
		return api.GetShareReadiness404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetShareReadiness200JSONResponse(out), nil
}

func (h *PlanHandler) GenerateAllContent(ctx context.Context, req api.GenerateAllContentRequestObject) (api.GenerateAllContentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GenerateAllContent401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.GenerateAllContent(ctx, u.ID, req.ProjectId)
	if body, ok := errorBody(err, errProject); ok {
		return api.GenerateAllContent404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse(body)}, nil
	}
	if body, ok := errorBody(err, errManualNotReady, errMediumKey); ok {
		return api.GenerateAllContent409JSONResponse(body), nil
	}
	if errors.Is(err, ai.ErrQuotaExceeded) {
		return api.GenerateAllContent429JSONResponse{QuotaExceededJSONResponse: mediumQuota}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GenerateAllContent202JSONResponse(out), nil
}
