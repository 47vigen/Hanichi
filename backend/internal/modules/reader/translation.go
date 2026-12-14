package reader

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichishi/backend/internal/modules/auth"
)

var invalidTranslationLang = api.BadRequestJSONResponse{
	Code: "invalid_request", Message: "زبان ترجمه باید فارسی یا انگلیسی باشد.",
}

func (h *ReaderHandler) GetDocumentTranslation(ctx context.Context, req api.GetDocumentTranslationRequestObject) (api.GetDocumentTranslationResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.GetDocumentTranslation401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if !req.Params.Lang.Valid() {
		return api.GetDocumentTranslation400JSONResponse{BadRequestJSONResponse: invalidTranslationLang}, nil
	}
	out, err := h.svc.translation(ctx, u.ID, req.DocumentId, req.Params.Lang)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.GetDocumentTranslation404JSONResponse{NotFoundJSONResponse: noDocument}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetDocumentTranslation200JSONResponse(out), nil
}

func (h *ReaderHandler) TranslateDocument(ctx context.Context, req api.TranslateDocumentRequestObject) (api.TranslateDocumentResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.TranslateDocument401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	if req.Body == nil || !req.Body.Lang.Valid() {
		return api.TranslateDocument400JSONResponse{BadRequestJSONResponse: invalidTranslationLang}, nil
	}
	out, err := h.svc.queueTranslation(ctx, u.ID, req.DocumentId, req.Body.Lang)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.TranslateDocument404JSONResponse{NotFoundJSONResponse: noDocument}, nil
	case errors.Is(err, ai.ErrNotConfigured):
		return api.TranslateDocument409JSONResponse{Code: "ai_not_configured", Message: "برای مدل ضعیف هنوز کلیدی تنظیم نشده است."}, nil
	case errors.Is(err, ai.ErrQuotaExceeded):
		return api.TranslateDocument429JSONResponse{QuotaExceededJSONResponse: api.QuotaExceededJSONResponse{
			Code: "quota_exceeded", Message: "سهمیهٔ رایگان امروز برای مدل ضعیف تمام شده است؛ کلید API خودتان را وارد کنید یا فردا دوباره تلاش کنید.",
		}}, nil
	case err != nil:
		return nil, err
	default:
		return api.TranslateDocument202JSONResponse(out), nil
	}
}

func (s *Service) translation(ctx context.Context, userID, docID uuid.UUID, lang api.TranslationLang) (api.DocTranslation, error) {
	out := api.DocTranslation{DocumentId: docID, Lang: lang, Status: api.TranslationStatusNone}
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		if err := (readingSource{id: docID}).check(ctx, q, userID); err != nil {
			return err
		}
		row, err := q.GetDocTranslation(ctx, sqlc.GetDocTranslationParams{UserID: userID, DocumentID: docID, Lang: string(lang)})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err == nil {
			out = translationResponse(row)
		}
		return err
	})
	return out, err
}

func (s *Service) queueTranslation(ctx context.Context, userID, docID uuid.UUID, lang api.TranslationLang) (api.DocTranslation, error) {
	out, err := s.translation(ctx, userID, docID, lang)
	if err != nil || out.Status == api.TranslationStatusPending || out.Status == api.TranslationStatusReady {
		return out, err
	}
	if err := s.ai.Preflight(ctx, userID, ai.Weak); err != nil {
		return api.DocTranslation{}, err
	}

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := q.QueueDocTranslation(ctx, sqlc.QueueDocTranslationParams{UserID: userID, DocumentID: docID, Lang: string(lang)})
		if errors.Is(err, pgx.ErrNoRows) {
			// The document was deleted or another request has queued the translation.
			row, err = q.GetDocTranslation(ctx, sqlc.GetDocTranslationParams{UserID: userID, DocumentID: docID, Lang: string(lang)})
			if err == nil {
				out = translationResponse(row)
			}
			return err
		}
		if err != nil {
			return err
		}
		out = translationResponse(row)
		return s.jobs.EnqueueDocTranslation(ctx, tx, jobs.DocTranslationArgs{
			TranslationID: row.ID, UserID: userID, CreatedAt: row.CreatedAt,
		})
	})
	return out, err
}

func translationResponse(row sqlc.DocTranslation) api.DocTranslation {
	out := api.DocTranslation{
		DocumentId: row.DocumentID, Lang: api.TranslationLang(row.Lang),
		Status: api.TranslationStatus(row.Status), UpdatedAt: &row.UpdatedAt,
		Content: pointer(row.Content), Error: pointer(row.Error),
	}
	if out.Status == api.TranslationStatusPending {
		progress := int(row.Progress)
		out.Progress = &progress
	}
	return out
}
