-- name: ListCards :many
SELECT * FROM cards
WHERE user_id = sqlc.arg(user_id) AND project_id = sqlc.arg(project_id)
  AND (sqlc.narg(state)::text IS NULL OR state = sqlc.narg(state))
ORDER BY created_at DESC, id;

-- name: InsertCard :one
-- Provenance may have been deleted while a generation job was running.
INSERT INTO cards (user_id, project_id, kind, front, back, source, batch_id,
                   annotation_id, document_id, task_id, concept_key, concept_title)
SELECT p.user_id, p.id, sqlc.arg(kind), sqlc.arg(front), sqlc.arg(back), sqlc.arg(source), sqlc.narg(batch_id),
    (SELECT a.id FROM annotations a WHERE a.id = sqlc.narg(annotation_id) AND a.user_id = p.user_id AND a.project_id = p.id FOR KEY SHARE),
    (SELECT d.id FROM documents d WHERE d.id = sqlc.narg(document_id) AND d.user_id = p.user_id AND d.project_id = p.id FOR KEY SHARE),
    (SELECT t.id FROM plan_tasks t JOIN plans pl ON pl.id = t.plan_id AND pl.user_id = t.user_id
     WHERE t.id = sqlc.narg(task_id) AND t.user_id = p.user_id AND pl.project_id = p.id FOR KEY SHARE OF t),
    sqlc.narg(concept_key), sqlc.narg(concept_title)
FROM projects p WHERE p.user_id = sqlc.arg(user_id) AND p.id = sqlc.arg(project_id)
RETURNING *;

-- name: LockPracticeCard :one
SELECT sqlc.embed(cards), p.title AS project_title
FROM cards JOIN projects p ON p.id = cards.project_id AND p.user_id = cards.user_id
WHERE cards.id = $1 AND cards.user_id = $2
FOR UPDATE OF cards;

-- name: UpdatePracticeCard :one
UPDATE cards SET front = $3, back = $4, suspended = $5, updated_at = now()
WHERE id = $1 AND user_id = $2 RETURNING *;

-- name: DeletePracticeCard :execrows
DELETE FROM cards WHERE id = $1 AND user_id = $2;

-- name: ReschedulePracticeCard :one
UPDATE cards SET state = $3, due = $4, stability = $5, difficulty = $6, elapsed_days = $7,
    scheduled_days = $8, reps = $9, lapses = $10, last_review = $11, updated_at = now()
WHERE id = $1 AND user_id = $2 RETURNING *;

-- name: InsertCardReview :exec
INSERT INTO card_reviews (user_id, card_id, rating, prior_state, due, reviewed_at, duration_ms)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: CountPracticeReviews :one
SELECT count(*) FILTER (WHERE r.prior_state = 'new')::int AS first_reviews,
       count(*) FILTER (WHERE sqlc.narg(project_id)::uuid IS NULL OR c.project_id = sqlc.narg(project_id))::int AS reviewed_today
FROM card_reviews r JOIN cards c ON c.id = r.card_id AND c.user_id = r.user_id
WHERE r.user_id = sqlc.arg(user_id) AND r.reviewed_at >= sqlc.arg(day_start)::timestamptz
  AND r.reviewed_at < sqlc.arg(day_end)::timestamptz;

-- name: CountPracticeCards :one
SELECT count(*) FILTER (WHERE state <> 'new' AND due <= sqlc.arg(as_of)::timestamptz)::int AS due_count,
       count(*) FILTER (WHERE state = 'new')::int AS new_count
FROM cards WHERE user_id = sqlc.arg(user_id) AND NOT suspended
    AND (sqlc.narg(project_id)::uuid IS NULL OR project_id = sqlc.narg(project_id));

-- name: ListDuePracticeCards :many
SELECT sqlc.embed(cards), p.title AS project_title
FROM cards JOIN projects p ON p.id = cards.project_id AND p.user_id = cards.user_id
WHERE cards.user_id = sqlc.arg(user_id) AND NOT suspended AND state <> 'new' AND due <= sqlc.arg(as_of)::timestamptz
  AND (sqlc.narg(project_id)::uuid IS NULL OR cards.project_id = sqlc.narg(project_id))
