package plan

import (
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/notifications"
)

var (
	errManualFields   = &apiError{"invalid_step", "عنوان، خلاصه یا کارهای قدم معتبر نیست."}
	errManualAnchor   = &apiError{"invalid_position", "قدم مقصد برای جابه‌جایی معتبر نیست."}
	errManualNotReady = &apiError{"plan_not_ready", "برنامه‌ی پروژه هنوز آماده نیست."}
	errStepDone       = &apiError{"step_done", "قدم انجام‌شده را نمی‌توان تغییر داد یا حذف کرد."}
)

type manualEdit struct {
	stepID               uuid.UUID
	parentStepID         pgtype.UUID
	create, remove, move bool
	after                []uuid.UUID
	title, summary       *string
	tasks                []manualTask
	replaceTasks         bool
	parentRemovedTasks   []uuid.UUID
}

type manualTask struct {
	api.PlanChangeTask
	parentTaskID pgtype.UUID
}

func (s *Service) AddStep(ctx context.Context, userID, projectID uuid.UUID, in api.PlanStepCreate) (api.Plan, error) {
	edit := manualEdit{create: true, move: true, title: &in.Title, summary: in.Summary}
	if in.AfterStepId != nil {
		edit.after = []uuid.UUID{*in.AfterStepId}
	}
	if err := edit.setTasks(in.Tasks); err != nil {
		return api.Plan{}, err
	}
	return s.editStep(ctx, userID, projectID, edit)
}

func (s *Service) UpdateStep(ctx context.Context, userID, stepID uuid.UUID, in api.PlanStepUpdate, move bool) (api.Plan, error) {
	edit := manualEdit{stepID: stepID, title: in.Title, summary: in.Summary, move: move}
	if in.AfterStepId != nil {
		edit.after = []uuid.UUID{*in.AfterStepId}
		edit.move = true
	}
	if in.Tasks != nil {
		if err := edit.setTasks(*in.Tasks); err != nil {
			return api.Plan{}, err
		}
	}
	return s.editStep(ctx, userID, uuid.Nil, edit)
}

func (s *Service) DeleteStep(ctx context.Context, userID, stepID uuid.UUID) (api.Plan, error) {
	return s.editStep(ctx, userID, uuid.Nil, manualEdit{stepID: stepID, remove: true})
}

func (e *manualEdit) setTasks(in []api.PlanChangeTask) error {
	if len(in) < 1 || len(in) > 8 {
		return errManualFields
	}
	e.replaceTasks = true
	e.tasks = make([]manualTask, len(in))
	for i, task := range in {
		task.Title = strings.TrimSpace(task.Title)
		if !validManualText(task.Title, 200) || task.Title == "" || !task.Kind.Valid() || task.Minutes < 1 || task.Minutes > 90 {
			return errManualFields
		}
		task.Minutes = max(3, task.Minutes)
		e.tasks[i] = manualTask{PlanChangeTask: task}
	}
	return nil
}

func validManualText(text string, limit int) bool {
	return utf8.RuneCountInString(text) <= limit && !strings.ContainsRune(text, 0)
}

