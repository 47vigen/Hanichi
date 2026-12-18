-- name: GetPlanByProject :one
SELECT * FROM plans WHERE project_id = $1 AND user_id = $2;

-- name: GetPlan :one
SELECT * FROM plans WHERE id = $1 AND user_id = $2;

-- name: LockPlan :one
SELECT * FROM plans WHERE id = $1 AND user_id = $2 FOR UPDATE;

-- name: CreatePlan :one
INSERT INTO plans (project_id, user_id, scope_mode, initial_daily_goal_minutes)
VALUES (sqlc.arg(project_id), sqlc.arg(user_id),
        COALESCE(sqlc.narg(scope_mode)::text, 'full'),
        COALESCE((SELECT daily_minutes FROM projects WHERE id = sqlc.arg(project_id)),
                 (SELECT daily_minutes FROM learner_profiles WHERE user_id = sqlc.arg(user_id)), 30))
RETURNING *;

-- name: BeginPlanRebuild :one
UPDATE plans
SET status = 'generating',
    error = NULL,
    scope_mode = COALESCE(sqlc.narg(scope_mode)::text, scope_mode),
    updated_at = clock_timestamp()
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: RestorePreviousPlan :one
UPDATE plans
SET status = 'ready', error = NULL, updated_at = now()
WHERE plans.id = $1 AND plans.user_id = $2 AND plans.status = 'failed'
  AND EXISTS (SELECT 1 FROM plan_steps s WHERE s.plan_id = plans.id)
RETURNING *;

-- name: HasPlanSteps :one
SELECT EXISTS (SELECT 1 FROM plan_steps WHERE plan_id = $1 AND user_id = $2)::boolean;

-- name: DeletePlanSteps :exec
DELETE FROM plan_steps WHERE plan_id = $1 AND user_id = $2;

-- name: IsPlanSharedInTeam :one
SELECT EXISTS (SELECT 1 FROM team_projects WHERE source_plan_id = $1)::boolean;

-- name: DeletePlan :exec
DELETE FROM plans WHERE id = $1 AND user_id = $2;

-- name: RestartPlan :one
UPDATE plans SET status = 'generating', error = NULL, updated_at = clock_timestamp()
WHERE id = $1 AND user_id = $2 AND status = 'failed'
RETURNING *;

-- name: CompletePlan :exec
UPDATE plans
SET status = 'ready',
    overview = $3,
    plan_meta = COALESCE(sqlc.narg(plan_meta)::jsonb, plan_meta),
    initial_daily_goal_minutes = COALESCE(sqlc.narg(initial_daily_goal_minutes)::int, initial_daily_goal_minutes),
    created_at = CASE WHEN COALESCE(sqlc.narg(refresh_created_at)::boolean, false) THEN clock_timestamp() ELSE created_at END,
    updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: FailPlan :exec
UPDATE plans SET status = 'failed', error = $4, updated_at = now()
WHERE id = $1 AND user_id = $2 AND updated_at = $3 AND status = 'generating';

-- name: InsertPlanStep :one
INSERT INTO plan_steps (plan_id, user_id, position, title, summary, concept_ids, phase_index, phase_title)
VALUES ($1, $2, $3, $4, $5, $6, sqlc.narg(phase_index)::int, sqlc.narg(phase_title)::text) RETURNING id;

-- name: InsertPlanTask :exec
-- A source can disappear while the model is generating. Validate ownership and lock
-- any surviving document until the FK is checked. A missing read becomes a lesson.
WITH doc AS (
    SELECT id FROM documents
    WHERE documents.id = sqlc.narg(document_id)::uuid
      AND documents.user_id = sqlc.arg(user_id)
      AND documents.project_id = sqlc.arg(project_id)
    FOR KEY SHARE
)
INSERT INTO plan_tasks (step_id, plan_id, user_id, position, kind, title, minutes, document_id, focus, prompt, hint, solution)
SELECT sqlc.arg(step_id), sqlc.arg(plan_id), sqlc.arg(user_id), sqlc.arg(position),
       CASE WHEN sqlc.arg(kind)::text = 'read' AND doc.id IS NULL THEN 'lesson' ELSE sqlc.arg(kind) END,
       sqlc.arg(title), sqlc.arg(minutes), doc.id,
       sqlc.narg(focus), sqlc.narg(prompt), sqlc.narg(hint), sqlc.narg(solution)
