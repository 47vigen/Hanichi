package ai

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/crypto"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

// Default is the server's shared key for one tier (from env). Zero Kind means none.
type Default struct {
	Kind    Kind
	Model   string
	BaseURL string
	APIKey  string
}

// Config is what the service needs from the environment.
type Config struct {
	Defaults    map[Tier]Default
	DailyLimits map[Tier]int // requests per user per day through the default key
	// AllowPrivateBaseURL lets openai_compatible endpoints resolve to private or internal
	// addresses (a LAN model server). Off by default; localhost is always allowed.
	AllowPrivateBaseURL bool
}

// DefaultDailyLimits applies when AI_FREE_DAILY_REQUESTS_<TIER> is unset.
var DefaultDailyLimits = map[Tier]int{Strong: 5, Medium: 50, Weak: 200}

type Source string

const (
	SourceUser    Source = "user"
	SourceDefault Source = "default"
	SourceNone    Source = "none"
)

type Quota struct{ Limit, Used int }

// Effective is the setting that actually serves a tier. It carries no plaintext key.
type Effective struct {
	Tier      Tier
	Source    Source
	Kind      Kind
	Model     string
	BaseURL   string
	KeyHint   string // only for SourceUser
	UpdatedAt *time.Time
	Quota     *Quota // only for SourceDefault

	row *sqlc.AiSetting // set for SourceUser
}

// store is the subset of *sqlc.Queries the service uses (faked in tests).
type store interface {
	GetAISetting(context.Context, sqlc.GetAISettingParams) (sqlc.AiSetting, error)
	ListAISettings(context.Context, uuid.UUID) ([]sqlc.AiSetting, error)
	UpsertAISetting(context.Context, sqlc.UpsertAISettingParams) (sqlc.AiSetting, error)
	UpdateAISettingModel(context.Context, sqlc.UpdateAISettingModelParams) (sqlc.AiSetting, error)
	DeleteAISetting(context.Context, sqlc.DeleteAISettingParams) error
	ListAIUsageToday(context.Context, sqlc.ListAIUsageTodayParams) ([]sqlc.ListAIUsageTodayRow, error)
	ReserveAIRequest(context.Context, sqlc.ReserveAIRequestParams) (int32, error)
	CountAIRequest(context.Context, sqlc.CountAIRequestParams) error
	AddAITokens(context.Context, sqlc.AddAITokensParams) error
}

type Service struct {
	q       store
	keys    *crypto.Keyring
	cfg     Config
	now     func() time.Time
	connect func(context.Context, Setting) (Provider, error)
}

func NewService(q store, keys *crypto.Keyring, cfg Config) (*Service, error) {
	for _, t := range Tiers {
		d := cfg.Defaults[t]
		if d == (Default{}) {
			continue
		}
		if !d.Kind.Valid() || d.Model == "" || d.APIKey == "" {
			return nil, fmt.Errorf("default AI for tier %q needs a valid provider, model and API key", t)
		}
		if d.Kind == OpenAICompatible || d.BaseURL != "" {
			if _, err := normalizeBaseURL(d.BaseURL); err != nil {
				return nil, fmt.Errorf("default AI for tier %q: base URL: %w", t, err)
			}
		}
	}
	connect := func(ctx context.Context, st Setting) (Provider, error) {
		return newProvider(ctx, st, cfg.AllowPrivateBaseURL)
	}
	return &Service{q: q, keys: keys, cfg: cfg, now: time.Now, connect: connect}, nil
}

