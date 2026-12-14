package jobs

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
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
				UserID: e.user, DocumentID: docs[0].ID, Mode: tc.mode, Question: textVal("چرا؟"), Exact: textVal("a query cache"),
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
