// Package starters serves the new-project page: AI ideas tailored to the learner (cached per day),
// trending projects of popular public groups, and a static fallback list.
package starters

import (
	"context"
	"encoding/json"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

const (
	dailyRefreshes = 5
	maxTrending    = 3
	// A queued or running job older than this is considered lost and may be replaced.
	pendingTTL = 30 * time.Minute
)

type Enqueuer interface {
	EnqueueStarters(context.Context, pgx.Tx, jobs.StartersArgs) error
}

type Preflighter interface {
	Preflight(context.Context, uuid.UUID, ai.Tier) error
}

type Service struct {
	pool *pgxpool.Pool
	jobs Enqueuer
	ai   Preflighter
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool, enqueuer Enqueuer, pre Preflighter) *Service {
	return &Service{pool: pool, jobs: enqueuer, ai: pre, now: time.Now}
}

type problem struct{ code, message string }

func (e *problem) Error() string { return e.message }

var errQuota = &problem{"quota_exceeded", "امروز بیش از ۵ بار ایده‌های جدید خواسته‌اید؛ فردا دوباره امتحان کنید."}

// localDay is the user's calendar day (Asia/Tehran) as a UTC-midnight date.
func localDay(now time.Time) time.Time {
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		loc = time.FixedZone("IRST", 3*3600+1800)
	}
	y, m, d := now.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Service) aiAvailable(ctx context.Context, userID uuid.UUID) (bool, error) {
	if s.ai == nil || s.jobs == nil {
		return false, nil
	}
	err := s.ai.Preflight(ctx, userID, ai.Weak)
	if errors.Is(err, ai.ErrNotConfigured) || errors.Is(err, ai.ErrQuotaExceeded) {
		return false, nil
	}
	return err == nil, err
}

type stored struct {
	itemsDay     *time.Time
	generatedAt  *time.Time
	items        []byte
	requestedAt  *time.Time
	refreshDay   *time.Time
	refreshCount int
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, refresh bool) (api.ProjectStarters, error) {
	available, err := s.aiAvailable(ctx, userID)
	if err != nil {
		return api.ProjectStarters{}, err
	}
	now := s.now()
	today := localDay(now)
	var out api.ProjectStarters
	var personal []api.ProjectStarter
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO project_starter_ideas (user_id) VALUES ($1) ON CONFLICT DO NOTHING`, userID); err != nil {
			return err
		}
		var row stored
		if err := tx.QueryRow(ctx, `SELECT items_day, generated_at, items, requested_at, refresh_day, refresh_count
			FROM project_starter_ideas WHERE user_id = $1 FOR UPDATE`, userID).
			Scan(&row.itemsDay, &row.generatedAt, &row.items, &row.requestedAt, &row.refreshDay, &row.refreshCount); err != nil {
			return err
		}
		used := 0
		if row.refreshDay != nil && row.refreshDay.Equal(today) {
			used = row.refreshCount
		}
		if refresh && used >= dailyRefreshes {
			return errQuota
		}
		pending := row.requestedAt != nil && now.Sub(*row.requestedAt) < pendingTTL
		cached := row.itemsDay != nil && row.itemsDay.Equal(today)

		refreshing := pending && available
		enqueue := available && !pending && (refresh || !cached)
		if enqueue {
			if err := s.jobs.EnqueueStarters(ctx, tx, jobs.StartersArgs{UserID: userID}); err != nil {
				return err
			}
			count := used
			if refresh {
				count++
			}
			if _, err := tx.Exec(ctx, `UPDATE project_starter_ideas SET requested_at = $2, refresh_day = $3, refresh_count = $4
				WHERE user_id = $1`, userID, now, today, count); err != nil {
				return err
			}
			used, refreshing = count, true
		}
		// Ideas of an earlier day stay visible only while newer ones are being written.
		if cached || refreshing {
			if err := json.Unmarshal(row.items, &personal); err != nil {
				personal = nil
			}
		}
		out.GeneratedAt = row.generatedAt
		out.Refreshing = &refreshing
		canRefresh := available && used < dailyRefreshes && !refreshing
		out.CanRefresh = &canRefresh
		return nil
	})
	if err != nil {
		return api.ProjectStarters{}, err
	}

	trending, err := s.trending(ctx, userID)
	if err != nil {
		return api.ProjectStarters{}, err
	}
	out.Items = make([]api.ProjectStarter, 0, len(personal)+len(trending)+len(defaultSeeds))
	for _, p := range personal {
		p.Source = api.ProjectStarterSourcePersonal
		out.Items = append(out.Items, p)
	}
	out.Items = append(out.Items, trending...)
	if len(personal) == 0 {
		out.Items = append(out.Items, defaultStarters()...)
	}
	return out, nil
}

// trending lists one project from each of the most popular public groups the user has not joined.
func (s *Service) trending(ctx context.Context, userID uuid.UUID) ([]api.ProjectStarter, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT team_id, id, title, goal, category, members FROM (
		    SELECT DISTINCT ON (t.id) t.id AS team_id, tp.id, p.title, p.goal, t.category, m.total::int AS members, tp.created_at
		    FROM teams t
		    JOIN team_projects tp ON tp.team_id = t.id
		    JOIN projects p ON p.id = tp.manager_project_id
		    CROSS JOIN LATERAL (SELECT count(*) AS total FROM team_members WHERE team_id = t.id) m
		    WHERE t.access = 'public'
		      AND NOT EXISTS (SELECT 1 FROM team_members me WHERE me.team_id = t.id AND me.user_id = $1)
		    ORDER BY t.id, tp.created_at, tp.id
		) best ORDER BY members DESC, created_at DESC, id LIMIT $2`, userID, maxTrending)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.ProjectStarter, error) {
		var teamID, projectID uuid.UUID
		var title, goal, category string
		var members int
		if err := row.Scan(&teamID, &projectID, &title, &goal, &category, &members); err != nil {
			return api.ProjectStarter{}, err
		}
		if goal == "" {
			goal = title
		}
		cat := api.GroupCategory(category)
		return api.ProjectStarter{Source: api.ProjectStarterSourceTrending, Label: clip(title, maxLabel), Emoji: "🔥",
			Goal: clip(goal, maxGoal), Category: &cat, TeamId: &teamID, TeamProjectId: &projectID, MemberCount: &members}, nil
	})
}

func clip(s string, limit int) string {
	if utf8.RuneCountInString(s) <= limit {
		return s
	}
	return string([]rune(s)[:limit])
}
