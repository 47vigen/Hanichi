package reader

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichishi/backend/internal/modules/auth"
)

type ReaderHandler struct{ svc *Service }

func NewHandler(svc *Service) *ReaderHandler { return &ReaderHandler{svc: svc} }

var (
	unauthorized = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}
	noDocument   = api.NotFoundJSONResponse{Code: "document_not_found", Message: "سند پیدا نشد."}
	noTask       = api.NotFoundJSONResponse{Code: "task_not_found", Message: "درس آماده‌ای برای این کار پیدا نشد."}
	noProject    = api.NotFoundJSONResponse{Code: "project_not_found", Message: "پروژه پیدا نشد."}
	noAnnotation = api.NotFoundJSONResponse{Code: "annotation_not_found", Message: "علامت پیدا نشد."}
	noQuestion   = api.NotFoundJSONResponse{Code: "question_not_found", Message: "پرسش پیدا نشد."}
)

func (h *ReaderHandler) GetReaderSettings(ctx context.Context, req api.GetReaderSettingsRequestObject) (api.GetReaderSettingsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetReaderSettings401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Settings(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	return api.GetReaderSettings200JSONResponse(out), nil
}

func (h *ReaderHandler) PutReaderSettings(ctx context.Context, req api.PutReaderSettingsRequestObject) (api.PutReaderSettingsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.PutReaderSettings401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.SaveSettings(ctx, u.ID, *req.Body)
	var invalid invalidInput
	if errors.As(err, &invalid) {
		return api.PutReaderSettings400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.PutReaderSettings200JSONResponse(out), nil
}

func (h *ReaderHandler) CreateAnnotation(ctx context.Context, req api.CreateAnnotationRequestObject) (api.CreateAnnotationResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateAnnotation401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.CreateAnnotation(ctx, u.ID, readingSource{id: req.DocumentId}, *req.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.CreateAnnotation404JSONResponse{NotFoundJSONResponse: noDocument}, nil
	}
	var invalid invalidInput
	if errors.As(err, &invalid) {
		return api.CreateAnnotation400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.CreateAnnotation201JSONResponse(out), nil
}

func (h *ReaderHandler) ListDocumentAnnotations(ctx context.Context, req api.ListDocumentAnnotationsRequestObject) (api.ListDocumentAnnotationsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListDocumentAnnotations401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Annotations(ctx, u.ID, readingSource{id: req.DocumentId})
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ListDocumentAnnotations404JSONResponse{NotFoundJSONResponse: noDocument}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.ListDocumentAnnotations200JSONResponse(out), nil
}

func (h *ReaderHandler) CreateTaskAnnotation(ctx context.Context, req api.CreateTaskAnnotationRequestObject) (api.CreateTaskAnnotationResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateTaskAnnotation401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.CreateAnnotation(ctx, u.ID, readingSource{id: req.TaskId, lesson: true}, *req.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.CreateTaskAnnotation404JSONResponse{NotFoundJSONResponse: noTask}, nil
	}
	var invalid invalidInput
	if errors.As(err, &invalid) {
		return api.CreateTaskAnnotation400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.CreateTaskAnnotation201JSONResponse(out), nil
}

func (h *ReaderHandler) ListTaskAnnotations(ctx context.Context, req api.ListTaskAnnotationsRequestObject) (api.ListTaskAnnotationsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListTaskAnnotations401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Annotations(ctx, u.ID, readingSource{id: req.TaskId, lesson: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ListTaskAnnotations404JSONResponse{NotFoundJSONResponse: noTask}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.ListTaskAnnotations200JSONResponse(out), nil
}

func (h *ReaderHandler) ListProjectAnnotations(ctx context.Context, req api.ListProjectAnnotationsRequestObject) (api.ListProjectAnnotationsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListProjectAnnotations401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.ProjectAnnotations(ctx, u.ID, req.ProjectId, req.Params.Kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ListProjectAnnotations404JSONResponse{NotFoundJSONResponse: noProject}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.ListProjectAnnotations200JSONResponse(out), nil
}

func (h *ReaderHandler) UpdateAnnotation(ctx context.Context, req api.UpdateAnnotationRequestObject) (api.UpdateAnnotationResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateAnnotation401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.UpdateAnnotation(ctx, u.ID, req.AnnotationId, *req.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.UpdateAnnotation404JSONResponse{NotFoundJSONResponse: noAnnotation}, nil
	}
	var invalid invalidInput
	if errors.As(err, &invalid) {
		return api.UpdateAnnotation400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.UpdateAnnotation200JSONResponse(out), nil
}

func (h *ReaderHandler) DeleteAnnotation(ctx context.Context, req api.DeleteAnnotationRequestObject) (api.DeleteAnnotationResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteAnnotation401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.DeleteAnnotation(ctx, u.ID, req.AnnotationId)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.DeleteAnnotation404JSONResponse{NotFoundJSONResponse: noAnnotation}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.DeleteAnnotation204Response{}, nil
}

func (h *ReaderHandler) AskDocument(ctx context.Context, req api.AskDocumentRequestObject) (api.AskDocumentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.AskDocument401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Ask(ctx, u.ID, readingSource{id: req.DocumentId}, *req.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.AskDocument404JSONResponse{NotFoundJSONResponse: noDocument}, nil
	}
	var invalid invalidInput
	if errors.As(err, &invalid) {
		return api.AskDocument400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	}
	if errors.Is(err, ai.ErrNotConfigured) {
		return api.AskDocument409JSONResponse(questionNotConfigured(req.Body.Mode)), nil
	}
	if errors.Is(err, ai.ErrQuotaExceeded) {
		return api.AskDocument429JSONResponse{QuotaExceededJSONResponse: questionQuotaExceeded(req.Body.Mode)}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.AskDocument202JSONResponse(out), nil
}

func (h *ReaderHandler) ListDocumentQuestions(ctx context.Context, req api.ListDocumentQuestionsRequestObject) (api.ListDocumentQuestionsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListDocumentQuestions401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Questions(ctx, u.ID, readingSource{id: req.DocumentId})
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ListDocumentQuestions404JSONResponse{NotFoundJSONResponse: noDocument}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.ListDocumentQuestions200JSONResponse(out), nil
}

func (h *ReaderHandler) AskTask(ctx context.Context, req api.AskTaskRequestObject) (api.AskTaskResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.AskTask401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Ask(ctx, u.ID, readingSource{id: req.TaskId, lesson: true}, *req.Body)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.AskTask404JSONResponse{NotFoundJSONResponse: noTask}, nil
	}
	var invalid invalidInput
	if errors.As(err, &invalid) {
		return api.AskTask400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	}
	if errors.Is(err, ai.ErrNotConfigured) {
		return api.AskTask409JSONResponse(questionNotConfigured(req.Body.Mode)), nil
	}
	if errors.Is(err, ai.ErrQuotaExceeded) {
		return api.AskTask429JSONResponse{QuotaExceededJSONResponse: questionQuotaExceeded(req.Body.Mode)}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.AskTask202JSONResponse(out), nil
}

func (h *ReaderHandler) ListTaskQuestions(ctx context.Context, req api.ListTaskQuestionsRequestObject) (api.ListTaskQuestionsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListTaskQuestions401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Questions(ctx, u.ID, readingSource{id: req.TaskId, lesson: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return api.ListTaskQuestions404JSONResponse{NotFoundJSONResponse: noTask}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.ListTaskQuestions200JSONResponse(out), nil
}

func questionTierName(mode api.QuestionMode) string {
	if jobs.DocQuestionTier(string(mode)) == ai.Weak {
		return "ضعیف"
	}
	return "متوسط"
}

func questionNotConfigured(mode api.QuestionMode) api.Error {
	return api.Error{Code: "ai_not_configured", Message: "برای مدل " + questionTierName(mode) + " هنوز کلیدی تنظیم نشده است."}
}

func questionQuotaExceeded(mode api.QuestionMode) api.QuotaExceededJSONResponse {
	return api.QuotaExceededJSONResponse{
		Code: "quota_exceeded", Message: "سهمیهٔ رایگان امروز برای مدل " + questionTierName(mode) + " تمام شده است؛ کلید API خودتان را وارد کنید یا فردا دوباره تلاش کنید.",
	}
}

func (h *ReaderHandler) GetQuestion(ctx context.Context, req api.GetQuestionRequestObject) (api.GetQuestionResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetQuestion401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Question(ctx, u.ID, req.QuestionId)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.GetQuestion404JSONResponse{NotFoundJSONResponse: noQuestion}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetQuestion200JSONResponse(out), nil
}

func (h *ReaderHandler) DeleteQuestion(ctx context.Context, req api.DeleteQuestionRequestObject) (api.DeleteQuestionResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteQuestion401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.DeleteQuestion(ctx, u.ID, req.QuestionId)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.DeleteQuestion404JSONResponse{NotFoundJSONResponse: noQuestion}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.DeleteQuestion204Response{}, nil
}
