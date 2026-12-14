package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/reading"
)

func TestDocQuestionWorker(t *testing.T) {
	ctx := context.Background()
	e := newAssessEnv(t)
	src := e.source(t, "text", "Cache handbook", "Learning to use a **query cache** in the browser.")
	if err := (&IngestWorker{Pool: e.runner.Pool, Queries: e.q, Log: discard}).Work(ctx, job(IngestArgs{SourceID: src, UserID: e.user})); err != nil {
		t.Fatal(err)
	}
	docs, err := e.q.ListDocuments(ctx, sqlc.ListDocumentsParams{ProjectID: e.project, UserID: e.user})
	if err != nil || len(docs) != 1 {
		t.Fatalf("documents: %v, %v", docs, err)
	}
	e.exec("INSERT INTO assessments (project_id, user_id, status, result) VALUES ($1, $2, 'completed', '{\"level\":\"beginner\"}')", e.project, e.user)
	_, err = e.q.UpsertLearnerProfile(ctx, sqlc.UpsertLearnerProfileParams{
		UserID: e.user, DailyMinutes: 30, StudyHabit: "moderate", PreferredTimes: []string{"night"},
		Seriousness: "career", Structure: "flexible", Methods: []string{"practice"}, KnownTopics: []string{"HTTP"},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, mode, want string
		replies          []any
		tier             ai.Tier
	}{
		{"answer", "ask", "ready", []any{"**پاسخ**"}, ai.Medium},
		{"retry truncation", "explain", "ready", []any{ai.Response{Truncated: true}, "**پاسخ**"}, ai.Medium},
		{"translate defaults to Persian", "translate", "ready", []any{"**پاسخ**"}, ai.Weak},
		{"provider failure", "simplify", "failed", []any{ai.ErrQuotaExceeded}, ai.Weak},
		{"two truncations", "explain", "failed", []any{ai.Response{Truncated: true}, ai.Response{Truncated: true}}, ai.Medium},
		{"stale", "explain", "pending", nil, ai.Medium},
		{"deleted during completion", "explain", "", []any{"**پاسخ**"}, ai.Medium},
		{"superseded during completion", "explain", "pending", []any{"**پاسخ**"}, ai.Medium},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row, err := e.q.InsertDocQuestion(ctx, sqlc.InsertDocQuestionParams{
				UserID: e.user, SourceID: docs[0].ID, Mode: tc.mode, Question: textVal("چرا؟"), Exact: textVal("a query cache"),
				StartOffset: pgtype.Int8{Int64: 0, Valid: true}, EndOffset: pgtype.Int8{Int64: 13, Valid: true},
			})
			if err != nil {
				t.Fatal(err)
			}
			arg := DocQuestionArgs{UserID: e.user, QuestionID: row.ID, CreatedAt: row.CreatedAt}
			fake := &scriptedAI{replies: tc.replies}
			worker := &DocQuestionWorker{Queries: e.q, AI: fake}
			switch tc.name {
			case "stale":
				arg.CreatedAt = arg.CreatedAt.Add(-time.Minute)
			case "deleted during completion":
				fake.hook = func(int) {
					if n, err := e.q.DeleteDocQuestion(ctx, sqlc.DeleteDocQuestionParams{ID: row.ID, UserID: e.user}); err != nil || n != 1 {
						t.Fatalf("delete: %d %v", n, err)
					}
				}
			case "superseded during completion":
				fake.hook = func(int) {
					if _, err := e.q.StartDocQuestion(ctx, sqlc.StartDocQuestionParams{ID: row.ID, UserID: e.user, CreatedAt: row.CreatedAt}); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err := worker.Work(ctx, job(arg)); err != nil {
				t.Fatal(err)
			}
			got, err := e.q.GetDocQuestion(ctx, sqlc.GetDocQuestionParams{ID: row.ID, UserID: e.user})
			if tc.want == "" {
				if !errors.Is(err, pgx.ErrNoRows) {
					t.Fatalf("deleted question: %v", err)
				}
				return
			}
			if err != nil || got.Status != tc.want || got.Answer.Valid != (tc.want == "ready") || got.Error.Valid != (tc.want == "failed") {
				t.Fatalf("question status = %s, answer present = %t, error present = %t, db error = %v", got.Status, got.Answer.Valid, got.Error.Valid, err)
			}
			if got.Answer.Valid && got.Answer.String != "**پاسخ**" {
				t.Fatal("Markdown answer was changed")
			}
			if got.Error.Valid && !strings.ContainsAny(got.Error.String, "مدلروزش") {
				t.Fatal("expected a Persian error")
			}
			if len(fake.reqs) != len(tc.replies) {
				t.Fatalf("model calls = %d, want %d", len(fake.reqs), len(tc.replies))
			}
			for i, req := range fake.reqs {
				if req.MaxTokens != 8192<<i || fake.tiers[i] != tc.tier || req.JSON != nil {
					t.Errorf("model call %d used %d tokens and tier %s", i, req.MaxTokens, fake.tiers[i])
				}
				for _, phrase := range []string{"Cache handbook", "TanStack Query", "beginner", "HTTP", "Learning to use a query cache"} {
					if !strings.Contains(req.User, phrase) {
						t.Errorf("prompt missing %q", phrase)
					}
				}
				if tc.mode == "translate" && !strings.Contains(req.User, `"targetLanguage":"fa"`) {
					t.Error("default translation language is missing")
				}
			}
			if tc.want == "ready" {
				if err := worker.Work(ctx, job(arg)); err != nil || len(fake.reqs) != len(tc.replies) {
					t.Fatalf("completed question ran again: %v", err)
				}
			}
		})
	}
}

func TestLessonQuestionWorker(t *testing.T) {
	ctx := context.Background()
	e := newAssessEnv(t)
	const passage = "Invalidate the query after a mutation"
	content := strings.Repeat("Unrelated background. ", 600) +
		"\n\n## Refreshing cached data\n\n**" + passage + "** to make the next fetch reflect the server's state."
	var taskID uuid.UUID
	err := e.runner.Pool.QueryRow(ctx, `WITH plan AS (
	INSERT INTO plans (project_id, user_id, status) VALUES ($1, $2, 'ready') RETURNING *
), step AS (
	INSERT INTO plan_steps (plan_id, user_id, position, title, summary)
	SELECT id, user_id, 1, 'Managing cached data', 'Summary' FROM plan RETURNING *
)
INSERT INTO plan_tasks (plan_id, step_id, user_id, position, kind, title, minutes, lesson_status, lesson_content)
SELECT plan_id, id, user_id, 1, 'lesson', 'Query invalidation', 10, 'ready', $3 FROM step RETURNING id`,
		e.project, e.user, content).Scan(&taskID)
	if err != nil {
		t.Fatal(err)
	}
	e.exec("INSERT INTO assessments (project_id, user_id, status, result) VALUES ($1, $2, 'completed', '{\"level\":\"beginner\"}')", e.project, e.user)
	_, err = e.q.UpsertLearnerProfile(ctx, sqlc.UpsertLearnerProfileParams{
		UserID: e.user, DailyMinutes: 30, StudyHabit: "moderate", PreferredTimes: []string{"night"},
		Seriousness: "career", Structure: "flexible", Methods: []string{"practice"}, KnownTopics: []string{"HTTP"},
	})
	if err != nil {
		t.Fatal(err)
	}
	row, err := e.q.InsertTaskQuestion(ctx, sqlc.InsertTaskQuestionParams{
		UserID: e.user, SourceID: taskID, Mode: "ask", Question: textVal("چه زمانی؟"), Exact: textVal(passage),
		StartOffset: pgtype.Int8{Int64: 0, Valid: true}, EndOffset: pgtype.Int8{Int64: int64(len(passage)), Valid: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptedAI{replies: []any{"**پاسخ درس**"}}
	worker := &DocQuestionWorker{Queries: e.q, AI: fake}
	if err := worker.Work(ctx, job(DocQuestionArgs{UserID: e.user, QuestionID: row.ID, CreatedAt: row.CreatedAt})); err != nil {
		t.Fatal(err)
	}
	got, err := e.q.GetDocQuestion(ctx, sqlc.GetDocQuestionParams{ID: row.ID, UserID: e.user})
	if err != nil || got.Status != "ready" || got.Answer.String != "**پاسخ درس**" ||
		!got.TaskID.Valid || uuid.UUID(got.TaskID.Bytes) != taskID || got.DocumentID.Valid {
		t.Fatalf("lesson question = %+v, error = %v", got, err)
	}
	if len(fake.reqs) != 1 || fake.tiers[0] != ai.Medium {
		t.Fatalf("lesson completion calls = %d, tiers = %v", len(fake.reqs), fake.tiers)
	}
	_, payload, _ := strings.Cut(fake.reqs[0].User, "\n\n")
	var input reading.QuestionInput
	if err := json.Unmarshal([]byte(payload), &input); err != nil {
		t.Fatal(err)
	}
	if input.Title != "Query invalidation" || input.StepTitle != "Managing cached data" || input.Goal != "یادگیری TanStack Query" ||
		input.Passage != passage || input.Question != "چه زمانی؟" || input.Level != "beginner" || len(input.Known) != 1 || input.Known[0] != "HTTP" ||
		!strings.Contains(input.Context, "Refreshing cached data") || !strings.Contains(input.Context, "the next fetch reflect the server's state") {
		t.Fatalf("lesson prompt = %+v", input)
	}
}

func TestTranslationQuestionWorker(t *testing.T) {
	ctx := context.Background()
	e := newAssessEnv(t)
	const original = "A sentence from the original document."
	sourceID := e.source(t, "text", "Cache handbook", original)
	ingest := &IngestWorker{Pool: e.runner.Pool, Queries: e.q, Log: discard}
	if err := ingest.Work(ctx, job(IngestArgs{SourceID: sourceID, UserID: e.user})); err != nil {
		t.Fatal(err)
	}
	docs, err := e.q.ListDocuments(ctx, sqlc.ListDocumentsParams{ProjectID: e.project, UserID: e.user})
	if err != nil || len(docs) != 1 {
		t.Fatalf("documents: %v, %v", docs, err)
	}
	const passage = "حافظهٔ نهان"
	translated := strings.Repeat("Unrelated background. ", 600) +
		"\n\n## پیش از انتخاب\n\nاز **" + passage + "** استفاده کنید."
	e.exec(`INSERT INTO doc_translations (document_id, user_id, lang, status, content)
		VALUES ($1, $2, 'en', 'ready', 'Wrong language version.'),
		       ($1, $2, 'fa', 'ready', $3)`, docs[0].ID, e.user, translated)

	row, err := e.q.InsertDocQuestion(ctx, sqlc.InsertDocQuestionParams{
		UserID: e.user, SourceID: docs[0].ID, Mode: "explain", Exact: textVal(passage), TranslationLang: textVal("fa"),
		StartOffset: pgtype.Int8{Int64: 0, Valid: true}, EndOffset: pgtype.Int8{Int64: int64(len([]rune(passage))), Valid: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	fake := &scriptedAI{replies: []any{"پاسخ"}}
	worker := &DocQuestionWorker{Queries: e.q, AI: fake}
	if err := worker.Work(ctx, job(DocQuestionArgs{UserID: e.user, QuestionID: row.ID, CreatedAt: row.CreatedAt})); err != nil {
		t.Fatal(err)
	}
	got, err := e.q.GetDocQuestion(ctx, sqlc.GetDocQuestionParams{ID: row.ID, UserID: e.user})
	if err != nil || got.Status != "ready" || got.Answer.String != "پاسخ" || got.TranslationLang.String != "fa" {
		t.Fatalf("translated question = %+v, error = %v", got, err)
	}
	if len(fake.reqs) != 1 {
		t.Fatalf("model calls = %d, want 1", len(fake.reqs))
	}
	_, payload, _ := strings.Cut(fake.reqs[0].User, "\n\n")
	var input reading.QuestionInput
	if err := json.Unmarshal([]byte(payload), &input); err != nil {
		t.Fatal(err)
	}
	if input.Passage != passage || !strings.Contains(input.Context, "پیش از انتخاب") ||
		!strings.Contains(input.Context, passage+" استفاده کنید.") ||
		strings.Contains(input.Context, original) || strings.Contains(input.Context, "Wrong language version.") {
		t.Fatalf("translation prompt = %+v", input)
	}
}