func (s *Service) editStep(ctx context.Context, userID, projectID uuid.UUID, edit manualEdit) (api.Plan, error) {
	if edit.title != nil {
		title := strings.TrimSpace(*edit.title)
		if title == "" || !validManualText(title, 200) {
			return api.Plan{}, errManualFields
		}
		edit.title = &title
	}
	if edit.summary != nil && !validManualText(*edit.summary, 600) {
		return api.Plan{}, errManualFields
	}
	var out api.Plan
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if !edit.create {
			id, err := q.GetStepProject(ctx, sqlc.GetStepProjectParams{UserID: userID, StepID: edit.stepID})
			if err != nil {
				return missing(err, errStep)
			}
			projectID = id
		}
		if _, err := q.LockProject(ctx, sqlc.LockProjectParams{ID: projectID, UserID: userID}); err != nil {
			if !edit.create {
				return missing(err, errStep)
			}
			return missing(err, errProject)
		}
		row, err := q.GetPlanByProject(ctx, sqlc.GetPlanByProjectParams{ProjectID: projectID, UserID: userID})
		if err != nil {
			if edit.create {
				return missing(err, errManualNotReady)
			}
			return missing(err, errStep)
		}
		if row.Status != "ready" {
			return errManualNotReady
		}
		steps, err := q.ListPlanSteps(ctx, sqlc.ListPlanStepsParams{UserID: userID, PlanIds: []uuid.UUID{row.ID}})
		if err != nil {
			return err
		}
		if !edit.create {
			idx := manualStepIndex(steps, edit)
			if idx < 0 {
				return errStep
			}
			if steps[idx].CompletedAt != nil {
				return errStepDone
			}
		}
		if len(edit.after) > 0 {
			anchor := edit.after[0]
			if anchor == edit.stepID || !slices.ContainsFunc(steps, func(step sqlc.PlanStep) bool { return step.ID == anchor }) {
				return errManualAnchor
			}
		}
		row, err = s.applyManualStep(ctx, tx, q, row, steps, edit)
		if err != nil {
			return err
		}
		if err := notifyPlanUpdated(ctx, tx, row.ID, userID); err != nil {
			return err
		}
		out, err = s.planView(ctx, q, row)
		return err
	})
	return out, err
}

func manualStepIndex(steps []sqlc.PlanStep, edit manualEdit) int {
	return slices.IndexFunc(steps, func(step sqlc.PlanStep) bool {
		if edit.parentStepID.Valid {
			return step.TeamStepID == edit.parentStepID
		}
		return step.ID == edit.stepID
	})
}

func (s *Service) applyManualStep(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, row sqlc.Plan, steps []sqlc.PlanStep, edit manualEdit) (sqlc.Plan, error) {
	pos := manualStepIndex(steps, edit)
	var stepID uuid.UUID
	if edit.create {
		summary := ""
		if edit.summary != nil {
			summary = *edit.summary
		}
		var phaseIndex pgtype.Int4
		var phaseTitle pgtype.Text
		if len(edit.after) > 0 {
			if idx := slices.IndexFunc(steps, func(s sqlc.PlanStep) bool { return s.ID == edit.after[0] }); idx >= 0 {
				phaseIndex, phaseTitle = steps[idx].PhaseIndex, steps[idx].PhaseTitle
			}
		}
		position := int32(len(steps) + 1)
		id, err := q.InsertPlanStep(ctx, sqlc.InsertPlanStepParams{
			PlanID: row.ID, UserID: row.UserID, Position: position, Title: *edit.title, Summary: summary,
			ConceptIds: []uuid.UUID{}, PhaseIndex: phaseIndex, PhaseTitle: phaseTitle,
		})
		if err != nil {
			return row, err
		}
		if edit.parentStepID.Valid {
			if err := q.SetManualStepLink(ctx, sqlc.SetManualStepLinkParams{ID: id, TeamStepID: edit.parentStepID}); err != nil {
				return row, err
			}
		}
		pos = len(steps)
		steps = append(steps, sqlc.PlanStep{ID: id, Position: position, TeamStepID: edit.parentStepID})
	} else if pos < 0 || steps[pos].CompletedAt != nil {
		// A copy may have completed or removed this step independently.
		return row, nil
	}
	stepID = steps[pos].ID

	if !edit.create && (edit.title != nil || edit.summary != nil) {
		update := sqlc.UpdateManualStepTextParams{ID: stepID}
		if edit.title != nil {
			update.Title = pgtype.Text{String: *edit.title, Valid: true}
		}
		if edit.summary != nil {
			update.Summary = pgtype.Text{String: *edit.summary, Valid: true}
		}
		if err := q.UpdateManualStepText(ctx, update); err != nil {
			return row, err
		}
	}

	if edit.move {
		step := steps[pos]
		steps = slices.Delete(steps, pos, pos+1)
		pos = manualInsertionPosition(steps, edit)
		steps = slices.Insert(steps, pos, step)
	}

	child := edit
	child.parentStepID = pgtype.UUID{Bytes: stepID, Valid: true}
	if edit.move && len(edit.after) > 0 {
		// Try the chosen anchor first, then earlier linked steps when a copy removed it.
		child.after = make([]uuid.UUID, 0, pos)
		for i := pos - 1; i >= 0; i-- {
			child.after = append(child.after, steps[i].ID)
		}
	}
	if edit.replaceTasks {
		var err error
		child.tasks, child.parentRemovedTasks, err = replaceManualTasks(ctx, q, row, stepID, edit)
		if err != nil {
			return row, err
		}
	}
	// Keep outgoing tasks and steps until copies have resolved their foreign keys.
	if err := s.propagateManualStep(ctx, tx, q, row.ID, child); err != nil {
		return row, err
	}
	if edit.replaceTasks && len(child.parentRemovedTasks) > 0 {
		if err := q.DeleteManualPlanTasks(ctx, child.parentRemovedTasks); err != nil {
			return row, err
		}
	}
	if edit.remove {
		if err := q.ArchiveManualStepFeedback(ctx, stepID); err != nil {
			return row, err
		}
		if err := q.DeleteManualStep(ctx, stepID); err != nil {
			return row, err
		}
		steps = slices.Delete(steps, pos, pos+1)
	}
	if edit.move || edit.remove {
		if err := renumberManualSteps(ctx, q, steps); err != nil {
			return row, err
		}
	}
	if err := jobs.PrefetchLessons(ctx, tx, q, s.jobs, sqlc.LockUpcomingLessonsParams{
		PlanID: row.ID, UserID: row.UserID,
	}); err != nil {
		return row, err
	}
	return q.TouchManualPlan(ctx, row.ID)
}

