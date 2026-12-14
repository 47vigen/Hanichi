package practice

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/assess"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/planning"
	"github.com/mahtifarahani/hanichishi/backend/internal/reading"
)

type excerpt struct {
	Title   string `json:"title"`
	Passage string `json:"passage,omitempty"`
	Note    string `json:"note,omitempty"`
	Context string `json:"context"`
}

type cardGrounding struct {
	Excerpts []excerpt          `json:"excerpts,omitempty"`
	Concepts []planning.Concept `json:"concepts,omitempty"`
}

type CardMaterial struct {
	Source       string
	AnnotationID pgtype.UUID
	DocumentID   pgtype.UUID
	TaskID       pgtype.UUID
	Count        int
	grounding    cardGrounding
}

func LoadCardMaterial(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID, input api.CardGenerateInput) (CardMaterial, error) {
	m := CardMaterial{Count: 8}
	if input.Count != nil {
		m.Count = *input.Count
	}
	sources := 0
	for _, present := range []bool{input.AnnotationIds != nil, input.TaskId != nil, input.DocumentId != nil, input.ConceptKeys != nil} {
		if present {
			sources++
		}
	}
	if sources != 1 || m.Count < 1 || m.Count > 20 ||
		(input.Selector != nil && input.TaskId == nil && input.DocumentId == nil) {
		return m, InvalidInput("تنها یک منبع معتبر برای ساخت کارت انتخاب کنید.")
	}

	switch {
	case input.TaskId != nil:
		m.Source, m.TaskID = "lesson", DBUUID(input.TaskId)
		row, err := q.GetPracticeLesson(ctx, sqlc.GetPracticeLessonParams{ID: *input.TaskId, UserID: userID, ProjectID: projectID})
		if err != nil {
			return m, err
		}
		if row.Kind != "lesson" || row.LessonStatus != "ready" {
			return m, InvalidInput("این درس هنوز آماده نیست.")
		}
		ex, err := selectedExcerpt(row.Title, row.LessonContent.String, input.Selector)
		m.grounding.Excerpts = []excerpt{ex}
		return m, err
	case input.DocumentId != nil:
		m.Source, m.DocumentID = "document", DBUUID(input.DocumentId)
		row, err := q.GetPracticeDocument(ctx, sqlc.GetPracticeDocumentParams{ID: *input.DocumentId, UserID: userID, ProjectID: projectID})
		if err != nil {
			return m, err
		}
		if row.Status != "ready" {
			return m, InvalidInput("این سند هنوز آماده نیست.")
		}
		ex, err := selectedExcerpt(row.Title, row.Content, input.Selector)
		m.grounding.Excerpts = []excerpt{ex}
		return m, err
	case input.AnnotationIds != nil:
		m.Source = "annotation"
		ids := *input.AnnotationIds
		if len(ids) == 0 || len(ids) > 50 {
			return m, InvalidInput("دست‌کم یک نشانه برای ساخت کارت انتخاب کنید.")
		}
		byID := make(map[uuid.UUID]sqlc.ListPracticeAnnotationsRow, len(ids))
		rows, err := q.ListPracticeAnnotations(ctx, sqlc.ListPracticeAnnotationsParams{UserID: userID, ProjectID: projectID, Ids: ids})
		if err != nil {
			return m, err
		}
		for _, row := range rows {
			byID[row.Annotation.ID] = row
		}
		seen := make(map[uuid.UUID]bool, len(ids))
		for _, id := range ids {
			if seen[id] {
				continue
			}
			seen[id] = true
			row, ok := byID[id]
			if !ok {
				return m, pgx.ErrNoRows
			}
			a := row.Annotation
			if strings.TrimSpace(row.Content) == "" || (!a.Exact.Valid && strings.TrimSpace(a.Body.String) == "") {
				return m, InvalidInput("متن یکی از نشانه‌ها آماده نیست.")
			}
			passage := reading.Passage{Exact: a.Exact.String, Prefix: a.Prefix.String, Suffix: a.Suffix.String,
				Start: a.StartOffset.Int64, End: a.EndOffset.Int64}
			budget := min(6000, 30000/len(ids))
			m.grounding.Excerpts = append(m.grounding.Excerpts, excerpt{
				Title: row.Title, Passage: clip(passage.Exact, budget), Note: clip(a.Body.String, budget),
				Context: clipContext(reading.Context(row.Content, passage), passage.Exact, budget),
			})
			if len(m.grounding.Excerpts) == 1 {
				m.DocumentID, m.TaskID = a.DocumentID, a.TaskID
			}
			if m.DocumentID != a.DocumentID {
				m.DocumentID = pgtype.UUID{}
			}
			if m.TaskID != a.TaskID {
				m.TaskID = pgtype.UUID{}
			}
		}
		if len(seen) == 1 {
			m.AnnotationID = DBUUID(&ids[0])
		}
	default:
		m.Source = "concept"
		if len(*input.ConceptKeys) == 0 || len(*input.ConceptKeys) > 20 {
			return m, InvalidInput("دست‌کم یک مفهوم برای ساخت کارت انتخاب کنید.")
		}
		concepts, err := loadConcepts(ctx, q, userID, projectID)
		if err != nil {
			return m, err
		}
		if len(concepts) == 0 {
			return m, InvalidInput("ابتدا ارزیابی پروژه را کامل کنید.")
		}
		ids, err := conceptIDs(ctx, q, userID, projectID)
		if err != nil {
			return m, err
		}
		for _, key := range *input.ConceptKeys {
			// The API exposes concepts by UUID; internal keys (c1, c2, …) are accepted too.
			i, ok := assess.ParseKey(key)
			if id, err := uuid.Parse(key); err == nil {
				i, ok = slices.Index(ids, id), slices.Contains(ids, id)
			}
			if !ok || i >= len(concepts) {
				return m, pgx.ErrNoRows
			}
			if !slices.ContainsFunc(m.grounding.Concepts, func(c planning.Concept) bool { return c.Key == concepts[i].Key }) {
				m.grounding.Concepts = append(m.grounding.Concepts, concepts[i])
			}
		}
	}
	return m, nil
}

