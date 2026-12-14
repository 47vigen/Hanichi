package learner

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

type reviewStep struct {
	sqlc.PlanStep
	Tasks   []sqlc.ListPlanTasksRow
	Minutes int
}

func loadReviewPlan(ctx context.Context, q *sqlc.Queries, userID, planID uuid.UUID) ([]reviewStep, error) {
	steps, err := q.ListPlanSteps(ctx, sqlc.ListPlanStepsParams{UserID: userID, PlanIds: []uuid.UUID{planID}})
	if err != nil {
		return nil, err
	}
	tasks, err := q.ListPlanTasks(ctx, sqlc.ListPlanTasksParams{UserID: userID, PlanIds: []uuid.UUID{planID}})
	if err != nil {
		return nil, err
	}
	byStep := make(map[uuid.UUID][]sqlc.ListPlanTasksRow)
	for _, task := range tasks {
		byStep[task.StepID] = append(byStep[task.StepID], task)
	}
	out := make([]reviewStep, 0, len(steps))
	for _, step := range steps {
		s := reviewStep{PlanStep: step, Tasks: byStep[step.ID]}
		for _, t := range s.Tasks {
			s.Minutes += int(t.Minutes)
		}
		out = append(out, s)
	}
	return out, nil
}

func changeStepIndex(plan []reviewStep, id *uuid.UUID) int {
	if id == nil {
		return -1
	}
	return slices.IndexFunc(plan, func(s reviewStep) bool { return s.ID == *id })
}

func usableText(s *string, limit int) bool {
	return s != nil && bounded(strings.TrimSpace(*s), limit)
}

func completedStep(s reviewStep) bool            { return s.CompletedAt != nil }
func completedTask(t sqlc.ListPlanTasksRow) bool { return t.DoneAt != nil }

func validReviewChange(c api.PlanChange, plan []reviewStep) bool {
	if !c.Kind.Valid() || !bounded(strings.TrimSpace(c.Title), 300) || !bounded(strings.TrimSpace(c.Reason), 700) {
		return false
	}
	if (c.Kind == "add_step" && c.StepId != nil) || (c.Kind != "remove_task" && c.TaskId != nil) ||
		(c.Kind != "add_step" && c.Kind != "move_step" && c.AfterStepId != nil) {
		return false
	}
	stepIndex := changeStepIndex(plan, c.StepId)
	if c.Kind != "add_step" && (stepIndex < 0 || plan[stepIndex].CompletedAt != nil) {
		return false
	}
	if c.AfterStepId != nil && (c.Kind == "add_step" || c.Kind == "move_step") {
		anchor := changeStepIndex(plan, c.AfterStepId)
		if anchor < 0 || anchor == stepIndex || plan[anchor].CompletedAt != nil {
			return false
		}
	}
	if c.Tasks != nil {
		for _, task := range *c.Tasks {
			if !task.Kind.Valid() || !bounded(strings.TrimSpace(task.Title), 250) || task.Minutes < 1 || task.Minutes > 90 {
				return false
			}
		}
	}
	switch c.Kind {
	case "add_step":
		return usableText(c.NewTitle, 250) && usableText(c.NewSummary, 1500) && c.Tasks != nil &&
			len(*c.Tasks) >= 1 && len(*c.Tasks) <= 8 && !slices.ContainsFunc(plan[insertionIndex(plan, c.AfterStepId):], completedStep)
	case "remove_step":
		return len(plan) > 1 && !slices.ContainsFunc(plan[stepIndex].Tasks, completedTask) &&
			!slices.ContainsFunc(plan[stepIndex+1:], completedStep)
	case "move_step":
		to := insertionIndex(plan, c.AfterStepId)
		if to > stepIndex {
			to--
		}
		return !slices.ContainsFunc(plan[min(stepIndex, to):max(stepIndex, to)+1], completedStep)
	case "edit_step":
		return (c.NewTitle == nil || usableText(c.NewTitle, 250)) && (c.NewSummary == nil || usableText(c.NewSummary, 1500)) &&
			(c.NewTitle != nil || c.NewSummary != nil)
	case "add_task":
		return c.Tasks != nil && len(*c.Tasks) == 1
	case "remove_task":
		tasks := plan[stepIndex].Tasks
		if c.TaskId == nil || len(tasks) <= 1 {
			return false
		}
		index := slices.IndexFunc(tasks, func(t sqlc.ListPlanTasksRow) bool { return t.ID == *c.TaskId })
		return index >= 0 && !slices.ContainsFunc(tasks[index:], completedTask)
	default:
		return false
	}
}

