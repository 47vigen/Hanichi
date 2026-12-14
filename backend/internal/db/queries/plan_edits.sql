-- name: LockManualPlanCopyProjects :many
SELECT p.id
FROM team_projects tp
JOIN team_project_copies c ON c.team_project_id = tp.id
JOIN projects p ON p.id = c.project_id
WHERE tp.source_plan_id = $1
ORDER BY p.id FOR NO KEY UPDATE OF p;

-- name: ListManualPlanCopies :many
SELECT p.user_id, p.id, p.project_id
FROM team_projects tp
JOIN team_project_copies c ON c.team_project_id = tp.id
JOIN plans p ON p.project_id = c.project_id
WHERE tp.source_plan_id = sqlc.arg(source_plan_id) AND c.project_id = ANY(sqlc.arg(locked_projects)::uuid[])
  AND p.status = 'ready'
ORDER BY c.project_id;

-- name: SetManualStepLink :exec
UPDATE plan_steps SET team_step_id = sqlc.narg(team_step_id) WHERE id = sqlc.arg(id);

-- name: UpdateManualStepText :exec
UPDATE plan_steps
SET title = COALESCE(sqlc.narg(title), title), summary = COALESCE(sqlc.narg(summary), summary)
WHERE id = sqlc.arg(id);

-- name: ArchiveManualStepFeedback :exec
INSERT INTO step_feedback_history (id, user_id, project_id, step_title, rating, comment, updated_at)
SELECT f.id, f.user_id, f.project_id, s.title, f.rating, f.comment, f.updated_at
FROM step_feedback f JOIN plan_steps s ON s.id = f.step_id
WHERE s.id = $1;

-- name: DeleteManualStep :exec
DELETE FROM plan_steps WHERE id = $1;

-- name: StageManualStepPositions :exec
UPDATE plan_steps SET position = -position WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: SetManualStepPositions :exec
UPDATE plan_steps s SET position = (sqlc.arg(positions)::int[])[x.ord]
FROM unnest(sqlc.arg(ids)::uuid[]) WITH ORDINALITY AS x(id, ord)
WHERE s.id = x.id;

-- name: ListManualStepTasks :many
SELECT id, position, done_at, team_task_id FROM plan_tasks WHERE step_id = $1 ORDER BY position;

-- name: StageManualTaskPositions :exec
UPDATE plan_tasks SET position = -position WHERE step_id = $1;

-- name: SetManualTaskPositions :exec
UPDATE plan_tasks t SET position = (sqlc.arg(positions)::int[])[x.ord]
FROM unnest(sqlc.arg(ids)::uuid[]) WITH ORDINALITY AS x(id, ord)
WHERE t.id = x.id;

-- name: InsertManualPlanTask :one
-- Manual task input has no document selector. A read without a document is a lesson.
INSERT INTO plan_tasks (step_id, plan_id, user_id, position, kind, title, minutes, team_task_id)
VALUES (sqlc.arg(step_id), sqlc.arg(plan_id), sqlc.arg(user_id), sqlc.arg(position),
       CASE WHEN sqlc.arg(kind)::text = 'read' THEN 'lesson' ELSE sqlc.arg(kind) END,
       sqlc.arg(title), sqlc.arg(minutes), sqlc.narg(team_task_id))
RETURNING id;

-- name: DeleteManualPlanTasks :exec
DELETE FROM plan_tasks WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: TouchManualPlan :one
UPDATE plans SET updated_at = clock_timestamp() WHERE id = $1 RETURNING *;