func (s *Service) propagateManualStep(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, sourcePlanID uuid.UUID, edit manualEdit) error {
	locked, err := q.LockManualPlanCopyProjects(ctx, sourcePlanID)
	if err != nil || len(locked) == 0 {
		return err
	}
	copies, err := q.ListManualPlanCopies(ctx, sqlc.ListManualPlanCopiesParams{
		SourcePlanID: sourcePlanID, LockedProjects: locked,
	})
	if err != nil {
		return err
	}
	for _, copy := range copies {
		steps, err := q.ListPlanSteps(ctx, sqlc.ListPlanStepsParams{UserID: copy.UserID, PlanIds: []uuid.UUID{copy.ID}})
		if err != nil {
			return err
		}
		if _, err := s.applyManualStep(ctx, tx, q, sqlc.Plan{ID: copy.ID, UserID: copy.UserID, ProjectID: copy.ProjectID}, steps, edit); err != nil {
			return err
		}
	}
	return nil
}

func manualInsertionPosition(steps []sqlc.PlanStep, edit manualEdit) int {
	for _, anchor := range edit.after {
		index := slices.IndexFunc(steps, func(step sqlc.PlanStep) bool {
			if edit.parentStepID.Valid {
				return step.TeamStepID.Valid && step.TeamStepID.Bytes == anchor
			}
			return step.ID == anchor
		})
		if index >= 0 {
			return index + 1
		}
	}
	first := slices.IndexFunc(steps, func(step sqlc.PlanStep) bool { return step.CompletedAt == nil })
	if first >= 0 {
		return first
	}
	return len(steps)
}

