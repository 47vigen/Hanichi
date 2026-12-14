package mcp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/plan"
)

var (
	errTokenInput = errors.New("نام و دسترسی‌های معتبر برای توکن انتخاب کنید.")
	errTokenLimit = errors.New("حداکثر ۱۰ توکن فعال می‌توانید داشته باشید.")
	errRateLimit  = errors.New("تعداد درخواست‌های این توکن بیش از حد مجاز است.")
	errTimeZone   = errors.New("منطقهٔ زمانی معتبر نیست.")
)

const defaultZone = "Asia/Tehran"

type Service struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
	ai   *ai.Service
	jobs *jobs.Inserter
	url  string
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool, model *ai.Service, inserter *jobs.Inserter, baseURL string) *Service {
	if baseURL == "" {
		baseURL = "http://localhost:8088"
	}
	return &Service{pool: pool, q: sqlc.New(pool), ai: model, jobs: inserter,
		url: strings.TrimRight(baseURL, "/") + "/mcp", now: time.Now}
}

func tokenInfo(row sqlc.ListMCPTokensRow) api.McpToken {
	scopes := make([]api.McpScope, 0, len(row.Scopes))
	for _, scope := range row.Scopes {
		scopes = append(scopes, api.McpScope(scope))
	}
	return api.McpToken{Id: row.ID, Name: row.Name, Prefix: row.Prefix, Scopes: scopes,
		CreatedAt: row.CreatedAt, LastUsedAt: row.LastUsedAt}
}

func (s *Service) CreateToken(ctx context.Context, userID uuid.UUID, in api.McpTokenCreate) (api.McpTokenCreated, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || strings.ContainsRune(name, 0) || utf8.RuneCountInString(name) > 60 || len(in.Scopes) == 0 || len(in.Scopes) > 3 {
		return api.McpTokenCreated{}, errTokenInput
	}
	scopes := make([]string, 0, len(in.Scopes))
	seen := make(map[api.McpScope]bool)
	for _, scope := range in.Scopes {
		if !scope.Valid() || seen[scope] {
			return api.McpTokenCreated{}, errTokenInput
		}
		seen[scope] = true
		scopes = append(scopes, string(scope))
	}
	var raw [32]byte
	_, _ = rand.Read(raw[:])
	secret := "hcp_" + base64.RawURLEncoding.EncodeToString(raw[:])
	hash := sha256.Sum256([]byte(secret))
	var token sqlc.InsertMCPTokenRow
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockMCPTokenOwner(ctx, userID); err != nil {
			return err
		}
		count, err := q.CountMCPTokens(ctx, userID)
		if err != nil {
			return err
		}
		if count >= 10 {
			return errTokenLimit
		}
		token, err = q.InsertMCPToken(ctx, sqlc.InsertMCPTokenParams{
			UserID: userID, Name: name, Prefix: secret[:8], SecretHash: hash[:], Scopes: scopes,
		})
		return err
	})
	if err != nil {
		return api.McpTokenCreated{}, err
	}
	return api.McpTokenCreated{Secret: secret, McpUrl: s.url, Token: tokenInfo(sqlc.ListMCPTokensRow(token))}, nil
}

func (s *Service) ListTokens(ctx context.Context, userID uuid.UUID) ([]api.McpToken, error) {
	rows, err := s.q.ListMCPTokens(ctx, userID)
	out := make([]api.McpToken, 0, len(rows))
	for _, row := range rows {
		out = append(out, tokenInfo(row))
	}
	return out, err
}

func (s *Service) RevokeToken(ctx context.Context, userID, tokenID uuid.UUID) (bool, error) {
	n, err := s.q.RevokeMCPToken(ctx, sqlc.RevokeMCPTokenParams{ID: tokenID, UserID: userID})
	return n != 0, err
}

func (s *Service) authenticate(ctx context.Context, secret string) (sqlc.FindMCPTokenRow, error) {
	if !strings.HasPrefix(secret, "hcp_") || len(secret) > 128 {
		return sqlc.FindMCPTokenRow{}, pgx.ErrNoRows
	}
	hash := sha256.Sum256([]byte(secret))
	token, err := s.q.FindMCPToken(ctx, hash[:])
	if err != nil {
		return token, err
	}
	updated, err := s.q.TouchMCPToken(ctx, token.ID)
	if err == nil && updated == 0 {
		_, err = s.q.FindMCPToken(ctx, hash[:])
		if err == nil {
			err = errRateLimit
		}
	}
	return token, err
}

func (s *Service) Status(ctx context.Context, userID uuid.UUID, zone string) (api.McpStatus, error) {
	if zone == "" {
		zone = defaultZone
	}
	loc, err := time.LoadLocation(zone)
	if err != nil || zone == "Local" {
		return api.McpStatus{}, errTimeZone
	}
	now := s.now().In(loc)
	mode, err := s.q.GetMCPMode(ctx, userID)
	if err != nil {
		return api.McpStatus{}, err
	}
	out := api.McpStatus{Mode: api.GenerationMode(mode), McpUrl: s.url, Projects: []api.ProjectRunway{}}
	out.LastSeenAt, err = s.q.LastMCPSeen(ctx, userID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return out, err
	}
	out.Connected = out.LastSeenAt != nil && out.LastSeenAt.After(now.Add(-7*24*time.Hour))
	settings, err := s.ai.Settings(ctx, userID)
	if err != nil {
		return out, err
	}
	for _, tier := range settings {
		if tier.Source == ai.SourceUser || (tier.Quota != nil && tier.Quota.Used < tier.Quota.Limit) {
			out.ServerModel = true
			break
		}
	}
	if err := s.q.ExpireInactiveAgentJobs(ctx, userID); err != nil {
		return out, err
	}
	count, err := s.q.CountOpenAgentJobs(ctx, userID)
	if err != nil {
		return out, err
	}
	out.AwaitingAgentJobs = int(count)
	dailyMinutes, err := plan.DailyMinutes(ctx, s.q, userID)
	if err != nil {
		return out, err
	}
	rows, err := s.q.ListMCPRunway(ctx, userID)
	if err != nil {
		return out, err
	}
	for _, row := range rows {
		days := int(row.ReadyMinutes) / dailyMinutes
		if len(out.Projects) == 0 || days < out.ReadyDays {
			out.ReadyDays = days
		}
		out.Projects = append(out.Projects, api.ProjectRunway{
			ProjectId: row.ProjectID, Title: row.Title, ReadyDays: days, ReadyUntil: dateAfter(now, days),
		})
	}
	out.ReadyUntil = dateAfter(now, out.ReadyDays)
	switch {
	case !out.ServerModel && !out.Connected:
		out.State = api.RunwayStateSetupNeeded
	case (out.Mode == api.Agent || (out.Mode == api.Auto && !out.ServerModel)) && (out.ReadyDays < 3 || count > 0):
		out.State = api.RunwayStateRefreshNeeded
	default:
		out.State = api.RunwayStateOk
	}
	return out, nil
}

func dateAfter(now time.Time, days int) *openapi.Date {
	return &openapi.Date{Time: now.AddDate(0, 0, days)}
}
