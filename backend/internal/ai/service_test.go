package ai

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/crypto"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

// fakeStore is an in-memory stand-in for the sqlc queries; ReserveAIRequest mirrors the SQL.
type fakeStore struct {
	mu       sync.Mutex
	settings map[string]sqlc.AiSetting // tier -> row, single user
	requests map[string]int            // day|tier
	tokens   map[string][2]int64
}

func newFakeStore() *fakeStore {
	return &fakeStore{settings: map[string]sqlc.AiSetting{}, requests: map[string]int{}, tokens: map[string][2]int64{}}
}

func usageKey(day time.Time, tier string) string { return day.Format("2006-01-02") + "|" + tier }

func (f *fakeStore) GetAISetting(_ context.Context, a sqlc.GetAISettingParams) (sqlc.AiSetting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.settings[a.Tier]
	if !ok {
		return sqlc.AiSetting{}, pgx.ErrNoRows
	}
	return row, nil
}
func (f *fakeStore) ListAISettings(context.Context, uuid.UUID) ([]sqlc.AiSetting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []sqlc.AiSetting
	for _, r := range f.settings {
		out = append(out, r)
	}
	return out, nil
}
func (f *fakeStore) UpsertAISetting(_ context.Context, a sqlc.UpsertAISettingParams) (sqlc.AiSetting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row := sqlc.AiSetting{UserID: a.UserID, Tier: a.Tier, Provider: a.Provider, Model: a.Model, BaseUrl: a.BaseUrl,
		ApiKeyCiphertext: a.ApiKeyCiphertext, ApiKeyHint: a.ApiKeyHint, KeyVersion: a.KeyVersion, UpdatedAt: time.Now()}
	f.settings[a.Tier] = row
	return row, nil
}
func (f *fakeStore) UpdateAISettingModel(_ context.Context, a sqlc.UpdateAISettingModelParams) (sqlc.AiSetting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row, ok := f.settings[a.Tier]
	if !ok {
		return sqlc.AiSetting{}, pgx.ErrNoRows
	}
	row.Model, row.BaseUrl = a.Model, a.BaseUrl
	f.settings[a.Tier] = row
	return row, nil
}
func (f *fakeStore) DeleteAISetting(_ context.Context, a sqlc.DeleteAISettingParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.settings, a.Tier)
	return nil
}
func (f *fakeStore) ListAIUsageToday(_ context.Context, a sqlc.ListAIUsageTodayParams) ([]sqlc.ListAIUsageTodayRow, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []sqlc.ListAIUsageTodayRow
	for _, t := range Tiers {
		if n := f.requests[usageKey(a.Day, string(t))]; n > 0 {
			out = append(out, sqlc.ListAIUsageTodayRow{Tier: string(t), Requests: int32(n)})
		}
	}
	return out, nil
}
func (f *fakeStore) ReserveAIRequest(_ context.Context, a sqlc.ReserveAIRequestParams) (int32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := usageKey(a.Day, a.Tier)
	if f.requests[k] >= int(a.DailyLimit) {
		return 0, pgx.ErrNoRows
	}
	f.requests[k]++
	return int32(f.requests[k]), nil
}
func (f *fakeStore) CountAIRequest(_ context.Context, a sqlc.CountAIRequestParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests[usageKey(a.Day, a.Tier)]++
	return nil
}
func (f *fakeStore) AddAITokens(_ context.Context, a sqlc.AddAITokensParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	k := usageKey(a.Day, a.Tier)
	t := f.tokens[k]
	f.tokens[k] = [2]int64{t[0] + a.TokensIn, t[1] + a.TokensOut}
	return nil
}

type fakeProvider struct {
	got Setting
	err error
}

func (p *fakeProvider) Complete(context.Context, Request) (Response, error) {
	return Response{Text: "ok", InputTokens: 7, OutputTokens: 3}, p.err
}

func newTestService(t *testing.T, st *fakeStore, cfg Config) (*Service, *fakeProvider) {
	t.Helper()
	keys, err := crypto.NewKeyring("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=") // 32 bytes of test data
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewService(st, keys, cfg)
	if err != nil {
		t.Fatal(err)
	}
	fp := &fakeProvider{}
	s.connect = func(_ context.Context, set Setting) (Provider, error) { fp.got = set; return fp, nil }
	s.now = func() time.Time { return time.Date(2026, 12, 14, 23, 59, 0, 0, time.UTC) }
	return s, fp
}

