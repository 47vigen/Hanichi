package practice

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/modules/auth"
	"github.com/mahtifarahani/hanichishi/backend/internal/practice"
)

type PracticeHandler struct{ svc *Service }

func NewHandler(s *Service) *PracticeHandler { return &PracticeHandler{svc: s} }

var (
	unauthorized    = api.UnauthorizedJSONResponse{Code: "unauthorized", Message: "ابتدا وارد شوید."}
	notFound        = api.NotFoundJSONResponse{Code: "not_found", Message: "تمرین یا منبع پیدا نشد."}
	notConfigured   = api.Error{Code: "ai_not_configured", Message: "برای مدل این تمرین هنوز کلیدی تنظیم نشده است."}
	quotaExceeded   = api.QuotaExceededJSONResponse{Code: "quota_exceeded", Message: "سهمیهٔ رایگان امروز تمام شده است؛ کلید API خودتان را وارد کنید یا فردا دوباره تلاش کنید."}
	alreadyAnswered = api.Error{Code: "already_answered", Message: "به این سؤال پیش‌تر پاسخ داده‌اید."}
)

// The review contract omits a 404 variant for its optional project filter.
type reviewQueueNotFound api.NotFoundJSONResponse

func (r reviewQueueNotFound) VisitGetReviewQueueResponse(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	return json.NewEncoder(w).Encode(r)
}

func (h *PracticeHandler) ListCards(ctx context.Context, req api.ListCardsRequestObject) (api.ListCardsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ListCards401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.ListCards(ctx, u.ID, req.ProjectId, req.Params.State)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.ListCards404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case err != nil:
		return nil, err
	default:
		return api.ListCards200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) CreateCard(ctx context.Context, req api.CreateCardRequestObject) (api.CreateCardResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.CreateCard401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.CreateCard(ctx, u.ID, req.ProjectId, *req.Body)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.CreateCard404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.CreateCard400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	case err != nil:
		return nil, err
	default:
		return api.CreateCard201JSONResponse(out), nil
	}
}

func (h *PracticeHandler) UpdateCard(ctx context.Context, req api.UpdateCardRequestObject) (api.UpdateCardResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.UpdateCard401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.UpdateCard(ctx, u.ID, req.CardId, *req.Body)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.UpdateCard404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.UpdateCard400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	case err != nil:
		return nil, err
	default:
		return api.UpdateCard200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) DeleteCard(ctx context.Context, req api.DeleteCardRequestObject) (api.DeleteCardResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.DeleteCard401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	err := h.svc.DeleteCard(ctx, u.ID, req.CardId)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.DeleteCard404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case err != nil:
		return nil, err
	default:
		return api.DeleteCard204Response{}, nil
	}
}

func (h *PracticeHandler) ReviewCard(ctx context.Context, req api.ReviewCardRequestObject) (api.ReviewCardResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.ReviewCard401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.ReviewCard(ctx, u.ID, req.CardId, *req.Body)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.ReviewCard404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.ReviewCard400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	case err != nil:
		return nil, err
	default:
		return api.ReviewCard200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) GetReviewQueue(ctx context.Context, req api.GetReviewQueueRequestObject) (api.GetReviewQueueResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetReviewQueue401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Queue(ctx, u.ID, req.Params)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return reviewQueueNotFound(notFound), nil
	case errors.As(err, &invalid):
		return api.GetReviewQueue400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	case err != nil:
		return nil, err
	default:
		return api.GetReviewQueue200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) GenerateCards(ctx context.Context, req api.GenerateCardsRequestObject) (api.GenerateCardsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GenerateCards401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.GenerateCards(ctx, u.ID, req.ProjectId, *req.Body)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.GenerateCards404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.GenerateCards400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	case errors.Is(err, ai.ErrNotConfigured):
		return api.GenerateCards409JSONResponse(notConfigured), nil
	case errors.Is(err, ai.ErrQuotaExceeded):
		return api.GenerateCards429JSONResponse{QuotaExceededJSONResponse: quotaExceeded}, nil
	case err != nil:
		return nil, err
	default:
		return api.GenerateCards202JSONResponse(out), nil
	}
}

func (h *PracticeHandler) GetCardBatch(ctx context.Context, req api.GetCardBatchRequestObject) (api.GetCardBatchResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetCardBatch401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Batch(ctx, u.ID, req.BatchId)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.GetCardBatch404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case err != nil:
		return nil, err
	default:
		return api.GetCardBatch200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) GetTodayQuiz(ctx context.Context, req api.GetTodayQuizRequestObject) (api.GetTodayQuizResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetTodayQuiz401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.Quiz(ctx, u.ID, req.ProjectId, req.Params.Tz)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.GetTodayQuiz404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.GetTodayQuiz400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	case err != nil:
		return nil, err
	default:
		return api.GetTodayQuiz200JSONResponse(out), nil
	}
}

func (h *PracticeHandler) StartTodayQuiz(ctx context.Context, req api.StartTodayQuizRequestObject) (api.StartTodayQuizResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.StartTodayQuiz401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.StartQuiz(ctx, u.ID, req.ProjectId, req.Params.Tz)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.StartTodayQuiz404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.StartTodayQuiz400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	case errors.Is(err, ai.ErrNotConfigured):
		return api.StartTodayQuiz409JSONResponse(notConfigured), nil
	case errors.Is(err, ai.ErrQuotaExceeded):
		return api.StartTodayQuiz429JSONResponse{QuotaExceededJSONResponse: quotaExceeded}, nil
	case err != nil:
		return nil, err
	default:
		return api.StartTodayQuiz202JSONResponse(out), nil
	}
}

func (h *PracticeHandler) AnswerQuizItem(ctx context.Context, req api.AnswerQuizItemRequestObject) (api.AnswerQuizItemResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.AnswerQuizItem401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.AnswerQuiz(ctx, u.ID, req.QuizItemId, *req.Body)
	var invalid practice.InvalidInput
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.AnswerQuizItem404JSONResponse{NotFoundJSONResponse: notFound}, nil
	case errors.As(err, &invalid):
		return api.AnswerQuizItem400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse{Code: "invalid_request", Message: invalid.Error()}}, nil
	case errors.Is(err, errAlreadyAnswered):
		return api.AnswerQuizItem409JSONResponse(alreadyAnswered), nil
	case err != nil:
		return nil, err
	default:
		return api.AnswerQuizItem200JSONResponse(out), nil
	}
}
