package progress

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

// PublicActivity uses the caller's transaction so the results match its sharing settings.
func (s *Service) PublicActivity(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, showHeatmap bool) (api.Streak, []api.PublicHeatDay, error) {
	loc, err := timezone(nil)
	if err != nil {
		return api.Streak{}, nil, err
	}
	today := civilDate(s.now().In(loc))
	from := today
	if showHeatmap {
		from = today.AddDate(0, 0, -364)
	}
	var stats api.Progress
	if err := loadDays(ctx, q, &stats, userID, pgtype.UUID{}, loc, today, from, today); err != nil {
		return api.Streak{}, nil, err
	}
	if !showHeatmap {
		return stats.Streak, nil, nil
	}
	days := make([]api.PublicHeatDay, 0, len(stats.Days))
	for _, day := range stats.Days {
		days = append(days, api.PublicHeatDay{Date: day.Date, Level: *day.Level})
	}
	return stats.Streak, days, nil
}

// ListPublicBadges returns known, previously unlocked badges without evaluating private activity.
func ListPublicBadges(ctx context.Context, q *sqlc.Queries, userID uuid.UUID) ([]api.PublicBadge, error) {
	rows, err := q.ListUnlockedBadges(ctx, userID)
	if err != nil {
		return nil, err
	}
	byKey := make(map[string]sqlc.ListUnlockedBadgesRow, len(rows))
	for _, row := range rows {
		byKey[row.BadgeKey] = row
	}
	badges := make([]api.PublicBadge, 0, len(rows))
	for _, def := range badgeDefinitions(sqlc.GetBadgeMetricsRow{}) {
		row, earned := byKey[def.key]
		if !earned {
			continue
		}
		badge := def.render(row, true)
		badges = append(badges, api.PublicBadge{
			Key: badge.Key, Title: badge.Title, ImageUrl: badge.ImageUrl,
			Description: &badge.Description, UnlockedAt: row.UnlockedAt,
		})
	}
	return badges, nil
}