func renumberManualSteps(ctx context.Context, q *sqlc.Queries, steps []sqlc.PlanStep) error {
	args := sqlc.SetManualStepPositionsParams{}
	for i, step := range steps {
		if want := int32(i + 1); want != step.Position {
			args.Ids = append(args.Ids, step.ID)
			args.Positions = append(args.Positions, want)
		}
	}
	if len(args.Ids) == 0 {
		return nil
	}
	if err := q.StageManualStepPositions(ctx, args.Ids); err != nil {
		return err
	}
	return q.SetManualStepPositions(ctx, args)
}

func replaceManualTasks(ctx context.Context, q *sqlc.Queries, row sqlc.Plan, stepID uuid.UUID, edit manualEdit) ([]manualTask, []uuid.UUID, error) {
	old, err := q.ListManualStepTasks(ctx, stepID)
	if err != nil {
		return nil, nil, err
	}
	retained := sqlc.SetManualTaskPositionsParams{}
	var removed []uuid.UUID
	for _, task := range old {
		replace := !edit.parentStepID.Valid ||
			(task.TeamTaskID.Valid && slices.Contains(edit.parentRemovedTasks, uuid.UUID(task.TeamTaskID.Bytes)))
		if replace && task.DoneAt == nil {
			removed = append(removed, task.ID)
			continue
		}
		retained.Ids = append(retained.Ids, task.ID)
		retained.Positions = append(retained.Positions, int32(len(retained.Ids)))
	}
	if len(removed) > 0 {
		if err := q.StageManualTaskPositions(ctx, stepID); err != nil {
			return nil, nil, err
		}
		if len(retained.Ids) > 0 {
			if err := q.SetManualTaskPositions(ctx, retained); err != nil {
				return nil, nil, err
			}
		}
	}
	created := make([]manualTask, len(edit.tasks))
	for i, task := range edit.tasks {
		id, err := q.InsertManualPlanTask(ctx, sqlc.InsertManualPlanTaskParams{
			StepID: stepID, PlanID: row.ID, UserID: row.UserID, Position: int32(len(retained.Ids) + i + 1),
			Kind: string(task.Kind), Title: task.Title, Minutes: int32(task.Minutes), TeamTaskID: task.parentTaskID,
		})
		if err != nil {
			return nil, nil, err
		}
		created[i] = manualTask{PlanChangeTask: task.PlanChangeTask, parentTaskID: pgtype.UUID{Bytes: id, Valid: true}}
	}
	return created, removed, nil
}

// planUpdatedWindow merges a burst of edits into one unread notification per member.
const planUpdatedWindow = 10 * time.Minute

// notifyPlanUpdated tells the members whose copies follow this plan that the manager changed it.
// It runs once per edit (a batch of field changes), not per propagated field.
func notifyPlanUpdated(ctx context.Context, tx pgx.Tx, sourcePlanID, editorID uuid.UUID) error {
	rows, err := tx.Query(ctx, `SELECT c.user_id, c.project_id, p.title, u.name
		FROM team_projects tp
		JOIN team_project_copies c ON c.team_project_id = tp.id
		JOIN projects p ON p.id = tp.manager_project_id
		JOIN users u ON u.id = tp.manager_id
		WHERE tp.source_plan_id = $1 AND c.user_id <> $2
		ORDER BY c.user_id`, sourcePlanID, editorID)
	if err != nil {
		return err
	}
	type recipient struct {
		user, project uuid.UUID
		title, editor string
	}
	var recipients []recipient
	for rows.Next() {
		var r recipient
		if err := rows.Scan(&r.user, &r.project, &r.title, &r.editor); err != nil {
			rows.Close()
			return err
		}
		recipients = append(recipients, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, r := range recipients {
		if err := notifications.NotifyOnce(ctx, tx, planUpdatedWindow, r.user, api.NotificationKindPlanUpdated,
			"برنامه‌ی پروژه به‌روز شد", r.editor+" برنامه‌ی «"+r.title+"» را ویرایش کرد.",
			"/projects/"+r.project.String(), editorID); err != nil {
			return err
		}
	}
	return nil
}