ORDER BY due, cards.id LIMIT sqlc.arg(row_limit);

-- name: ListNewPracticeCards :many
SELECT sqlc.embed(cards), p.title AS project_title
FROM cards JOIN projects p ON p.id = cards.project_id AND p.user_id = cards.user_id
WHERE cards.user_id = sqlc.arg(user_id) AND NOT suspended AND state = 'new'
  AND (sqlc.narg(project_id)::uuid IS NULL OR cards.project_id = sqlc.narg(project_id))
ORDER BY cards.created_at, cards.id LIMIT sqlc.arg(row_limit);

-- name: ListTodayPractice :many
WITH counts AS (
    SELECT project_id,
           count(*) FILTER (WHERE state <> 'new' AND due <= sqlc.arg(as_of)::timestamptz)::int AS due_count,
           count(*) FILTER (WHERE state = 'new')::int AS new_count
    FROM cards WHERE user_id = sqlc.arg(user_id) AND NOT suspended GROUP BY project_id
)
SELECT plans.project_id, COALESCE(counts.due_count, 0)::int AS due_count,
       COALESCE(counts.new_count, 0)::int AS new_count, COALESCE(quizzes.status, 'none')::text AS quiz_status
FROM plans
LEFT JOIN counts ON counts.project_id = plans.project_id
LEFT JOIN quizzes ON quizzes.project_id = plans.project_id AND quizzes.user_id = plans.user_id
    AND quizzes.local_date = sqlc.arg(local_date)
WHERE plans.user_id = sqlc.arg(user_id) AND plans.status = 'ready';

-- name: InsertCardBatch :one
INSERT INTO card_batches (user_id, project_id, input)
SELECT p.user_id, p.id, sqlc.arg(input) FROM projects p WHERE p.user_id = sqlc.arg(user_id) AND p.id = sqlc.arg(project_id)
RETURNING *;

-- name: GetCardBatch :one
SELECT * FROM card_batches WHERE id = $1 AND user_id = $2;

-- name: FinishCardBatch :execrows
UPDATE card_batches SET status = $3, error = $4 WHERE id = $1 AND user_id = $2 AND status = 'pending';

-- name: ListBatchCards :many
SELECT * FROM cards WHERE batch_id = $1 AND user_id = $2 ORDER BY created_at, id;

-- name: GetPracticeDocument :one
SELECT d.title, d.content, s.status
FROM documents d JOIN sources s ON s.id = d.source_id AND s.user_id = d.user_id AND s.project_id = d.project_id
WHERE d.id = $1 AND d.user_id = $2 AND d.project_id = $3;

-- name: GetPracticeLesson :one
SELECT t.title, t.kind, t.lesson_status, t.lesson_content
FROM plan_tasks t JOIN plans p ON p.id = t.plan_id AND p.user_id = t.user_id
WHERE t.id = $1 AND t.user_id = $2 AND p.project_id = $3;

-- name: ListPracticeAnnotations :many
SELECT sqlc.embed(annotations), COALESCE(d.title, t.title, '')::text AS title,
       COALESCE(CASE WHEN annotations.translation_lang IS NOT NULL THEN tr.content
           WHEN annotations.task_id IS NOT NULL THEN t.lesson_content ELSE d.content END, '')::text AS content
FROM annotations
LEFT JOIN documents d ON d.id = annotations.document_id AND d.user_id = annotations.user_id
LEFT JOIN plan_tasks t ON t.id = annotations.task_id AND t.user_id = annotations.user_id AND t.lesson_status = 'ready'
LEFT JOIN doc_translations tr ON tr.document_id = d.id AND tr.user_id = d.user_id
    AND tr.lang = annotations.translation_lang AND tr.status = 'ready'
WHERE annotations.user_id = $1 AND annotations.project_id = $2 AND annotations.id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ListPracticeWeakMarks :many
SELECT exact, body FROM annotations
WHERE user_id = $1 AND project_id = $2 AND kind = 'weak' AND resolved_at IS NULL
ORDER BY created_at DESC, id LIMIT 12;

