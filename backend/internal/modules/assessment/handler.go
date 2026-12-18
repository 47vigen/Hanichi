package assessment

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
)

// AssessmentHandler implements the assessment operations of api.StrictServerInterface.
type AssessmentHandler struct {
	svc *Service
}

func NewHandler(svc *Service) *AssessmentHandler { return &AssessmentHandler{svc: svc} }

var (
	unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}
	noProject    = api.NotFoundJSONResponse{Code: "project_not_found", Message: "پروژه پیدا نشد."}
	noAssessment = api.NotFoundJSONResponse{Code: "assessment_not_found", Message: "هنوز سنجش سطحی برای این پروژه شروع نشده است."}
	quota        = api.QuotaExceededJSONResponse{
		Code: "quota_exceeded", Message: "سهمیه‌ی رایگان امروز برای مدل قوی تمام شده است؛ کلید API خودتان را وارد کنید یا فردا دوباره تلاش کنید.",
	}
)

func pgText(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

func pgInt4(v int) pgtype.Int4 { return pgtype.Int4{Int32: int32(v), Valid: v > 0} }

// notFound picks the 404 body for the two "not found" errors.
func notFound(err error) (api.NotFoundJSONResponse, bool) {
	switch {
	case errors.Is(err, ErrNoProject):
		return noProject, true
	case errors.Is(err, ErrNoAssessment):
		return noAssessment, true
	}
	return api.NotFoundJSONResponse{}, false
}

func conflictBody(err error) (api.Error, bool) {
	var ce *ConflictError
	if errors.As(err, &ce) {
		return api.Error{Code: ce.Code, Message: ce.Message}, true
	}
	return api.Error{}, false
}

func badBody(err error) (api.BadRequestJSONResponse, bool) {
	var ve *ValidationError
	if errors.As(err, &ve) {
		return api.BadRequestJSONResponse{Code: ve.Code, Message: ve.Message}, true
	}
	return api.BadRequestJSONResponse{}, false
}

func (h *AssessmentHandler) GetAssessment(ctx context.Context, req api.GetAssessmentRequestObject) (api.GetAssessmentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetAssessment401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	a, err := h.svc.Get(ctx, u.ID, req.ProjectId)
	if nf, ok := notFound(err); ok {
		return api.GetAssessment404JSONResponse{NotFoundJSONResponse: nf}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetAssessment200JSONResponse(a), nil
}

func (h *AssessmentHandler) StartAssessment(ctx context.Context, req api.StartAssessmentRequestObject) (api.StartAssessmentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.StartAssessment401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	a, err := h.svc.Start(ctx, u.ID, req.ProjectId)
	if nf, ok := notFound(err); ok {
		return api.StartAssessment404JSONResponse{NotFoundJSONResponse: nf}, nil
	}
	if body, ok := conflictBody(err); ok {
		return api.StartAssessment409JSONResponse(body), nil
	}
	if errors.Is(err, ai.ErrQuotaExceeded) {
		return api.StartAssessment429JSONResponse{QuotaExceededJSONResponse: quota}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.StartAssessment202JSONResponse(a), nil
}

func (h *AssessmentHandler) SkipAssessment(ctx context.Context, req api.SkipAssessmentRequestObject) (api.SkipAssessmentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.SkipAssessment401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	a, err := h.svc.Skip(ctx, u.ID, req.ProjectId)
	if nf, ok := notFound(err); ok {
		return api.SkipAssessment404JSONResponse{NotFoundJSONResponse: nf}, nil
	}
	if body, ok := conflictBody(err); ok {
		return api.SkipAssessment409JSONResponse(body), nil
	}
	if err != nil {
		return nil, err
	}
	return api.SkipAssessment200JSONResponse(a), nil
}

func (h *AssessmentHandler) UpdateConceptMastery(ctx context.Context, req api.UpdateConceptMasteryRequestObject) (api.UpdateConceptMasteryResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateConceptMastery401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	a, err := h.svc.OverrideConceptMastery(ctx, u.ID, req.ProjectId, req.ConceptId, req.Body.Mastery)
	if nf, ok := notFound(err); ok {
		return api.UpdateConceptMastery404JSONResponse{NotFoundJSONResponse: nf}, nil
	}
	if body, ok := badBody(err); ok {
		return api.UpdateConceptMastery400JSONResponse{BadRequestJSONResponse: body}, nil
	}
	if body, ok := conflictBody(err); ok {
		return api.UpdateConceptMastery409JSONResponse(body), nil
	}
	if err != nil {
		return nil, err
	}
	return api.UpdateConceptMastery200JSONResponse(a), nil
}

func (h *AssessmentHandler) SubmitSelfCheck(ctx context.Context, req api.SubmitSelfCheckRequestObject) (api.SubmitSelfCheckResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.SubmitSelfCheck401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	a, completedNow, err := h.svc.SubmitSelfCheck(ctx, u.ID, req.ProjectId, *req.Body)
	if nf, ok := notFound(err); ok {
		return api.SubmitSelfCheck404JSONResponse{NotFoundJSONResponse: nf}, nil
	}
	if body, ok := badBody(err); ok {
		return api.SubmitSelfCheck400JSONResponse{BadRequestJSONResponse: body}, nil
	}
	if body, ok := conflictBody(err); ok {
		return api.SubmitSelfCheck409JSONResponse(body), nil
	}
	if errors.Is(err, ai.ErrQuotaExceeded) {
		return api.SubmitSelfCheck429JSONResponse{QuotaExceededJSONResponse: quota}, nil
	}
	if err != nil {
		return nil, err
	}
	if completedNow {
		return api.SubmitSelfCheck200JSONResponse(a), nil
	}
	return api.SubmitSelfCheck202JSONResponse(a), nil
}

func (h *AssessmentHandler) SubmitAnswers(ctx context.Context, req api.SubmitAnswersRequestObject) (api.SubmitAnswersResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.SubmitAnswers401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	a, err := h.svc.SubmitAnswers(ctx, u.ID, req.ProjectId, *req.Body)
	if nf, ok := notFound(err); ok {
		return api.SubmitAnswers404JSONResponse{NotFoundJSONResponse: nf}, nil
	}
	if body, ok := badBody(err); ok {
		return api.SubmitAnswers400JSONResponse{BadRequestJSONResponse: body}, nil
	}
	if body, ok := conflictBody(err); ok {
		return api.SubmitAnswers409JSONResponse(body), nil
	}
	if errors.Is(err, ai.ErrQuotaExceeded) {
		return api.SubmitAnswers429JSONResponse{QuotaExceededJSONResponse: quota}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.SubmitAnswers202JSONResponse(a), nil
}

func (h *AssessmentHandler) RetryAssessment(ctx context.Context, req api.RetryAssessmentRequestObject) (api.RetryAssessmentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.RetryAssessment401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	a, err := h.svc.Retry(ctx, u.ID, req.ProjectId)
	if nf, ok := notFound(err); ok {
		return api.RetryAssessment404JSONResponse{NotFoundJSONResponse: nf}, nil
	}
	if body, ok := conflictBody(err); ok {
		return api.RetryAssessment409JSONResponse(body), nil
	}
	if errors.Is(err, ai.ErrQuotaExceeded) {
		return api.RetryAssessment429JSONResponse{QuotaExceededJSONResponse: quota}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.RetryAssessment202JSONResponse(a), nil
}
