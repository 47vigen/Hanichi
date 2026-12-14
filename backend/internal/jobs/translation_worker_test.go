package jobs

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

func TestDocTranslationWorker(t *testing.T) {
	ctx := context.Background()
	e := newAssessEnv(t)
	first := "# Heading\n\n" + strings.TrimSpace(strings.Repeat("First paragraph. ", 170)) + "\n\n"
	second := strings.TrimSpace(strings.Repeat("Second paragraph. ", 160)) + "\n\n"
	code := "```go\n" + strings.Repeat("println(1)\n", 500) + "```\n"
	source := first + second + code

	for _, tc := range []struct {
		name, lang, status, content string
		replies                     []any
		budgets                     []int
	}{
		{"progress and code passthrough", "fa", "ready", "## عنوان\n\nپاراگراف اول\n\nپاراگراف دوم\n\n" + code,
			[]any{"## عنوان\n\nپاراگراف اول", "پاراگراف دوم"}, []int{16384, 16384}},
		{"truncation retry", "en", "ready", "Heading\n\nTranslation two\n\n" + code,
			[]any{ai.Response{Text: "partial", Truncated: true}, "Heading", "Translation two"}, []int{16384, 32768, 16384}},
		{"provider failure", "fa", "failed", "", []any{ai.ErrQuotaExceeded}, []int{16384}},
		{"repeated truncation", "en", "failed", "", []any{ai.Response{Truncated: true}, ai.Response{Truncated: true}}, []int{16384, 32768}},
		{"deleted before work", "fa", "", "", nil, nil},
		{"deleted during completion", "fa", "", "", []any{"پاسخ"}, []int{16384}},
		{"superseded by another worker", "fa", "pending", "", []any{"پاسخ"}, []int{16384}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := e.source(t, "text", "Translation sample", source)
			doc, err := e.q.InsertDocument(ctx, sqlc.InsertDocumentParams{
				UserID: e.user, ProjectID: e.project, SourceID: src, Title: "Translation sample",
				Position: 1, Content: source, CharCount: int32(len(source)), Lang: textVal("en"),
			})
			if err != nil {
				t.Fatal(err)
			}
			translation, err := e.q.QueueDocTranslation(ctx, sqlc.QueueDocTranslationParams{UserID: e.user, DocumentID: doc, Lang: tc.lang})
			if err != nil {
				t.Fatal(err)
			}
			key := sqlc.GetDocTranslationParams{UserID: e.user, DocumentID: doc, Lang: tc.lang}
			args := DocTranslationArgs{TranslationID: translation.ID, UserID: e.user, CreatedAt: translation.CreatedAt}
			remove := func() {
				if err := e.q.DeleteSourceDocuments(ctx, sqlc.DeleteSourceDocumentsParams{SourceID: src, UserID: e.user}); err != nil {
					t.Fatal(err)
				}
			}
			fake := &scriptedAI{replies: tc.replies}
			switch tc.name {
			case "progress and code passthrough":
				fake.hook = func(call int) {
					current, err := e.q.GetDocTranslation(ctx, key)
					if want := int32(100 * (call - 1) / 3); err != nil || current.Status != "pending" || current.Progress != want {
						t.Fatalf("before call %d, status = %s, progress = %d, want %d, error = %v", call, current.Status, current.Progress, want, err)
					}
				}
			case "deleted before work":
				remove()
			case "deleted during completion":
				fake.hook = func(int) { remove() }
			case "superseded by another worker":
				fake.hook = func(int) {
					_, err := e.q.StartDocTranslation(ctx, sqlc.StartDocTranslationParams{ID: translation.ID, UserID: e.user, CreatedAt: translation.CreatedAt})
					if err != nil {
						t.Fatal(err)
					}
				}
			}
			worker := &DocTranslationWorker{Queries: e.q, AI: fake}
			if err := worker.Work(ctx, job(args)); err != nil {
				t.Fatal(err)
			}
			if len(fake.reqs) != len(tc.budgets) {
				t.Fatalf("model calls = %d, want %d", len(fake.reqs), len(tc.budgets))
			}
			for i, req := range fake.reqs {
				target := "Persian"
				if tc.lang == "en" {
					target = "English"
				}
				if req.MaxTokens != tc.budgets[i] || fake.tiers[i] != ai.Weak || req.JSON != nil ||
					!strings.Contains(req.System, "into "+target) {
					t.Errorf("call %d did not use the expected budget, tier and target", i+1)
				}
				if req.User != first && req.User != second {
					t.Errorf("call %d has unexpected Markdown", i+1)
				}
			}
			got, err := e.q.GetDocTranslation(ctx, key)
			if tc.status == "" {
				if !errors.Is(err, pgx.ErrNoRows) {
					t.Fatalf("deleted translation: %v", err)
				}
				return
			}
			if err != nil || got.Status != tc.status || got.Content.Valid != (tc.status == "ready") || got.Error.Valid != (tc.status == "failed") {
				t.Fatalf("status = %s, content present = %t, error present = %t, DB error = %v", got.Status, got.Content.Valid, got.Error.Valid, err)
			}
			switch got.Status {
			case "ready":
				if got.Content.String != tc.content || got.Progress != 100 {
					t.Fatal("unexpected translated Markdown or final progress")
				}
			case "failed":
				if !strings.Contains(got.Error.String, "دوباره تلاش کنید") {
					t.Errorf("expected Persian error, got %q", got.Error.String)
				}
			case "pending":
				if got.Progress != 0 {
					t.Errorf("stale job reported progress %d", got.Progress)
				}
			}
		})
	}
}