var defaults = map[Tier]Default{
	Strong: {Kind: Anthropic, Model: "claude-opus-5-5", APIKey: "server-key-strong"},
	Weak:   {Kind: OpenAICompatible, Model: "small", APIKey: "server-key-weak", BaseURL: "https://llm.example.com/v1"},
}

func TestResolve(t *testing.T) {
	s, _ := newTestService(t, newFakeStore(), Config{Defaults: defaults, DailyLimits: map[Tier]int{Strong: 2}})
	userRow := &sqlc.AiSetting{Provider: "openai", Model: "gpt-x", ApiKeyHint: "…abcd", UpdatedAt: time.Now()}

	tests := []struct {
		name       string
		tier       Tier
		row        *sqlc.AiSetting
		used       int
		wantSource Source
		wantKind   Kind
		wantLimit  int // 0 = no quota expected
	}{
		{"user row wins over default", Strong, userRow, 1, SourceUser, OpenAI, 0},
		{"default when no row", Strong, nil, 1, SourceDefault, Anthropic, 2},
		{"default limit falls back to built-in", Weak, nil, 0, SourceDefault, OpenAICompatible, 200},
		{"none without row or default", Medium, nil, 0, SourceNone, "", 0},
		{"user row on tier without default", Medium, userRow, 0, SourceUser, OpenAI, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := s.resolve(tt.tier, tt.row, tt.used)
			if e.Source != tt.wantSource || e.Kind != tt.wantKind {
				t.Fatalf("got %s/%s, want %s/%s", e.Source, e.Kind, tt.wantSource, tt.wantKind)
			}
			if tt.wantLimit == 0 {
				if e.Quota != nil {
					t.Fatal("unexpected quota")
				}
			} else if e.Quota == nil || e.Quota.Limit != tt.wantLimit || e.Quota.Used != tt.used {
				t.Fatalf("quota = %+v, want limit %d used %d", e.Quota, tt.wantLimit, tt.used)
			}
			if (e.Source == SourceUser) != (e.KeyHint != "") {
				t.Fatalf("key hint %q for source %s", e.KeyHint, e.Source)
			}
		})
	}
}

