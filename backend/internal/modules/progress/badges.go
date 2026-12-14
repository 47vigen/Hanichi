package progress

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

var errBadgeNotFound = errors.New("نشان پیدا نشد.")

type badgeDefinition struct {
	key, title, description string
	category                api.BadgeCategory
	current, target         int64
}

func badgeDefinitions(m sqlc.GetBadgeMetricsRow) []badgeDefinition {
	return []badgeDefinition{
		{"first_step", "قدم اول", "اولین قدم یادگیری را کامل کردی.", api.BadgeCategoryMilestone, m.CompletedSteps, 1},
		{"first_project", "پایان اولین مسیر", "اولین پروژه‌ی یادگیری‌ات را تا آخر بردی.", api.BadgeCategoryMilestone, m.FinishedProjects, 1},
		{"ahead_of_schedule", "جلوتر از برنامه", "یک پروژه را زودتر از تخمین اولیه تمام کردی.", api.BadgeCategorySpeed, badgeCondition(m.AheadOfSchedule), 1},
		{"speed_runner", "خیلی زودتر از انتظار", "یک پروژه را با دست‌کم ۳۰٪ زمان کمتر از تخمین تمام کردی.", api.BadgeCategorySpeed, badgeCondition(m.SpeedRunner), 1},
		{"right_on_time", "دقیق و به‌موقع", "یک پروژه را دقیقاً سر موعد تخمینی تمام کردی.", api.BadgeCategorySpeed, badgeCondition(m.RightOnTime), 1},
		{"streak_3", "شروع پیوسته", "۳ روز پشت سر هم مطالعه کردی.", api.BadgeCategoryStreak, m.LongestStreak, 3},
		{"streak_7", "هفته‌ی طلایی", "۷ روز پیاپی مطالعه کردی.", api.BadgeCategoryStreak, m.LongestStreak, 7},
		{"streak_30", "عادت ماندگار", "۳۰ روز پیاپی مطالعه کردی.", api.BadgeCategoryStreak, m.LongestStreak, 30},
		{"deep_focus_hour", "یک ساعت غرق در یادگیری", "در یک روز ۶۰ دقیقه مطالعه‌ی فعال داشتی.", api.BadgeCategoryMastery, m.MaxDayMinutes, 60},
		{"flashcard_50", "حافظه‌ی تیز", "۵۰ مرور فلش‌کارت انجام دادی.", api.BadgeCategoryPractice, m.TotalReviews, 50},
		{"quiz_ace", "نمره‌ی کامل", "در یک آزمون روزانه نمره‌ی ۱۰۰٪ گرفتی.", api.BadgeCategoryPractice, m.PerfectQuizzes, 1},
		{"code_craftsman", "دست‌به‌کد", "۵ تمرین کد را با نمره‌ی خوب قبول شدی.", api.BadgeCategoryPractice, m.PassedExercises, 5},
		{"thoughtful_reader", "خواننده‌ی دقیق", "۱۰ هایلایت یا یادداشت ثبت کردی.", api.BadgeCategoryMastery, m.TotalAnnotations, 10},
		{"feedback_giver", "همراه سازنده", "برای ۵ قدم بازخورد ثبت کردی.", api.BadgeCategoryMilestone, m.TotalFeedback, 5},
		{"night_owl", "جغد شب", "بین ۱۲ شب تا ۴ صبح (به وقت محلی) مطالعه کردی.", api.BadgeCategorySurprise, badgeCondition(m.NightOwl), 1},
		{"early_bird", "سحرخیز", "بین ۵ تا ۷ صبح (به وقت محلی) مطالعه کردی.", api.BadgeCategorySurprise, badgeCondition(m.EarlyBird), 1},
		{"weekend_warrior", "پنجشنبه و جمعه‌ی پربار", "هر دو روز پنجشنبه و جمعه‌ی یک هفته را مطالعه کردی.", api.BadgeCategorySurprise, badgeCondition(m.WeekendWarrior), 1},
		{"comeback_kid", "بازگشت قدرتمند", "بعد از حداقل ۵ روز وقفه دوباره برگشتی و مطالعه کردی.", api.BadgeCategorySurprise, badgeCondition(m.ComebackKid), 1},
		{"multi_learner", "چندبُعدی", "در یک روز روی ۳ پروژه‌ی مختلف کار کردی.", api.BadgeCategorySurprise, m.MaxProjectsInOneDay, 3},
		{"ten_hours_club", "باشگاه ۱۰ ساعت", "مجموعاً ۱۰ ساعت مطالعه‌ی فعال ثبت کردی.", api.BadgeCategorySurprise, m.TotalActiveSeconds, 36000},
	}
}