-- name: ListPracticeRecentSteps :many
SELECT s.title, s.summary FROM plan_steps s
JOIN plans p ON p.id = s.plan_id AND p.user_id = s.user_id
WHERE s.user_id = $1 AND p.project_id = $2 AND s.completed_at IS NOT NULL
ORDER BY s.completed_at DESC, s.id LIMIT 5;

-- name: ListPracticeRecentLessons :many
SELECT t.title, left(t.lesson_content, 1800)::text AS content
FROM plan_tasks t JOIN plans p ON p.id = t.plan_id AND p.user_id = t.user_id
WHERE t.user_id = $1 AND p.project_id = $2 AND t.kind = 'lesson'
  AND t.lesson_status = 'ready' AND t.done_at IS NOT NULL
ORDER BY t.done_at DESC, t.id LIMIT 5;

-- name: ListPracticeLapsedCards :many
SELECT front, back, lapses FROM cards
WHERE user_id = $1 AND project_id = $2 AND lapses > 0 AND NOT suspended
ORDER BY lapses DESC, last_review DESC, id LIMIT 8;

-- name: GetQuizByDay :one
SELECT * FROM quizzes WHERE user_id = $1 AND project_id = $2 AND local_date = $3;

-- name: BeginPracticeQuiz :one
INSERT INTO quizzes (user_id, project_id, local_date)
SELECT p.user_id, p.id, sqlc.arg(local_date) FROM projects p WHERE p.user_id = sqlc.arg(user_id) AND p.id = sqlc.arg(project_id)
ON CONFLICT (user_id, project_id, local_date) DO UPDATE
SET status = 'pending', error = NULL, generation_id = gen_random_uuid()
WHERE quizzes.status = 'failed'
RETURNING *;

-- name: GetPracticeQuiz :one
SELECT * FROM quizzes WHERE id = $1 AND user_id = $2;

-- name: FinishQuizGeneration :execrows
UPDATE quizzes SET status = $4, error = $5
WHERE id = $1 AND user_id = $2 AND generation_id = $3 AND status = 'pending';

-- name: ListPracticeQuizItems :many
SELECT * FROM quiz_items WHERE quiz_id = $1 AND user_id = $2 ORDER BY position;

-- name: GetPracticeQuizItem :one
SELECT * FROM quiz_items WHERE id = $1 AND user_id = $2;

-- name: LockPracticeQuizForItem :one
SELECT sqlc.embed(quizzes) FROM quizzes
JOIN quiz_items i ON i.quiz_id = quizzes.id AND i.user_id = quizzes.user_id
WHERE i.id = $1 AND i.user_id = $2 FOR UPDATE OF quizzes;

-- name: InsertPracticeQuizItem :exec
INSERT INTO quiz_items (user_id, quiz_id, position, kind, prompt, choices, correct_choice_index, answers,
    accepted_variants, model_answer, rubric, explanation, concept_key, concept_title, from_weak_mark)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15);

-- name: AnswerPracticeQuizItem :one
UPDATE quiz_items SET grading_status = 'pending', answer_choice_index = $3, answer_text = $4,
    answered_at = clock_timestamp()
WHERE id = $1 AND user_id = $2 AND grading_status = 'unanswered' RETURNING *;

-- name: GradePracticeQuizItem :one
UPDATE quiz_items SET grading_status = $3, correct = $4, score = $5, feedback = $6
WHERE id = $1 AND user_id = $2 AND grading_status = 'pending' RETURNING *;

-- name: GetPracticeQuizGrades :one
SELECT count(*)::int AS item_count,
       count(*) FILTER (WHERE grading_status = 'graded')::int AS graded_count,
       count(*) FILTER (WHERE correct)::int AS correct_count,
       COALESCE(avg(score), 0)::double precision AS score
FROM quiz_items WHERE quiz_id = $1 AND user_id = $2;

-- name: CompletePracticeQuiz :exec
UPDATE quizzes SET status = 'completed', score = $3, summary = $4, completed_at = now()
WHERE id = $1 AND user_id = $2 AND status = 'ready';