func applyChange(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, plan sqlc.Plan, steps []reviewStep, c api.PlanChange) (bool, error) {
	if !validReviewChange(c, steps) {
		return false, nil
	}
	uid := plan.UserID
	idx := changeStepIndex(steps, c.StepId)
	var err error
	switch c.Kind {
	case "add_step":
		id, err := q.InsertPlanStep(ctx, sqlc.InsertPlanStepParams{
			PlanID: plan.ID, UserID: uid, Position: int32(len(steps) + 1),
			Title: strings.TrimSpace(*c.NewTitle), Summary: strings.TrimSpace(*c.NewSummary), ConceptIds: []uuid.UUID{},
		})
		if err != nil {
			return false, err
		}
		for i, task := range *c.Tasks {
			if err := insertReviewTask(ctx, q, plan, id, int32(i+1), task); err != nil {
				return false, err
			}
		}
		added := reviewStep{PlanStep: sqlc.PlanStep{ID: id, Position: int32(len(steps) + 1)}}
		steps = slices.Insert(steps, insertionIndex(steps, c.AfterStepId), added)
		err = reorderSteps(ctx, tx, plan, steps)
	case "move_step":
		moved := steps[idx]
		steps = slices.Delete(steps, idx, idx+1)
		steps = slices.Insert(steps, insertionIndex(steps, c.AfterStepId), moved)
		err = reorderSteps(ctx, tx, plan, steps)
	case "remove_step":
		_, err = tx.Exec(ctx, `INSERT INTO step_feedback_history (id, user_id, project_id, step_title, rating, comment, updated_at)
			SELECT f.id, f.user_id, f.project_id, s.title, f.rating, f.comment, f.updated_at
			FROM step_feedback f JOIN plan_steps s ON s.id = f.step_id AND s.user_id = f.user_id
			WHERE f.step_id = $1 AND f.user_id = $2`, *c.StepId, uid)
		if err != nil {
			return false, err
		}
		_, err = tx.Exec(ctx, `DELETE FROM plan_steps WHERE id = $1 AND user_id = $2`, *c.StepId, uid)
		if err == nil {
			err = reorderSteps(ctx, tx, plan, slices.Delete(steps, idx, idx+1))
		}
	case "edit_step":
		_, err = tx.Exec(ctx, `UPDATE plan_steps SET title = COALESCE(btrim($3), title), summary = COALESCE(btrim($4), summary)
			WHERE id = $1 AND user_id = $2`, *c.StepId, uid, c.NewTitle, c.NewSummary)
	case "add_task":
		tasks := steps[idx].Tasks
		position := int32(1)
		if len(tasks) > 0 {
			position = tasks[len(tasks)-1].Position + 1
		}
		err = insertReviewTask(ctx, q, plan, *c.StepId, position, (*c.Tasks)[0])
	case "remove_task":
		_, err = tx.Exec(ctx, `DELETE FROM plan_tasks WHERE id = $1 AND user_id = $2 AND step_id = $3`, *c.TaskId, uid, *c.StepId)
		if err != nil {
			return false, err
		}
		tasks := slices.DeleteFunc(steps[idx].Tasks, func(t sqlc.ListPlanTasksRow) bool { return t.ID == *c.TaskId })
		err = reorderTasks(ctx, tx, uid, *c.StepId, tasks)
		if err == nil {
			err = q.RefreshStepCompletion(ctx, sqlc.RefreshStepCompletionParams{ID: *c.StepId, UserID: uid})
		}
	}
	return err == nil, err
}

func insertionIndex(steps []reviewStep, after *uuid.UUID) int {
	if after != nil {
		return changeStepIndex(steps, after) + 1
	}
	first := slices.IndexFunc(steps, func(s reviewStep) bool { return s.CompletedAt == nil })
	if first < 0 {
		return len(steps)
	}
	return first
}

func insertReviewTask(ctx context.Context, q *sqlc.Queries, plan sqlc.Plan, stepID uuid.UUID, position int32, task api.PlanChangeTask) error {
	return q.InsertPlanTask(ctx, sqlc.InsertPlanTaskParams{
		UserID: plan.UserID, ProjectID: plan.ProjectID, PlanID: plan.ID, StepID: stepID, Position: position,
		Title: strings.TrimSpace(task.Title), Kind: string(task.Kind), Minutes: int32(max(3, task.Minutes)),
	})
}

// Renumber through temporary negative positions to satisfy immediate uniqueness constraints.
func reorderSteps(ctx context.Context, tx pgx.Tx, plan sqlc.Plan, steps []reviewStep) error {
	ids, positions := []uuid.UUID{}, []int32{}
	for i, step := range steps {
		if position := int32(i + 1); step.Position != position {
			ids = append(ids, step.ID)
			positions = append(positions, position)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE plan_steps SET position = -position
		WHERE user_id = $1 AND plan_id = $2 AND id = ANY($3::uuid[])`, plan.UserID, plan.ID, ids); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE plan_steps s SET position = p.position
		FROM unnest($3::uuid[], $4::int[]) p(id, position) WHERE s.user_id = $1 AND s.plan_id = $2 AND s.id = p.id`,
		plan.UserID, plan.ID, ids, positions)
	return err
}

func reorderTasks(ctx context.Context, tx pgx.Tx, userID, stepID uuid.UUID, tasks []sqlc.ListPlanTasksRow) error {
	ids, positions := []uuid.UUID{}, []int32{}
	for i, task := range tasks {
		if position := int32(i + 1); task.Position != position {
			ids = append(ids, task.ID)
			positions = append(positions, position)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE plan_tasks SET position = -position
		WHERE user_id = $1 AND step_id = $2 AND id = ANY($3::uuid[])`, userID, stepID, ids); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `UPDATE plan_tasks t SET position = p.position
		FROM unnest($3::uuid[], $4::int[]) p(id, position) WHERE t.user_id = $1 AND t.step_id = $2 AND t.id = p.id`,
		userID, stepID, ids, positions)
	return err
}
