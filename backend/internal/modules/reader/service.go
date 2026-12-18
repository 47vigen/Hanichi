// Package reader implements reading preferences, annotations, questions and document translations.
package reader

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

type Service struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
	jobs interface {
		EnqueueDocQuestion(context.Context, pgx.Tx, jobs.DocQuestionArgs) error
		EnqueueDocTranslation(context.Context, pgx.Tx, jobs.DocTranslationArgs) error
	}
	ai interface {
		Preflight(context.Context, uuid.UUID, ai.Tier) error
	}
}

func NewService(pool *pgxpool.Pool, enq *jobs.Inserter, pre *ai.Service) *Service {
	return &Service{pool: pool, q: sqlc.New(pool), jobs: enq, ai: pre}
}

type invalidInput string

func (e invalidInput) Error() string { return string(e) }

func (s *Service) Settings(ctx context.Context, userID uuid.UUID) (api.ReaderSettings, error) {
	raw, err := s.q.GetReaderSettings(ctx, userID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return api.ReaderSettings{Theme: api.ReaderThemeLight, FaFont: api.Iranyekanx, LatinFont: api.ReaderSettingsLatinFontInter, FontSize: 18, LineHeight: 1.9, Width: api.ReaderSettingsWidthMedium, Ruled: new(false), TranslateTo: new(api.Fa)}, nil
	case err != nil:
		return api.ReaderSettings{}, err
	}
	var out api.ReaderSettings
	err = json.Unmarshal(raw, &out)
	if out.Ruled == nil {
		out.Ruled = new(false)
	}
	if out.TranslateTo == nil {
		out.TranslateTo = new(api.Fa)
	}
	return out, err
}

func (s *Service) SaveSettings(ctx context.Context, userID uuid.UUID, settings api.ReaderSettings) (api.ReaderSettings, error) {
	if settings.FontSize < 14 || settings.FontSize > 28 || settings.LineHeight < 1.4 ||
		settings.LineHeight > 2.4 || math.IsNaN(float64(settings.LineHeight)) {
		return api.ReaderSettings{}, invalidInput("اندازهٔ قلم یا فاصلهٔ خطوط خارج از محدوده است.")
	}
	if settings.Ruled == nil {
		settings.Ruled = new(false)
	}
	if settings.TranslateTo == nil {
		settings.TranslateTo = new(api.Fa)
	} else if !settings.TranslateTo.Valid() {
		return api.ReaderSettings{}, invalidInput("زبان ترجمه معتبر نیست.")
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return api.ReaderSettings{}, err
	}
	err = s.q.PutReaderSettings(ctx, sqlc.PutReaderSettingsParams{UserID: userID, Settings: raw})
	return settings, err
}

type selectorFields struct {
	exact, prefix, suffix pgtype.Text
	start, end            pgtype.Int8
}

func selectorColumns(sel *api.TextSelector) (selectorFields, error) {
	if sel == nil {
		return selectorFields{}, nil
	}
	if strings.TrimSpace(sel.Exact) == "" || sel.Start < 0 || sel.End <= sel.Start {
		return selectorFields{}, invalidInput("متن و محدودهٔ انتخاب‌شده معتبر نیست.")
	}
	return selectorFields{
		exact: text(&sel.Exact), prefix: text(sel.Prefix), suffix: text(sel.Suffix),
		start: pgtype.Int8{Int64: int64(sel.Start), Valid: true},
		end:   pgtype.Int8{Int64: int64(sel.End), Valid: true},
	}, nil
}

func text(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func pointer(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func uuidPointer(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}

func deleted(n int64, err error) error {
	if err == nil && n == 0 {
		return pgx.ErrNoRows
	}
	return err
}

func (s *Service) readSnapshot(ctx context.Context, read func(*sqlc.Queries) error) error {
	return pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		return read(s.q.WithTx(tx))
	})
}

type readingSource struct {
	id     uuid.UUID
	lesson bool
}

func (src readingSource) check(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) error {
	if src.lesson {
		_, err := q.CheckReaderTask(ctx, sqlc.CheckReaderTaskParams{ID: src.id, UserID: userID})
		return err
	}
	_, err := q.CheckReaderDocument(ctx, sqlc.CheckReaderDocumentParams{ID: src.id, UserID: userID})
	return err
}