func selectedExcerpt(title, content string, sel *api.TextSelector) (excerpt, error) {
	if strings.TrimSpace(content) == "" {
		return excerpt{}, InvalidInput("متنی برای ساخت کارت وجود ندارد.")
	}
	out := excerpt{Title: title, Context: clip(content, 48000)}
	if sel != nil {
		if !ValidText(sel.Exact, 4000) || sel.Start < 0 || sel.End <= sel.Start {
			return excerpt{}, InvalidInput("متن و محدودهٔ انتخاب‌شده معتبر نیست.")
		}
		p := reading.Passage{Exact: sel.Exact, Start: int64(sel.Start), End: int64(sel.End)}
		if sel.Prefix != nil {
			p.Prefix = *sel.Prefix
		}
		if sel.Suffix != nil {
			p.Suffix = *sel.Suffix
		}
		selection, ok := reading.SelectionContext(content, p)
		if !ok {
			return excerpt{}, InvalidInput("بخش انتخاب‌شده در متن پیدا نشد.")
		}
		out.Passage, out.Context = p.Exact, selection
	}
	return out, nil
}

func clip(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}

func clipContext(context, quote string, budget int) string {
	if pos := strings.Index(context, quote); quote != "" && pos >= 0 {
		left := []rune(context[:pos])
		padding := budget / 2
		return string(left[max(0, len(left)-padding):]) + clip(context[pos:], padding)
	}
	return clip(context, budget)
}

// conceptIDs returns the completed assessment's concept IDs in the same order as loadConcepts.
func conceptIDs(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID) ([]uuid.UUID, error) {
	row, err := q.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{UserID: userID, ProjectID: projectID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.Status != "completed") {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := q.ListAssessmentConcepts(ctx, sqlc.ListAssessmentConceptsParams{UserID: userID, AssessmentID: row.ID})
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	return ids, nil
}

func loadConcepts(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID) ([]planning.Concept, error) {
	row, err := q.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{UserID: userID, ProjectID: projectID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && row.Status != "completed") {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := q.ListAssessmentConcepts(ctx, sqlc.ListAssessmentConceptsParams{UserID: userID, AssessmentID: row.ID})
	if err != nil {
		return nil, err
	}
	keys := make(map[uuid.UUID]string, len(rows))
	for i, r := range rows {
		keys[r.ID] = assess.Key(i)
	}
	out := make([]planning.Concept, 0, len(rows))
	for _, r := range rows {
		c := planning.Concept{Key: keys[r.ID], Title: r.Title, Summary: r.Summary, Mastery: r.Mastery.String,
			MasteryNote: r.MasteryNote.String, SelfRating: r.SelfRating.String, Analogy: r.Analogy.String}
		for _, id := range r.PrerequisiteIds {
			if key, ok := keys[id]; ok {
				c.Prerequisites = append(c.Prerequisites, key)
			}
		}
		out = append(out, c)
	}
	return out, nil
}

func conceptTitles(concepts []planning.Concept) map[string]string {
	titles := make(map[string]string, len(concepts))
	for _, c := range concepts {
		titles[c.Key] = c.Title
	}
	return titles
}

func canonicalConceptKey(s string, titles map[string]string) string {
	if i, ok := assess.ParseKey(strings.TrimSpace(strings.Trim(s, "`"))); ok {
		if key := assess.Key(i); titles[key] != "" {
			return key
		}
	}
	return ""
}
