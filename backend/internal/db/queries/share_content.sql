-- name: ListShareContent :many
-- Every lesson and exercise task of a project's plan in plan order, with the owner's generation state.
-- exercise_status is '' for an exercise task that has no code_exercises row yet.
SELECT t.id AS task_id, t.kind, t.title AS task_title, t.team_task_id, s.id AS step_id, s.title AS step_title,
       t.lesson_status, t.lesson_updated_at, COALESCE(e.status, '')::text AS exercise_status
FROM plans p
JOIN plan_steps s ON s.plan_id = p.id AND s.user_id = p.user_id
JOIN plan_tasks t ON t.step_id = s.id AND t.user_id = p.user_id
LEFT JOIN code_exercises e ON e.task_id = t.id AND e.user_id = t.user_id
WHERE p.project_id = sqlc.arg(project_id) AND p.user_id = sqlc.arg(user_id) AND t.kind IN ('lesson', 'exercise')
ORDER BY s.position, t.position;

-- name: GetTaskGroupLink :one
-- Whether a task is a member's copy that follows a group's source task (its content is the manager's to generate).
SELECT (team_task_id IS NOT NULL)::boolean AS linked FROM plan_tasks WHERE id = $1 AND user_id = $2;

-- name: CopyTeamLessonContent :exec
-- Copy generated lessons from the shared source plan into a new copy (matched by step and task position).
UPDATE plan_tasks c
SET lesson_status = 'ready', lesson_content = src.lesson_content, lesson_error = NULL, lesson_updated_at = clock_timestamp()
FROM plan_steps cs
JOIN plan_steps ss ON ss.plan_id = sqlc.arg(source_plan_id) AND ss.position = cs.position
JOIN plan_tasks src ON src.step_id = ss.id
WHERE cs.plan_id = sqlc.arg(plan_id) AND c.step_id = cs.id AND c.kind = 'lesson'
  AND src.position = c.position AND src.lesson_status = 'ready' AND src.lesson_content IS NOT NULL;

-- name: CopyTeamExercises :exec
-- Copy the source owner's finished exercises (no submissions, solution not revealed) onto the copy's tasks.
INSERT INTO code_exercises (user_id, project_id, task_id, input, status, title, prompt, language, starter_code,
                            tests, hints, solution, concept_key, concept_title)
SELECT sqlc.arg(user_id), sqlc.arg(project_id), c.id, e.input, e.status, e.title, e.prompt, e.language, e.starter_code,
       e.tests, e.hints, e.solution, e.concept_key, e.concept_title
FROM plan_steps cs
JOIN plan_tasks c ON c.step_id = cs.id AND c.kind = 'exercise'
JOIN plan_steps ss ON ss.plan_id = sqlc.arg(source_plan_id) AND ss.position = cs.position
JOIN plan_tasks src ON src.step_id = ss.id AND src.position = c.position AND src.kind = 'exercise'
JOIN code_exercises e ON e.task_id = src.id AND e.user_id = src.user_id AND e.status IN ('ready', 'not_applicable')
WHERE cs.plan_id = sqlc.arg(plan_id);