FROM (SELECT (SELECT doc.id FROM doc) AS id) doc;

-- name: ListPlanSteps :many
SELECT * FROM plan_steps WHERE user_id = $1 AND plan_id = ANY(sqlc.arg(plan_ids)::uuid[])
ORDER BY plan_id, position;

-- name: ListPlanTasks :many
-- Only the summary fields are needed for Plan and Today.
SELECT id, step_id, position, kind, title, minutes, document_id, done_at
FROM plan_tasks WHERE user_id = $1 AND plan_id = ANY(sqlc.arg(plan_ids)::uuid[])
ORDER BY step_id, position;

-- name: GetPlanTask :one
SELECT sqlc.embed(plan_tasks), p.project_id, s.position AS step_position, s.title AS step_title,
       s.summary AS step_summary, s.phase_index, s.phase_title,
       pr.title AS project_title, pr.goal AS project_goal
FROM plan_tasks
JOIN plans p ON p.id = plan_tasks.plan_id AND p.user_id = plan_tasks.user_id
JOIN plan_steps s ON s.id = plan_tasks.step_id AND s.user_id = plan_tasks.user_id
JOIN projects pr ON pr.id = p.project_id AND pr.user_id = p.user_id
WHERE plan_tasks.id = $1 AND plan_tasks.user_id = $2;

-- name: LockPlanTask :one
SELECT * FROM plan_tasks WHERE id = $1 AND user_id = $2 FOR UPDATE;

-- name: GetTaskNavigation :one
SELECT
    COALESCE((SELECT t.id::text FROM plan_tasks t
              JOIN plan_steps s ON s.id = t.step_id AND s.user_id = t.user_id
              WHERE t.plan_id = base.plan_id AND t.user_id = base.user_id
                AND (s.position, t.position) < (bs.position, base.position)
              ORDER BY s.position DESC, t.position DESC LIMIT 1), '')::text AS prev_id,
    COALESCE((SELECT t.id::text FROM plan_tasks t
              JOIN plan_steps s ON s.id = t.step_id AND s.user_id = t.user_id
              WHERE t.plan_id = base.plan_id AND t.user_id = base.user_id
                AND (s.position, t.position) > (bs.position, base.position)
              ORDER BY s.position, t.position LIMIT 1), '')::text AS next_id,
    (SELECT count(*) FROM plan_steps s WHERE s.plan_id = base.plan_id AND s.user_id = base.user_id)::int AS total_steps
FROM plan_tasks base
JOIN plan_steps bs ON bs.id = base.step_id AND bs.user_id = base.user_id
WHERE base.id = $1 AND base.user_id = $2;

-- name: SetPlanTaskDone :one
UPDATE plan_tasks
SET done_at = CASE WHEN sqlc.arg(done)::boolean THEN COALESCE(done_at, clock_timestamp()) ELSE NULL END
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: RefreshStepCompletion :exec
UPDATE plan_steps s
SET completed_at = (
    SELECT CASE WHEN count(*) = count(t.done_at) THEN max(t.done_at) END
    FROM plan_tasks t WHERE t.step_id = s.id AND t.user_id = s.user_id
)
WHERE s.id = $1 AND s.user_id = $2;

-- name: ActivatePlannedProject :exec
UPDATE projects SET status = 'active', updated_at = now()
WHERE id = $1 AND user_id = $2 AND status = 'planned';

