package ai

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

func TestCompleteInjectsLearnerMemory(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	uid := dbtest.User(t, q, "learner@example.com")
	other := dbtest.User(t, q, "second@example.com")
	project, err := q.CreateProject(ctx, sqlc.CreateProjectParams{UserID: uid, Title: "عنوان پروژه", Goal: "یادگیری"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO learner_memories (user_id, status, summary, attempt_id)
		VALUES ($1, 'ready', 'مرورِ زبان', gen_random_uuid())`, uid)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO learner_memory_items (user_id, project_id, kind, text, source, pinned)
		VALUES ($1, NULL, 'note', 'نکتهٔ سنجاق‌شده', 'user', true),
		       ($1, NULL, 'note', 'نکتهٔ عمومی', 'ai', false),
		       ($1, $2, 'note', 'نکتهٔ پروژه', 'ai', false),
		       ($3, NULL, 'note', 'اطلاعات کاربر دیگر', 'user', true)`, uid, project.ID, other)
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewService(q, nil, Config{Defaults: defaults})
	if err != nil {
		t.Fatal(err)
	}
	p := &recordingProvider{}
	s.connect = func(context.Context, Setting) (Provider, error) { return p, nil }
	req := Request{ProjectID: project.ID, System: "Return only schema JSON.", User: "Explain loops.",
		MaxTokens: JSONMaxTokens, JSON: &JSONSchema{Name: "output"}}
	if _, err := s.Complete(ctx, uid, Weak, req); err != nil {
		t.Fatal(err)
	}
	got := p.request
	prompt := got.System
	for _, fragment := range []string{req.System, "<coach_persona>", "مرورِ زبان", "نکتهٔ سنجاق‌شده", "نکتهٔ پروژه", "نکتهٔ عمومی"} {
		if !strings.Contains(prompt, fragment) {
			t.Errorf("system prompt missing %q: %q", fragment, prompt)
		}
	}
	if strings.Contains(prompt, "اطلاعات کاربر دیگر") ||
		strings.Index(prompt, "نکتهٔ سنجاق‌شده") > strings.Index(prompt, "نکتهٔ پروژه") ||
		strings.Index(prompt, "نکتهٔ پروژه") > strings.Index(prompt, "نکتهٔ عمومی") {
		t.Fatalf("memory ordering or isolation failed: %q", prompt)
	}
	if got.JSON != req.JSON || got.User != req.User || got.MaxTokens != req.MaxTokens {
		t.Fatalf("structured request fields changed: %+v", got)
	}
}

func TestCompleteInjectsLearnerCardBeforeMemory(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	uid := dbtest.User(t, q, "card@example.com")
	other := dbtest.User(t, q, "card-other@example.com")
	for _, row := range []struct {
		user uuid.UUID
		card string
	}{
		{uid, `{"goal":{"value":"هدف کارت من","source":"user"},"focus":{"value":"تمرکز کارت","source":"ai"},"level":{"value":"","source":"ai"}}`},
		{other, `{"goal":{"value":"کارت کاربر دیگر","source":"user"}}`},
	} {
		if _, err := pool.Exec(ctx, `INSERT INTO learner_cards (user_id, card) VALUES ($1, $2)`, row.user, row.card); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO learner_memories (user_id, status, summary, attempt_id)
		VALUES ($1, 'ready', 'خلاصهٔ حافظه', gen_random_uuid())`, uid); err != nil {
		t.Fatal(err)
	}
	// The stale item is ordered after the fresh one even though it is newer.
	if _, err := pool.Exec(ctx, `INSERT INTO learner_memory_items (user_id, kind, text, source, stale, updated_at) VALUES
		($1, 'note', 'نکتهٔ کهنه', 'ai', true, now()), ($1, 'note', 'نکتهٔ تازه', 'ai', false, now() - interval '1 day')`, uid); err != nil {
		t.Fatal(err)
	}
	s, err := NewService(q, nil, Config{Defaults: defaults})
	if err != nil {
		t.Fatal(err)
	}
	p := &recordingProvider{}
	s.connect = func(context.Context, Setting) (Provider, error) { return p, nil }
	req := Request{System: "Return only schema JSON.", User: "Explain loops.", MaxTokens: JSONMaxTokens, JSON: &JSONSchema{Name: "output"}}
	if _, err := s.Complete(ctx, uid, Weak, req); err != nil {
		t.Fatal(err)
	}
	prompt := p.request.System
	card, summary, fresh, stale := strings.Index(prompt, "هدف: هدف کارت من"), strings.Index(prompt, "خلاصهٔ حافظه"),
		strings.Index(prompt, "نکتهٔ تازه"), strings.Index(prompt, "نکتهٔ کهنه")
	if card < 0 || !strings.Contains(prompt, "تمرکز فعلی: تمرکز کارت") || strings.Contains(prompt, "سطح:") ||
		strings.Contains(prompt, "کارت کاربر دیگر") {
		t.Fatalf("card lines: %q", prompt)
	}
	if !(card < summary && summary < fresh && fresh < stale) {
		t.Fatalf("expected card, summary, fresh, stale order; got %d %d %d %d in %q", card, summary, fresh, stale, prompt)
	}
}
