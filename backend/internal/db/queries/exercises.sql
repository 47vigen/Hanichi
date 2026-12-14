-- name: GetCodeExercise :one
SELECT * FROM code_exercises WHERE id = $1 AND user_id = $2;

-- name: LockCodeExercise :one
SELECT * FROM code_exercises WHERE id = $1 AND user_id = $2 FOR UPDATE;

-- name: GetTaskCodeExercise :one
SELECT * FROM code_exercises WHERE task_id = $1 AND user_id = $2;

-- name: ListCodeExercises :many
SELECT * FROM code_exercises WHERE project_id = $1 AND user_id = $2
ORDER BY created_at DESC, id DESC;

-- name: BeginTaskCodeExercise :one
INSERT INTO code_exercises (user_id, project_id, task_id)
SELECT t.user_id, p.project_id, t.id
FROM plan_tasks t
JOIN plans p ON p.id = t.plan_id AND p.user_id = t.user_id
WHERE t.id = sqlc.arg(task_id) AND t.user_id = sqlc.arg(user_id) AND t.kind = 'exercise'
FOR KEY SHARE OF t, p
ON CONFLICT (task_id) WHERE task_id IS NOT NULL DO UPDATE
SET status = 'pending', error = NULL, attempt_at = clock_timestamp()
WHERE code_exercises.user_id = excluded.user_id AND code_exercises.status = 'failed'
RETURNING *;

-- name: InsertCodeExercise :one
INSERT INTO code_exercises (user_id, project_id, input)
SELECT p.user_id, p.id, sqlc.arg(input) FROM projects p
WHERE p.id = sqlc.arg(project_id) AND p.user_id = sqlc.arg(user_id)
FOR KEY SHARE OF p
RETURNING *;

-- name: FinishCodeExercise :exec
UPDATE code_exercises
SET status = sqlc.arg(status), title = sqlc.narg(title), prompt = sqlc.narg(prompt),
    language = sqlc.narg(language), starter_code = sqlc.narg(starter_code), tests = sqlc.arg(tests),
    hints = sqlc.arg(hints), solution = sqlc.narg(solution), concept_key = sqlc.narg(concept_key),
    concept_title = sqlc.narg(concept_title), error = sqlc.narg(error)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND attempt_at = sqlc.arg(attempt_at)
  AND status = 'pending';

-- name: RevealCodeExercise :one
UPDATE code_exercises
SET solution_revealed_at = COALESCE(solution_revealed_at, clock_timestamp())
WHERE id = $1 AND user_id = $2 AND status = 'ready'
RETURNING *;

-- name: DeleteStandaloneCodeExercise :exec
DELETE FROM code_exercises WHERE id = $1 AND user_id = $2 AND task_id IS NULL;

-- name: GetExerciseStepContext :one
SELECT s.concept_ids, COALESCE((
    SELECT l.lesson_content FROM plan_tasks l
    WHERE l.user_id = t.user_id AND l.plan_id = t.plan_id AND l.step_id = t.step_id
      AND l.kind = 'lesson' AND l.lesson_status = 'ready' AND l.lesson_content IS NOT NULL
    ORDER BY (l.position < t.position) DESC, abs(l.position - t.position), l.position
    LIMIT 1
), '')::text AS lesson_content
FROM plan_tasks t
JOIN plan_steps s ON s.id = t.step_id AND s.user_id = t.user_id
WHERE t.id = $1 AND t.user_id = $2;

-- name: InsertCodeSubmission :one
INSERT INTO code_submissions (user_id, exercise_id, code, language, run)
SELECT e.user_id, e.id, sqlc.arg(code), e.language, sqlc.arg(run) FROM code_exercises e
WHERE e.id = sqlc.arg(exercise_id) AND e.user_id = sqlc.arg(user_id) AND e.status = 'ready'
  AND e.language = sqlc.arg(language)
FOR KEY SHARE OF e
RETURNING *;

-- name: GetCodeSubmission :one
SELECT * FROM code_submissions WHERE id = $1 AND user_id = $2;

-- name: GetLatestCodeSubmission :one
SELECT * FROM code_submissions WHERE exercise_id = $1 AND user_id = $2
ORDER BY created_at DESC, id DESC LIMIT 1;

-- name: ListCodeSubmissions :many
SELECT * FROM code_submissions WHERE exercise_id = $1 AND user_id = $2
ORDER BY created_at DESC, id DESC;

-- name: FinishCodeSubmission :execrows
UPDATE code_submissions
SET status = sqlc.arg(status), score = sqlc.narg(score), review = sqlc.narg(review), error = sqlc.narg(error)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND status = 'pending';

-- name: ClaimExerciseCardDay :execrows
UPDATE code_exercises
SET last_card_date = (statement_timestamp() AT TIME ZONE 'Asia/Tehran')::date
WHERE id = $1 AND user_id = $2 AND (
    last_card_date IS NULL OR last_card_date < (statement_timestamp() AT TIME ZONE 'Asia/Tehran')::date
);