func (s *Service) checkTranslation(ctx context.Context, userID uuid.UUID, src readingSource, lang *api.TranslationLang) (pgtype.Text, error) {
	if lang == nil {
		return pgtype.Text{}, nil
	}
	if src.lesson {
		return pgtype.Text{}, invalidInput("زبان ترجمه فقط برای سند قابل انتخاب است.")
	}
	if !lang.Valid() {
		return pgtype.Text{}, invalidInput("زبان ترجمه معتبر نیست.")
	}
	_, err := s.q.CheckReadyDocTranslation(ctx, sqlc.CheckReadyDocTranslationParams{
		UserID: userID, DocumentID: src.id, Lang: string(*lang),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.Text{}, invalidInput("ترجمهٔ سند به این زبان آماده نیست.")
	}
	return pgtype.Text{String: string(*lang), Valid: true}, err
}

func translationLang(value pgtype.Text) *api.TranslationLang {
	if !value.Valid {
		return nil
	}
	return new(api.TranslationLang(value.String))
}

func validateAnnotation(kind api.AnnotationKind, color *api.HighlightColor, body *string, resolved *bool) error {
	colored := kind == api.AnnotationKindHighlight || kind == api.AnnotationKindNote
	if color != nil && !colored {
		return invalidInput("رنگ فقط برای هایلایت و یادداشت قابل انتخاب است.")
	}
	if kind == api.AnnotationKindNote && (body == nil || strings.TrimSpace(*body) == "") {
		return invalidInput("یادداشت باید متن داشته باشد.")
	}
	if body != nil && utf8.RuneCountInString(*body) > 20000 {
		return invalidInput("متن یادداشت بیش از حد طولانی است.")
	}
	if resolved != nil && kind != api.AnnotationKindWeak && kind != api.AnnotationKindReread {
		return invalidInput("فقط علامت‌های مطالعه را می‌توان حل کرد.")
	}
	return nil
}

func (s *Service) CreateAnnotation(ctx context.Context, userID uuid.UUID, src readingSource, input api.AnnotationCreate) (api.Annotation, error) {
	if err := src.check(ctx, s.q, userID); err != nil {
		return api.Annotation{}, err
	}
	lang, err := s.checkTranslation(ctx, userID, src, input.TranslationLang)
	if err != nil {
		return api.Annotation{}, err
	}
	if input.Selector == nil && input.Kind != api.AnnotationKindNote {
		return api.Annotation{}, invalidInput("ابتدا بخشی از متن را انتخاب کنید.")
	}
	if err := validateAnnotation(input.Kind, input.Color, input.Body, nil); err != nil {
		return api.Annotation{}, err
	}
	var color pgtype.Text
	if input.Color != nil {
		color = pgtype.Text{String: string(*input.Color), Valid: true}
	} else if input.Kind == api.AnnotationKindHighlight || input.Kind == api.AnnotationKindNote {
		color = pgtype.Text{String: string(api.HighlightColorYellow), Valid: true}
	}
	sel, err := selectorColumns(input.Selector)
	if err != nil {
		return api.Annotation{}, err
	}
	body := text(input.Body)
	if src.lesson {
		row, err := s.q.InsertTaskAnnotation(ctx, sqlc.InsertTaskAnnotationParams{
			UserID: userID, SourceID: src.id, Kind: string(input.Kind), Color: color, Body: body,
			Exact: sel.exact, Prefix: sel.prefix, Suffix: sel.suffix, StartOffset: sel.start, EndOffset: sel.end,
		})
		return annotation(row), err
	}
	row, err := s.q.InsertAnnotation(ctx, sqlc.InsertAnnotationParams{
		UserID: userID, SourceID: src.id, Kind: string(input.Kind), Color: color, Body: body,
		Exact: sel.exact, Prefix: sel.prefix, Suffix: sel.suffix, StartOffset: sel.start, EndOffset: sel.end,
		TranslationLang: lang,
	})
	return annotation(row), err
}

func (s *Service) UpdateAnnotation(ctx context.Context, userID, id uuid.UUID, input api.AnnotationUpdate) (api.Annotation, error) {
	var out api.Annotation
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := q.LockAnnotation(ctx, sqlc.LockAnnotationParams{ID: id, UserID: userID})
		if err != nil {
			return err
		}
		body := pointer(row.Body)
		if input.Body != nil {
			body = input.Body
		}
		if err := validateAnnotation(api.AnnotationKind(row.Kind), input.Color, body, input.Resolved); err != nil {
			return err
		}
		params := sqlc.UpdateAnnotationParams{ID: id, UserID: userID, UpdateBody: input.Body != nil}
		if input.Body != nil && *input.Body != "" {
			params.Body = text(input.Body)
		}
		if input.Color != nil {
			params.Color = pgtype.Text{String: string(*input.Color), Valid: true}
		}
		if input.Resolved != nil {
			params.Resolved = pgtype.Bool{Bool: *input.Resolved, Valid: true}
		}
		row, err = q.UpdateAnnotation(ctx, params)
		out = annotation(row)
		return err
	})
	return out, err
}

