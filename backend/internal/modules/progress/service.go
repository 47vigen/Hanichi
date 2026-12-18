// Package progress records active study time and serves the learner's progress.
package progress

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/plan"
)

const defaultZone = "Asia/Tehran"

type Service struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, q: sqlc.New(pool), now: time.Now}
}

func timezone(tz *string) (*time.Location, error) {
	name := defaultZone
	if tz != nil {
		name = *tz
	}
	loc, err := time.LoadLocation(name)
	if err != nil || name == "" || name == "Local" || len(name) > 64 {
		return nil, errTimezone
	}
	return loc, nil
}

// civilDate represents a calendar date independently of the length of a local day.
func civilDate(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Service) Get(ctx context.Context, userID uuid.UUID, params api.GetProgressParams) (api.Progress, error) {
	loc, err := timezone(params.Tz)
	if err != nil {
		return api.Progress{}, err
	}
	today := civilDate(s.now().In(loc))
	from, to := today.AddDate(0, 0, -364), today
	if params.From != nil {
		from = civilDate(params.From.Time)
	}
	if params.To != nil {
		to = civilDate(params.To.Time)
	}
	if from.After(to) || to.After(from.AddDate(0, 0, 399)) {
		return api.Progress{}, errRange
	}

	out := api.Progress{From: openapi.Date{Time: from}, To: openapi.Date{Time: to}}
	projectID := nullableUUID(params.ProjectId)
	err = pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		projectRows, err := q.ListProgressProjects(ctx, sqlc.ListProgressProjectsParams{
			UserID: userID, ProjectID: projectID, FromDate: from, ToDate: to,
		})
		if err != nil {
			return err
		}
		if projectID.Valid && len(projectRows) == 0 {
			return errNotFound
		}
		if err := loadDays(ctx, q, &out, userID, projectID, loc, today, from, to); err != nil {
			return err
		}
		out.Projects = make([]api.ProjectProgress, 0, len(projectRows))
		for _, row := range projectRows {
			project := api.ProjectProgress{
				ProjectId: row.ProjectID, Title: row.Title, Status: api.ProjectStatus(row.Status),
				TotalSteps: int(row.TotalSteps), CompletedSteps: int(row.CompletedSteps),
				RemainingSteps: int(row.TotalSteps - row.CompletedSteps), ActiveSeconds: int(row.ActiveSeconds),
			}
			if row.Ready {
				minutes := int(row.RemainingMinutes)
				project.RemainingMinutes = &minutes
				projDaily, projDays, _, schedErr := plan.ProjectSchedule(ctx, q, userID, row.ProjectID)
				if schedErr != nil {
					return schedErr
				}
				project.EstimatedFinish = plan.EstimatedFinishWithSchedule(today, minutes, projDaily, projDays)
			}
			out.Projects = append(out.Projects, project)
		}
		return nil
	})
	if err != nil {
		return api.Progress{}, err
	}
	return out, nil
}

func loadDays(ctx context.Context, q *sqlc.Queries, out *api.Progress, userID uuid.UUID, projectID pgtype.UUID, loc *time.Location, today, from, to time.Time) error {
	var err error
	out.DailyGoalMinutes, err = plan.DailyMinutes(ctx, q, userID)
	if err != nil {
		return err
	}
	through := today
	if to.After(through) {
		through = to
	}
	// Pad the timestamp bounds so midnight clock changes cannot hide a local day's events.
	// The response uses the grouped local dates to decide which rows belong in each window.
	rows, err := q.ListProgressDays(ctx, sqlc.ListProgressDaysParams{
		UserID: userID, ProjectID: projectID, Zone: loc.String(), ThroughDate: through,
		HistoryEnd: through.AddDate(0, 0, 2), RangeStart: from.AddDate(0, 0, -1), RangeEnd: to.AddDate(0, 0, 2),
	})
	if err != nil {
		return err
	}
	fillDays(out, rows, today, from, to)
	return nil
}

func fillDays(out *api.Progress, rows []sqlc.ListProgressDaysRow, today, from, to time.Time) {
	weekStart, monthStart := today.AddDate(0, 0, -6), today.AddDate(0, 0, -29)
	yesterday := today.AddDate(0, 0, -1)
	var previous time.Time
	run := 0
	out.Days = make([]api.ProgressDay, 0, int(to.Sub(from)/(24*time.Hour))+1)
	next := from
	for _, row := range rows {
		date := row.Day
		seconds := int(row.ActiveSeconds)
		if !date.After(today) {
			if date.Equal(today) {
				out.Totals.TodaySeconds = seconds
			}
			if !date.Before(weekStart) {
				out.Totals.WeekSeconds += seconds
			}
			if !date.Before(monthStart) {
				out.Totals.MonthSeconds += seconds
			}
			if seconds >= 300 || row.TasksDone > 0 {
				if date.Equal(previous.AddDate(0, 0, 1)) {
					run++
				} else {
					run = 1
				}
				previous = date
				out.Streak.Longest = max(out.Streak.Longest, run)
				if date.Equal(today) {
					out.Streak.TodayCounts = true
				}
				if date.Equal(today) || date.Equal(yesterday) {
					out.Streak.Current = run
				}
			}
		}
		if date.Before(from) || date.After(to) {
			continue
		}
		for next.Before(date) {
			out.Days = append(out.Days, progressDay(next, sqlc.ListProgressDaysRow{}, out.DailyGoalMinutes))
			next = next.AddDate(0, 0, 1)
		}
		day := progressDay(date, row, out.DailyGoalMinutes)
		out.Days = append(out.Days, day)
		out.Totals.RangeSeconds += seconds
		if *day.Level > 0 {
			out.Totals.ActiveDays++
		}
		next = date.AddDate(0, 0, 1)
	}
	for !next.After(to) {
		out.Days = append(out.Days, progressDay(next, sqlc.ListProgressDaysRow{}, out.DailyGoalMinutes))
		next = next.AddDate(0, 0, 1)
	}
}

func progressDay(date time.Time, row sqlc.ListProgressDaysRow, goalMinutes int) api.ProgressDay {
	goal := int64(goalMinutes) * 60
	level := 0
	switch {
	case row.ActiveSeconds >= goal:
		level = 4
	case row.ActiveSeconds*2 >= goal:
		level = 3
	case row.ActiveSeconds*4 >= goal:
		level = 2
	case row.ActiveSeconds > 0 || row.TasksDone > 0 || row.Reviews > 0 || row.QuizItems > 0:
		level = 1
	}
	return api.ProgressDay{
		Date: openapi.Date{Time: date}, ActiveSeconds: int(row.ActiveSeconds), TasksDone: int(row.TasksDone),
		Reviews: int(row.Reviews), QuizItems: int(row.QuizItems), Level: &level,
	}
}

var (
	errHeartbeat       = errors.New("نوع یا مدت فعالیت معتبر نیست.")
	errTimezone        = errors.New("منطقهٔ زمانی معتبر نیست.")
	errRange           = errors.New("بازهٔ تاریخ باید بین ۱ تا ۴۰۰ روز باشد.")
	errNotFound        = errors.New("پروژه، سند یا کار پیدا نشد.")
	errProjectMismatch = errors.New("سند و کار باید متعلق به همان پروژه باشند.")
)