-- name: LockUpcomingLessons :many
-- Ready and generating lessons still count toward the two-lesson window.
SELECT t.id, t.lesson_status
FROM plan_tasks t
JOIN plan_steps s ON s.id = t.step_id AND s.user_id = t.user_id
WHERE t.plan_id = sqlc.arg(plan_id) AND t.user_id = sqlc.arg(user_id)
  AND t.kind = 'lesson' AND t.done_at IS NULL AND t.team_task_id IS NULL
  AND (NOT sqlc.arg(first_step_only)::boolean OR s.id = (
    SELECT first_step.id FROM plan_steps first_step
    WHERE first_step.plan_id = t.plan_id AND first_step.user_id = t.user_id
      AND first_step.completed_at IS NULL
    ORDER BY first_step.position LIMIT 1
  ))
ORDER BY s.position, t.position
LIMIT 2 FOR UPDATE OF t;

-- name: BeginLesson :one
UPDATE plan_tasks
SET lesson_status = 'generating', lesson_error = NULL, lesson_content = NULL, lesson_updated_at = clock_timestamp()
WHERE id = $1 AND user_id = $2 RETURNING *;

-- name: FinishLesson :exec
UPDATE plan_tasks
SET lesson_status = $4, lesson_content = $5, lesson_error = $6, lesson_updated_at = now()
WHERE id = $1 AND user_id = $2 AND lesson_updated_at = $3 AND lesson_status = 'generating';

-- name: ListTodayProjects :many
SELECT pr.id AS project_id, pr.title, pr.urgency, pr.importance, pr.pinned_at, p.id AS plan_id,
       COALESCE(p.status, '')::text AS plan_status,
       COALESCE(a.status, '')::text AS assessment_status,
       EXISTS (SELECT 1 FROM sources s WHERE s.project_id = pr.id AND s.user_id = pr.user_id
               AND s.status IN ('queued', 'processing')) AS sources_pending
FROM projects pr
LEFT JOIN plans p ON p.project_id = pr.id AND p.user_id = pr.user_id
LEFT JOIN assessments a ON a.project_id = pr.id AND a.user_id = pr.user_id
WHERE pr.user_id = $1
ORDER BY ((CASE pr.urgency WHEN 'high' THEN 2 WHEN 'normal' THEN 1 ELSE 0 END) +
          (CASE pr.importance WHEN 'high' THEN 2 WHEN 'normal' THEN 1 ELSE 0 END)) DESC,
         (CASE pr.urgency WHEN 'high' THEN 2 WHEN 'normal' THEN 1 ELSE 0 END) DESC,
         (CASE pr.importance WHEN 'high' THEN 2 WHEN 'normal' THEN 1 ELSE 0 END) DESC,
         (pr.pinned_at IS NOT NULL) DESC,
         COALESCE((SELECT max(t.done_at) FROM plan_tasks t
                   WHERE t.plan_id = p.id AND t.user_id = pr.user_id AND t.done_at IS NOT NULL),
                  p.created_at, pr.created_at) DESC, pr.id;

-- name: ListPlanningDocuments :many
SELECT d.id, d.title, d.url, d.char_count, d.lang,
       (row_number() OVER (ORDER BY s.created_at, s.id, d.position))::int AS position,
       ARRAY(SELECT h.heading_path FROM (
           SELECT left(c.heading_path, 180) AS heading_path, min(c.ord) AS first_ord
           FROM chunks c WHERE c.document_id = d.id AND c.user_id = d.user_id AND c.heading_path <> ''
           GROUP BY left(c.heading_path, 180)
           ORDER BY first_ord, heading_path
           LIMIT 15
       ) h)::text[] AS headings
FROM documents d
JOIN sources s ON s.id = d.source_id AND s.user_id = d.user_id
WHERE d.project_id = $1 AND d.user_id = $2 AND s.status = 'ready' AND s.role = 'reference'
ORDER BY s.created_at, s.id, d.position;

-- name: ListRoadmapDocuments :many
SELECT d.id, d.title, d.content, d.char_count, s.role, s.kind
FROM documents d
JOIN sources s ON s.id = d.source_id AND s.user_id = d.user_id
WHERE d.project_id = $1 AND d.user_id = $2 AND s.status = 'ready'
  AND (s.role = 'roadmap' OR s.kind = 'text')