func TestSettingsListsThreeTiersInOrder(t *testing.T) {
	s, _ := newTestService(t, newFakeStore(), Config{Defaults: defaults})
	effs, err := s.Settings(context.Background(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(effs[0].Tier, " ", effs[1].Tier, " ", effs[2].Tier, " ", len(effs))
	if got != "strong medium weak 3" {
		t.Fatalf("got %s", got)
	}
	if effs[0].Source != SourceDefault || effs[1].Source != SourceNone || effs[2].Source != SourceDefault {
		t.Fatalf("sources: %s %s %s", effs[0].Source, effs[1].Source, effs[2].Source)
	}
}

func TestNewServiceRejectsPartialDefaults(t *testing.T) {
	keys, _ := crypto.NewKeyring("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	tests := []struct {
		name string
		def  Default
	}{
		{"missing key", Default{Kind: Anthropic, Model: "m"}},
		{"missing model", Default{Kind: Anthropic, APIKey: "k"}},
		{"unknown provider", Default{Kind: "x", Model: "m", APIKey: "k"}},
		{"compatible without base url", Default{Kind: OpenAICompatible, Model: "m", APIKey: "k"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewService(newFakeStore(), keys, Config{Defaults: map[Tier]Default{Weak: tt.def}}); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestQuotaOnDefaultKey(t *testing.T) {
	st := newFakeStore()
	s, fp := newTestService(t, st, Config{Defaults: defaults, DailyLimits: map[Tier]int{Strong: 2, Weak: 0}})
	ctx, user := context.Background(), uuid.New()
	req := Request{User: "hi", MaxTokens: 8}

	for i := 1; i <= 2; i++ {
		if _, err := s.Complete(ctx, user, Strong, req); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if fp.got.APIKey != "server-key-strong" {
		t.Fatal("default key not used")
	}
	if _, err := s.Complete(ctx, user, Strong, req); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("3rd call: err = %v, want ErrQuotaExceeded", err)
	}
	if _, err := s.Complete(ctx, user, Weak, req); !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("limit 0: err = %v, want ErrQuotaExceeded", err)
	}
	if _, err := s.Complete(ctx, user, Medium, req); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("no key: err = %v, want ErrNotConfigured", err)
	}
	if tok := st.tokens[usageKey(s.day(), "strong")]; tok != [2]int64{14, 6} {
		t.Fatalf("tokens = %v", tok)
	}

	effs, _ := s.Settings(ctx, user)
	if q := effs[0].Quota; q == nil || q.Used != 2 || q.Limit != 2 {
		t.Fatalf("quota = %+v", q)
	}

	// A new UTC day starts a fresh count.
	s.now = func() time.Time { return time.Date(2026, 12, 15, 0, 1, 0, 0, time.UTC) }
	if _, err := s.Complete(ctx, user, Strong, req); err != nil {
		t.Fatalf("next day: %v", err)
	}
}

func TestQuotaIsAtomicUnderConcurrency(t *testing.T) {
	s, _ := newTestService(t, newFakeStore(), Config{Defaults: defaults, DailyLimits: map[Tier]int{Strong: 5}})
	var wg sync.WaitGroup
	var mu sync.Mutex
	user := uuid.New()
	ok := 0
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Complete(context.Background(), user, Strong, Request{User: "x", MaxTokens: 1}); err == nil {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok != 5 {
		t.Fatalf("one user got %d requests through, want exactly 5", ok)
	}
}

func TestUserKeyFlow(t *testing.T) {
	st := newFakeStore()
	s, fp := newTestService(t, st, Config{Defaults: defaults, DailyLimits: map[Tier]int{Strong: 1}})
	ctx, user := context.Background(), uuid.New()
	key := "sk-user-secret-1234"

	eff, err := s.Save(ctx, user, Strong, SaveInput{Kind: OpenAI, Model: "gpt-x", APIKey: &key})
	if err != nil {
		t.Fatal(err)
	}
	if eff.Source != SourceUser || eff.KeyHint != "…1234" {
		t.Fatalf("eff = %+v", eff)
	}
	row := st.settings["strong"]
	if string(row.ApiKeyCiphertext) == key || len(row.ApiKeyCiphertext) == 0 {
		t.Fatal("key stored in clear or missing")
	}

	// The user key is used and is not limited by the default key's quota.
	for i := 0; i < 3; i++ {
		if _, err := s.Complete(ctx, user, Strong, Request{User: "hi", MaxTokens: 8}); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if fp.got.APIKey != key || fp.got.Kind != OpenAI {
		t.Fatalf("provider got %s/%q", fp.got.Kind, fp.got.APIKey)
	}
	if st.requests[usageKey(s.day(), "strong")] != 3 {
		t.Fatal("user-key requests should still be counted")
	}

	// Model-only change keeps the key.
	if _, err := s.Save(ctx, user, Strong, SaveInput{Kind: OpenAI, Model: "gpt-y"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Complete(ctx, user, Strong, Request{User: "hi", MaxTokens: 8}); err != nil || fp.got.Model != "gpt-y" || fp.got.APIKey != key {
		t.Fatalf("after model change: %v, %+v", err, fp.got.Model)
	}

	// Copying another row's ciphertext must not decrypt (AAD binds user and tier).
	other := st.settings["strong"]
	st.settings["medium"] = other
	if _, err := s.Complete(ctx, user, Medium, Request{User: "hi", MaxTokens: 8}); err == nil {
		t.Fatal("ciphertext moved between tiers still decrypted")
	}

	if err := s.Delete(ctx, user, Strong); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, user, Strong); err != nil {
		t.Fatalf("delete not idempotent: %v", err)
	}
}

func TestProviderFailureIsClassified(t *testing.T) {
	s, fp := newTestService(t, newFakeStore(), Config{Defaults: defaults})
	fp.err = context.DeadlineExceeded
	_, err := s.Complete(context.Background(), uuid.New(), Strong, Request{User: "x", MaxTokens: 1})
	var f *Failure
	if !errors.As(err, &f) || f.Kind != FailTimeout || f.Message == "" {
		t.Fatalf("err = %v", err)
	}
}
