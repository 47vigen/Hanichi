package plan

import (
	"context"
	"time"

	"github.com/google/uuid"
	openapi "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

func (s *Service) Today(ctx context.Context, userID uuid.UUID, zone string) (api.Today, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil || zone == "" || zone == "Local" {
		return api.Today{}, errTimezone
	}
	today := s.now().In(loc)

	var out api.Today
	err = s.readSnapshot(ctx, func(q *sqlc.Queries) error {
		minutes, err := dailyMinutes(ctx, q, userID)
		if err != nil {
			return err
		}
		projects, err := q.ListTodayProjects(ctx, userID)
		if err != nil {
			return err
		}
		ids := make([]uuid.UUID, 0, len(projects))
		for _, project := range projects {
			if project.PlanStatus == "ready" && project.PlanID.Valid {
				ids = append(ids, uuid.UUID(project.PlanID.Bytes))
			}
		}
		steps, err := loadSteps(ctx, q, userID, ids)
		if err != nil {
			return err
		}
		out = selectToday(today, minutes, projects, steps)
		return nil
	})
	return out, err
}

func selectToday(today time.Time, minutes int, projects []sqlc.ListTodayProjectsRow, plans map[uuid.UUID][]api.PlanStep) api.Today {
	out := api.Today{
		Date: openapi.Date{Time: today}, DailyMinutes: minutes,
		Items: []api.TodayItem{}, Attention: []api.TodayAttention{},
	}
	add := func(item api.TodayItem) {
		out.Items = append(out.Items, item)
		out.PlannedMinutes += item.Step.Minutes
	}

	var extra []api.TodayItem
	for _, project := range projects {
		if project.PlanStatus != "ready" {
			out.Attention = append(out.Attention, attention(project, attentionReason(project)))
			continue
		}

		steps := plans[uuid.UUID(project.PlanID.Bytes)]
		completedSteps := 0
		finishedToday := make(map[uuid.UUID]bool)
		for _, step := range steps {
			var latest *time.Time
			if step.Status == api.Done {
				completedSteps++
			}
			for _, task := range step.Tasks {
				if task.DoneAt == nil {
					continue
				}
				if latest == nil || task.DoneAt.After(*latest) {
					latest = task.DoneAt
				}
				if onDay(task.DoneAt, today) {
					out.DoneMinutes += task.Minutes
				}
			}
			if step.Status == api.Done && onDay(latest, today) {
				finishedToday[step.Id] = true
			}
		}
		if completedSteps == len(steps) {
			out.Attention = append(out.Attention, attention(project, api.Finished))
			continue
		}

		firstProject := extra == nil
		firstUnfinished := true
		if firstProject {
			extra = []api.TodayItem{}
		}
		for _, step := range steps {
			item := api.TodayItem{
				ProjectId: project.ProjectID, ProjectTitle: project.Title, Step: step,
				TotalSteps: len(steps), CompletedSteps: completedSteps,
			}
			if step.Status == api.Done {
				if finishedToday[step.Id] {
					add(item)
				}
				continue
			}
			if firstUnfinished {
				add(item)
				firstUnfinished = false
			} else if firstProject {
				extra = append(extra, item)
			}
		}
	}
	for _, item := range extra {
		if out.PlannedMinutes >= out.DailyMinutes {
			break
		}
		add(item)
	}
	return out
}

func onDay(when *time.Time, today time.Time) bool {
	if when == nil {
		return false
	}
	y, m, d := when.In(today.Location()).Date()
	year, month, day := today.Date()
	return y == year && m == month && d == day
}

func attention(project sqlc.ListTodayProjectsRow, reason api.AttentionReason) api.TodayAttention {
	return api.TodayAttention{ProjectId: project.ProjectID, ProjectTitle: project.Title, Reason: reason}
}

func attentionReason(project sqlc.ListTodayProjectsRow) api.AttentionReason {
	switch {
	case project.PlanStatus == "generating":
		return api.PlanGenerating
	case project.PlanStatus == "failed":
		return api.PlanFailed
	case project.AssessmentStatus == "completed":
		return api.NeedsPlan
	case project.AssessmentStatus != "":
		return api.AssessmentInProgress
	case project.SourcesPending:
		return api.SourcesProcessing
	default:
		return api.NeedsAssessment
	}
}