func (s *Service) DeleteAnnotation(ctx context.Context, userID, id uuid.UUID) error {
	return deleted(s.q.DeleteAnnotation(ctx, sqlc.DeleteAnnotationParams{ID: id, UserID: userID}))
}

func (s *Service) Annotations(ctx context.Context, userID uuid.UUID, src readingSource) ([]api.Annotation, error) {
	var out []api.Annotation
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		if err := src.check(ctx, q, userID); err != nil {
			return err
		}
		var rows []sqlc.Annotation
		var err error
		if src.lesson {
			rows, err = q.ListTaskAnnotations(ctx, sqlc.ListTaskAnnotationsParams{TaskID: src.id, UserID: userID})
		} else {
			rows, err = q.ListDocumentAnnotations(ctx, sqlc.ListDocumentAnnotationsParams{DocumentID: src.id, UserID: userID})
		}
		if err != nil {
			return err
		}
		out = make([]api.Annotation, len(rows))
		for i, row := range rows {
			out[i] = annotation(row)
		}
		return nil
	})
	return out, err
}

func (s *Service) ProjectAnnotations(ctx context.Context, userID, id uuid.UUID, kind *api.AnnotationKind) ([]api.ProjectAnnotation, error) {
	var out []api.ProjectAnnotation
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		if _, err := q.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: id, UserID: userID}); err != nil {
			return err
		}
		params := sqlc.ListProjectAnnotationsParams{ProjectID: id, UserID: userID}
		if kind != nil {
			params.Kind = pgtype.Text{String: string(*kind), Valid: true}
		}
		rows, err := q.ListProjectAnnotations(ctx, params)
		if err != nil {
			return err
		}
		out = make([]api.ProjectAnnotation, len(rows))
		for i, row := range rows {
			a := annotation(row.Annotation)
			out[i] = api.ProjectAnnotation{
				Id: a.Id, DocumentId: a.DocumentId, TaskId: a.TaskId, ProjectId: a.ProjectId, Kind: a.Kind,
				Color: a.Color, Body: a.Body, Selector: a.Selector, ResolvedAt: a.ResolvedAt, TranslationLang: a.TranslationLang,
				CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt, DocumentTitle: pointer(row.DocumentTitle), TaskTitle: pointer(row.TaskTitle),
			}
		}
		return nil
	})
	return out, err
}