ORDER BY (s.role = 'roadmap') DESC, s.created_at, d.position;

-- name: PutTaskNote :one
UPDATE plan_tasks SET note = NULLIF(sqlc.arg(body)::text, ''), note_updated_at = clock_timestamp()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING id;

-- name: GetStepProject :one
SELECT p.project_id
FROM plan_steps s
JOIN plans p ON p.id = s.plan_id AND p.user_id = s.user_id
WHERE s.id = sqlc.arg(step_id) AND s.user_id = sqlc.arg(user_id);

-- name: UpsertStepFeedback :one
INSERT INTO step_feedback (user_id, project_id, step_id, rating, comment)
SELECT s.user_id, p.project_id, s.id, sqlc.arg(rating)::int, sqlc.arg(comment)::text
FROM plan_steps s
JOIN plans p ON p.id = s.plan_id AND p.user_id = s.user_id
WHERE s.id = sqlc.arg(step_id) AND s.user_id = sqlc.arg(user_id) AND p.project_id = sqlc.arg(project_id)
ON CONFLICT (user_id, step_id) DO UPDATE
SET rating = EXCLUDED.rating, comment = EXCLUDED.comment, updated_at = clock_timestamp()
RETURNING rating, comment, updated_at;

-- name: ListStepFeedbackByPlans :many
SELECT f.step_id, f.rating, f.comment, f.updated_at
FROM plan_steps s
JOIN step_feedback f ON f.step_id = s.id AND f.user_id = s.user_id
WHERE s.user_id = sqlc.arg(user_id) AND s.plan_id = ANY(sqlc.arg(plan_ids)::uuid[]);

-- name: GetStepFeedback :one
SELECT rating, comment, updated_at FROM step_feedback WHERE user_id = $1 AND step_id = $2;

-- name: ArchivePlanStepFeedback :exec
INSERT INTO step_feedback_history (id, user_id, project_id, step_title, rating, comment, updated_at)
SELECT f.id, f.user_id, f.project_id, s.title, f.rating, f.comment, f.updated_at
FROM plan_steps s
JOIN step_feedback f ON f.step_id = s.id AND f.user_id = s.user_id
WHERE s.plan_id = sqlc.arg(plan_id) AND s.user_id = sqlc.arg(user_id);

-- name: ListRecentStepFeedback :many
-- Reserve room for one other-project entry when available.
WITH feedback AS NOT MATERIALIZED (
    SELECT f.id, f.project_id, s.title AS step_title, f.rating, f.comment, f.updated_at
    FROM step_feedback f
    JOIN plan_steps s ON s.id = f.step_id AND s.user_id = f.user_id
    WHERE f.user_id = sqlc.arg(user_id)
    UNION ALL
    SELECT id, project_id, step_title, rating, comment, updated_at
    FROM step_feedback_history
    WHERE user_id = sqlc.arg(user_id)
), other_projects AS (
    SELECT * FROM feedback WHERE project_id <> sqlc.arg(project_id)::uuid
    ORDER BY updated_at DESC, id
    LIMIT 12
), this_project AS (
    SELECT * FROM feedback WHERE project_id = sqlc.arg(project_id)::uuid
    ORDER BY updated_at DESC, id
    LIMIT (CASE WHEN EXISTS (SELECT 1 FROM other_projects) THEN 11 ELSE 12 END)
)
SELECT (f.project_id = sqlc.arg(project_id)::uuid)::boolean AS same_project,
       pr.title AS project_title, f.step_title, f.rating, f.comment
FROM (SELECT * FROM this_project UNION ALL SELECT * FROM other_projects) f
JOIN projects pr ON pr.id = f.project_id AND pr.user_id = sqlc.arg(user_id)
ORDER BY same_project DESC, f.updated_at DESC, f.id
LIMIT 12;