func badgeCondition(earned bool) int64 {
	if earned {
		return 1
	}
	return 0
}

func (s *Service) ListBadges(ctx context.Context, userID uuid.UUID, tz *string) (api.BadgesResponse, error) {
	loc, err := timezone(tz)
	if err != nil {
		return api.BadgesResponse{}, err
	}

	var defs []badgeDefinition
	var unlocked []sqlc.ListUnlockedBadgesRow
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		metrics, err := q.GetBadgeMetrics(ctx, sqlc.GetBadgeMetricsParams{UserID: userID, Zone: loc.String()})
		if err != nil {
			return err
		}
		defs = badgeDefinitions(metrics)
		var earned []string
		for _, def := range defs {
			if def.current >= def.target {
				earned = append(earned, def.key)
			}
		}
		if len(earned) > 0 {
			if err := q.UnlockBadges(ctx, sqlc.UnlockBadgesParams{UserID: userID, BadgeKeys: earned}); err != nil {
				return err
			}
		}
		unlocked, err = q.ListUnlockedBadges(ctx, userID)
		return err
	})
	if err != nil {
		return api.BadgesResponse{}, err
	}

	unlockedByKey := make(map[string]sqlc.ListUnlockedBadgesRow, len(unlocked))
	for _, row := range unlocked {
		unlockedByKey[row.BadgeKey] = row
	}
	unseen := make(map[string]api.Badge, len(unlocked))
	out := api.BadgesResponse{
		Badges: make([]api.Badge, 0, len(defs)), NewlyUnlocked: make([]api.Badge, 0, len(unlocked)), TotalCount: len(defs),
	}
	for _, def := range defs {
		row, earned := unlockedByKey[def.key]
		badge := def.render(row, earned)
		out.Badges = append(out.Badges, badge)
		if earned {
			out.UnlockedCount++
			if !badge.Seen {
				unseen[def.key] = badge
			}
		}
	}
	for _, row := range unlocked {
		if badge, ok := unseen[row.BadgeKey]; ok {
			out.NewlyUnlocked = append(out.NewlyUnlocked, badge)
		}
	}
	return out, nil
}

func (d badgeDefinition) render(row sqlc.ListUnlockedBadgesRow, earned bool) api.Badge {
	badge := api.Badge{
		Key: d.key, Title: d.title, Description: d.description, Category: d.category,
		Secret: d.category == api.BadgeCategorySurprise, Unlocked: earned,
	}
	if badge.Secret && !earned {
		badge.Title = "نشان رازآلود"
		badge.Description = "با ادامه‌ی مسیر یادگیری این نشان غافلگیرکننده را کشف می‌کنی."
		badge.ImageUrl = "/badges/mystery_locked.svg"
		return badge
	}

	badge.ImageUrl = "/badges/" + d.key + ".svg"
	current, target := int(min(d.current, d.target)), int(d.target)
	if earned {
		badge.UnlockedAt = &row.UnlockedAt
		badge.Seen = row.SeenAt != nil
		current = target
	}
	badge.ProgressCurrent, badge.ProgressTarget = &current, &target
	return badge
}

func (s *Service) MarkBadgeSeen(ctx context.Context, userID uuid.UUID, badgeKey string) error {
	n, err := s.q.MarkBadgeSeen(ctx, sqlc.MarkBadgeSeenParams{UserID: userID, BadgeKey: badgeKey})
	if err == nil && n == 0 {
		return errBadgeNotFound
	}
	return err
}