func annotation(row sqlc.Annotation) api.Annotation {
	out := api.Annotation{
		Id: row.ID, ProjectId: row.ProjectID, DocumentId: uuidPointer(row.DocumentID), TaskId: uuidPointer(row.TaskID), Kind: api.AnnotationKind(row.Kind),
		TranslationLang: translationLang(row.TranslationLang), Selector: selector(row.Exact, row.Prefix, row.Suffix, row.StartOffset, row.EndOffset),
		Body: pointer(row.Body), ResolvedAt: row.ResolvedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if row.Color.Valid {
		color := api.HighlightColor(row.Color.String)
		out.Color = &color
	}
	return out
}

func selector(exact, prefix, suffix pgtype.Text, start, end pgtype.Int8) *api.TextSelector {
	if !exact.Valid {
		return nil
	}
	return &api.TextSelector{Exact: exact.String, Prefix: pointer(prefix), Suffix: pointer(suffix), Start: int(start.Int64), End: int(end.Int64)}
}

func (s *Service) Ask(ctx context.Context, userID uuid.UUID, src readingSource, input api.QuestionCreate) (api.DocQuestion, error) {
	if err := src.check(ctx, s.q, userID); err != nil {
		return api.DocQuestion{}, err
	}
	lang, err := s.checkTranslation(ctx, userID, src, input.TranslationLang)
	if err != nil {
		return api.DocQuestion{}, err
	}
	tier := jobs.DocQuestionTier(string(input.Mode))
	if input.Mode == api.Ask && (input.Question == nil || strings.TrimSpace(*input.Question) == "") {
		return api.DocQuestion{}, invalidInput("متن پرسش را وارد کنید.")
	}
	if tier == ai.Weak && input.Selector == nil {
		return api.DocQuestion{}, invalidInput("ابتدا بخشی از متن را انتخاب کنید.")
	}
	sel, err := selectorColumns(input.Selector)
	if err != nil {
		return api.DocQuestion{}, err
	}
	questionText, target := text(input.Question), text(input.TargetLang)
	if err := s.ai.Preflight(ctx, userID, tier); err != nil {
		return api.DocQuestion{}, err
	}
	var out api.DocQuestion
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var row sqlc.DocQuestion
		var err error
		if src.lesson {
			row, err = q.InsertTaskQuestion(ctx, sqlc.InsertTaskQuestionParams{
				UserID: userID, SourceID: src.id, Mode: string(input.Mode), Question: questionText, TargetLang: target,
				Exact: sel.exact, Prefix: sel.prefix, Suffix: sel.suffix, StartOffset: sel.start, EndOffset: sel.end,
			})
		} else {
			row, err = q.InsertDocQuestion(ctx, sqlc.InsertDocQuestionParams{
				UserID: userID, SourceID: src.id, Mode: string(input.Mode), Question: questionText, TargetLang: target,
				Exact: sel.exact, Prefix: sel.prefix, Suffix: sel.suffix, StartOffset: sel.start, EndOffset: sel.end,
				TranslationLang: lang,
			})
		}
		if err != nil {
			return err
		}
		out = question(row)
		return s.jobs.EnqueueDocQuestion(ctx, tx, jobs.DocQuestionArgs{UserID: userID, QuestionID: row.ID, CreatedAt: row.CreatedAt})
	})
	return out, err
}

func (s *Service) Questions(ctx context.Context, userID uuid.UUID, src readingSource) ([]api.DocQuestion, error) {
	var out []api.DocQuestion
	err := s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		if err := src.check(ctx, q, userID); err != nil {
			return err
		}
		var rows []sqlc.DocQuestion
		var err error
		if src.lesson {
			rows, err = q.ListTaskQuestions(ctx, sqlc.ListTaskQuestionsParams{TaskID: src.id, UserID: userID})
		} else {
			rows, err = q.ListDocQuestions(ctx, sqlc.ListDocQuestionsParams{DocumentID: src.id, UserID: userID})
		}
		if err != nil {
			return err
		}
		out = make([]api.DocQuestion, len(rows))
		for i, row := range rows {
			out[i] = question(row)
		}
		return nil
	})
	return out, err
}

func (s *Service) Question(ctx context.Context, userID, id uuid.UUID) (api.DocQuestion, error) {
	row, err := s.q.GetDocQuestion(ctx, sqlc.GetDocQuestionParams{ID: id, UserID: userID})
	return question(row), err
}

func (s *Service) DeleteQuestion(ctx context.Context, userID, id uuid.UUID) error {
	return deleted(s.q.DeleteDocQuestion(ctx, sqlc.DeleteDocQuestionParams{ID: id, UserID: userID}))
}

func question(row sqlc.DocQuestion) api.DocQuestion {
	return api.DocQuestion{
		Id: row.ID, DocumentId: uuidPointer(row.DocumentID), TaskId: uuidPointer(row.TaskID), Mode: api.QuestionMode(row.Mode), Status: api.QuestionStatus(row.Status),
		Question: pointer(row.Question), Answer: pointer(row.Answer), Error: pointer(row.Error), CreatedAt: row.CreatedAt,
		TranslationLang: translationLang(row.TranslationLang), Selector: selector(row.Exact, row.Prefix, row.Suffix, row.StartOffset, row.EndOffset),
	}
}