func (s *Service) day() time.Time {
	n := s.now().UTC()
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

func (s *Service) limit(t Tier) int {
	if n, ok := s.cfg.DailyLimits[t]; ok {
		return n
	}
	return DefaultDailyLimits[t]
}

// resolve picks the user's own row, else the server default, else none.
func (s *Service) resolve(t Tier, row *sqlc.AiSetting, used int) Effective {
	switch d := s.cfg.Defaults[t]; {
	case row != nil:
		u := row.UpdatedAt
		return Effective{
			Tier: t, Source: SourceUser, Kind: Kind(row.Provider), Model: row.Model,
			BaseURL: row.BaseUrl.String, KeyHint: row.ApiKeyHint, UpdatedAt: &u, row: row,
		}
	case d != Default{}:
		return Effective{
			Tier: t, Source: SourceDefault, Kind: d.Kind, Model: d.Model, BaseURL: d.BaseURL,
			Quota: &Quota{Limit: s.limit(t), Used: used},
		}
	}
	return Effective{Tier: t, Source: SourceNone}
}

// Settings returns the effective setting of every tier, in Tiers order.
func (s *Service) Settings(ctx context.Context, userID uuid.UUID) ([]Effective, error) {
	rows, err := s.q.ListAISettings(ctx, userID)
	if err != nil {
		return nil, err
	}
	usage, err := s.q.ListAIUsageToday(ctx, sqlc.ListAIUsageTodayParams{UserID: userID, Day: s.day()})
	if err != nil {
		return nil, err
	}
	byTier := make(map[Tier]*sqlc.AiSetting, len(rows))
	for i := range rows {
		byTier[Tier(rows[i].Tier)] = &rows[i]
	}
	used := make(map[Tier]int, len(usage))
	for _, u := range usage {
		used[Tier(u.Tier)] = int(u.Requests)
	}
	out := make([]Effective, 0, len(Tiers))
	for _, t := range Tiers {
		out = append(out, s.resolve(t, byTier[t], used[t]))
	}
	return out, nil
}

func (s *Service) userRow(ctx context.Context, userID uuid.UUID, t Tier) (*sqlc.AiSetting, error) {
	row, err := s.q.GetAISetting(ctx, sqlc.GetAISettingParams{UserID: userID, Tier: string(t)})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func aad(userID uuid.UUID, t Tier) []byte { return []byte(userID.String() + "|" + string(t)) }

func textOrNull(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// Save stores the user's own provider for a tier. It never contacts the provider.
// Rule violations come back as *ValidationError.
func (s *Service) Save(ctx context.Context, userID uuid.UUID, t Tier, in SaveInput) (Effective, error) {
	row, err := s.userRow(ctx, userID, t)
	if err != nil {
		return Effective{}, err
	}
	var stored *storedKey
	if row != nil {
		stored = &storedKey{Kind: Kind(row.Provider), BaseURL: row.BaseUrl.String}
	}
	in, err = validateSave(in, stored)
	if err != nil {
		return Effective{}, err
	}
	baseURL := ""
	if in.BaseURL != nil {
		baseURL = *in.BaseURL
	}

	var saved sqlc.AiSetting
	if in.APIKey == nil {
		saved, err = s.q.UpdateAISettingModel(ctx, sqlc.UpdateAISettingModelParams{
			UserID: userID, Tier: string(t), Model: in.Model, BaseUrl: textOrNull(baseURL),
		})
	} else {
		var ct []byte
		var version int
		if ct, version, err = s.keys.Encrypt([]byte(*in.APIKey), aad(userID, t)); err != nil {
			return Effective{}, err
		}
		saved, err = s.q.UpsertAISetting(ctx, sqlc.UpsertAISettingParams{
			UserID: userID, Tier: string(t), Provider: string(in.Kind), Model: in.Model,
			BaseUrl: textOrNull(baseURL), ApiKeyCiphertext: ct, ApiKeyHint: keyHint(*in.APIKey),
			KeyVersion: int32(version),
		})
	}
	if err != nil {
		return Effective{}, err
	}
	return s.resolve(t, &saved, 0), nil
}

// Delete forgets the user's own setting. It is idempotent.
func (s *Service) Delete(ctx context.Context, userID uuid.UUID, t Tier) error {
	return s.q.DeleteAISetting(ctx, sqlc.DeleteAISettingParams{UserID: userID, Tier: string(t)})
}

// Complete runs a request through the tier's effective setting.
// Server-only requests can return ErrNotConfigured or ErrQuotaExceeded.
// Agent requests can return *ErrAwaitingAgent, and provider problems return *Failure.
func (s *Service) Complete(ctx context.Context, userID uuid.UUID, t Tier, req Request) (Response, error) {
	mode, err := s.generationMode(ctx, userID)
	if err != nil {
		return Response{}, err
	}
	if mode == "agent" {
		return s.completeWithAgent(ctx, userID, t, req)
	}
	row, err := s.userRow(ctx, userID, t)
	if err != nil {
		return Response{}, err
	}
	eff := s.resolve(t, row, 0)

	day := s.day()
	var setting Setting
	switch eff.Source {
	case SourceNone:
		if mode == "auto" {
			return s.completeWithAgent(ctx, userID, t, req)
		}
		return Response{}, ErrNotConfigured
	case SourceDefault:
		if !req.BatchContinuation {
			if err := s.reserve(ctx, userID, t, day); err != nil {
				if mode == "auto" && errors.Is(err, ErrQuotaExceeded) {
					return s.completeWithAgent(ctx, userID, t, req)
				}
				return Response{}, err
			}
		}
		d := s.cfg.Defaults[t]
		setting = Setting{Kind: d.Kind, Model: d.Model, BaseURL: d.BaseURL, APIKey: d.APIKey}
	case SourceUser:
		key, err := s.keys.Decrypt(row.ApiKeyCiphertext, aad(userID, t), int(row.KeyVersion))
		if err != nil {
			return Response{}, fmt.Errorf("decrypt stored key: %w", err)
		}
		if err := s.q.CountAIRequest(ctx, sqlc.CountAIRequestParams{UserID: userID, Day: day, Tier: string(t)}); err != nil {
			return Response{}, err
		}
		setting = Setting{Kind: eff.Kind, Model: eff.Model, BaseURL: eff.BaseURL, APIKey: string(key)}
	}

	prov, err := s.connect(ctx, setting)
	if err != nil {
		return Response{}, Classify(err)
	}
	req = s.withLearningContext(ctx, userID, req)
	resp, err := prov.Complete(ctx, req)
	if err != nil {
		return Response{}, Classify(err)
	}
	// Token accounting is best effort; the request itself already succeeded.
	_ = s.q.AddAITokens(ctx, sqlc.AddAITokensParams{
		UserID: userID, Day: day, Tier: string(t),
		TokensIn: int64(resp.InputTokens), TokensOut: int64(resp.OutputTokens),
	})
	return resp, nil
}

// reserve takes one request from the default key's daily quota, atomically.
func (s *Service) reserve(ctx context.Context, userID uuid.UUID, t Tier, day time.Time) error {
	limit := s.limit(t)
	if limit <= 0 {
		return ErrQuotaExceeded
	}
	_, err := s.q.ReserveAIRequest(ctx, sqlc.ReserveAIRequestParams{
		UserID: userID, Day: day, Tier: string(t), DailyLimit: int32(limit),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrQuotaExceeded
	}
	return err
}

// Preflight says whether a call on the tier could be made right now: ErrNotConfigured when
// nothing serves it, ErrQuotaExceeded when it is the server default and today's quota is used up.
// Agent-capable modes may enqueue work without a server tier. It reserves nothing.
func (s *Service) Preflight(ctx context.Context, userID uuid.UUID, t Tier) error {
	mode, err := s.generationMode(ctx, userID)
	if err != nil || mode != "server" {
		return err
	}
	row, err := s.userRow(ctx, userID, t)
	if err != nil {
		return err
	}
	used := 0
	if row == nil && s.cfg.Defaults[t] != (Default{}) {
		usage, err := s.q.ListAIUsageToday(ctx, sqlc.ListAIUsageTodayParams{UserID: userID, Day: s.day()})
		if err != nil {
			return err
		}
		for _, u := range usage {
			if Tier(u.Tier) == t {
				used = int(u.Requests)
			}
		}
	}
	switch eff := s.resolve(t, row, used); {
	case eff.Source == SourceNone:
		return ErrNotConfigured
	case eff.Source == SourceDefault && eff.Quota.Used >= eff.Quota.Limit:
		return ErrQuotaExceeded
	}
	return nil
}
