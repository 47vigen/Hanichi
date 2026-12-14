package mcp

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/plan"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/practice"
)

var errPrepareDays = errors.New("تعداد روزها باید بین ۱ و ۱۴ باشد.")

type prepareResult struct {
	Days             int `json:"days"`
	Projects         int `json:"projects"`
	SelectedLessons  int `json:"selectedLessons"`
	SelectedPractice int `json:"selectedPractice"`
}

func (s *Service) prepareAhead(ctx context.Context, practiceSvc *practice.Service, userID uuid.UUID, days int, projectID *uuid.UUID) (prepareResult, error) {
	out := prepareResult{Days: days}
	if days < 1 || days > 14 {
		return out, errPrepareDays
	}
	dailyMinutes, err := plan.DailyMinutes(ctx, s.q, userID)
	if err != nil {
		return out, err
	}
	projects, err := s.q.ListMCPRunway(ctx, userID)
	if err != nil {
		return out, err
	}
	for _, project := range projects {
		if projectID != nil && project.ProjectID != *projectID {
			continue
		}
		lessons, exercises, err := s.prepareProject(ctx, userID, project.ProjectID, int64(days*dailyMinutes))
		if err != nil {
			return out, err
		}
		out.Projects++
		out.SelectedLessons += lessons
		for _, taskID := range exercises {
			if _, err := practiceSvc.GenerateTaskExercise(ctx, userID, taskID); err != nil {
				return out, fmt.Errorf("prepare practice: %w", err)
			}
			out.SelectedPractice++
		}
	}
	if projectID != nil && out.Projects == 0 {
		return out, pgx.ErrNoRows
	}
	return out, nil
}

func (s *Service) prepareProject(ctx context.Context, userID, projectID uuid.UUID, budget int64) (int, []uuid.UUID, error) {
	var lessons, exercises []uuid.UUID
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: projectID, UserID: userID}); err != nil {
			return err
		}
		current, err := q.GetPlanByProject(ctx, sqlc.GetPlanByProjectParams{ProjectID: projectID, UserID: userID})
		if err != nil {
			return err
		}
		if current.Status != "ready" {
			return pgx.ErrNoRows
		}
		tasks, err := q.ListMCPUpcomingTasks(ctx, sqlc.ListMCPUpcomingTasksParams{Budget: budget, UserID: userID, PlanID: current.ID})
		if err != nil {
			return err
		}
		for _, task := range tasks {
			switch task.Kind {
			case "lesson":
				lessons = append(lessons, task.ID)
			case "exercise":
				exercises = append(exercises, task.ID)
			}
		}
		if len(lessons) == 0 {
			return nil
		}
		return jobs.PrefetchLessons(ctx, tx, q, s.jobs, sqlc.LockUpcomingLessonsParams{UserID: userID, PlanID: current.ID}, lessons...)
	})
	return len(lessons), exercises, err
}
