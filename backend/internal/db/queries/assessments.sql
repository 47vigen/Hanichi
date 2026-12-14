-- Every query takes user_id: rows of other users are never visible, even by id.
-- Stage transitions are conditional on the current status (`expected`), so a stale
-- job or a double click can never move an assessment twice.

-- name: GetAssessmentByProject :one
SELECT id, project_id, user_id, status, failed_stage, error, result, created_at, updated_at
FROM assessments
WHERE project_id = $1 AND user_id = $2;

-- name: GetAssessment :one
SELECT id, project_id, user_id, status, failed_stage, error, result, created_at, updated_at
FROM assessments
WHERE id = $1 AND user_id = $2;

-- name: LockAssessment :one
SELECT id, project_id, user_id, status, failed_stage, error, result, created_at, updated_at
FROM assessments
WHERE id = $1 AND user_id = $2
FOR UPDATE;

-- name: LockAssessmentByProject :one
SELECT id, project_id, user_id, status, failed_stage, error, result, created_at, updated_at
FROM assessments
WHERE project_id = $1 AND user_id = $2
FOR UPDATE;

-- name: DeleteAssessmentByProject :exec
DELETE FROM assessments WHERE project_id = $1 AND user_id = $2;

-- name: CreateAssessment :one
INSERT INTO assessments (project_id, user_id, status)
VALUES ($1, $2, 'mapping')
RETURNING id, project_id, user_id, status, failed_stage, error, result, created_at, updated_at;

-- name: AdvanceAssessment :execrows
-- Moves the assessment on and clears any earlier failure.
UPDATE assessments
SET status = sqlc.arg(next)::text, failed_stage = NULL, error = NULL, updated_at = now()
WHERE id = $1 AND user_id = $2 AND status = sqlc.arg(expected)::text;

-- name: FailAssessment :execrows
UPDATE assessments
SET status = 'failed', failed_stage = sqlc.arg(stage)::text, error = sqlc.arg(error)::text, updated_at = now()
WHERE id = $1 AND user_id = $2 AND status = sqlc.arg(expected)::text;

-- name: RetryAssessment :one
-- Puts a failed assessment back into the stage that failed.
UPDATE assessments
SET status = failed_stage, failed_stage = NULL, error = NULL, updated_at = now()
WHERE id = $1 AND user_id = $2 AND status = 'failed'
RETURNING status;

-- name: CompleteAssessment :execrows
UPDATE assessments
SET status = 'completed', failed_stage = NULL, error = NULL, result = $3, updated_at = now()
WHERE id = $1 AND user_id = $2 AND status = 'grading';

-- name: ListAssessmentConcepts :many
SELECT id, assessment_id, user_id, position, title, summary, analogy, prerequisite_ids,
       self_rating, mastery, mastery_note
FROM assessment_concepts
WHERE assessment_id = $1 AND user_id = $2
ORDER BY position;

-- name: DeleteAssessmentConcepts :exec
-- Also removes the questions (they reference their concept).
DELETE FROM assessment_concepts WHERE assessment_id = $1 AND user_id = $2;

-- name: InsertAssessmentConcept :exec
INSERT INTO assessment_concepts (id, assessment_id, user_id, position, title, summary, analogy, prerequisite_ids)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: SetConceptSelfRating :execrows
UPDATE assessment_concepts SET self_rating = $4
WHERE id = $1 AND assessment_id = $2 AND user_id = $3;

-- name: SetConceptMastery :execrows
UPDATE assessment_concepts SET mastery = $4, mastery_note = $5
WHERE id = $1 AND assessment_id = $2 AND user_id = $3;

-- name: ListAssessmentQuestions :many
SELECT id, assessment_id, concept_id, user_id, position, kind, prompt, options, correct_index,
       rubric, answer, score, feedback
FROM assessment_questions
WHERE assessment_id = $1 AND user_id = $2
ORDER BY position;

-- name: DeleteAssessmentQuestions :exec
DELETE FROM assessment_questions WHERE assessment_id = $1 AND user_id = $2;

-- name: InsertAssessmentQuestion :exec
INSERT INTO assessment_questions (id, assessment_id, concept_id, user_id, position, kind, prompt, options, correct_index, rubric)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: SetQuestionAnswer :execrows
UPDATE assessment_questions SET answer = $4
WHERE id = $1 AND assessment_id = $2 AND user_id = $3;

-- name: SetQuestionGrade :execrows
UPDATE assessment_questions SET score = $4, feedback = $5
WHERE id = $1 AND assessment_id = $2 AND user_id = $3;

-- name: CountProjectSourcesInProgress :one
SELECT count(*)::int FROM sources
WHERE project_id = $1 AND user_id = $2 AND status IN ('queued', 'processing');

-- name: SetProjectStatus :execrows
UPDATE projects SET status = $3, updated_at = now() WHERE id = $1 AND user_id = $2;

-- name: ListDocumentOutlines :many
-- One row per chunk of the project's documents in reading order. Only the first chunks of
-- a document (ord < max_excerpt_chunks) carry text, cut to excerpt_chars; later chunks give
-- just their heading path, which is enough to outline the document.
SELECT d.id AS document_id, d.title AS document_title, c.ord, c.heading_path,
       CASE WHEN c.ord < sqlc.arg(max_excerpt_chunks)::int THEN left(c.content, sqlc.arg(excerpt_chars)::int) ELSE '' END AS excerpt
FROM documents d
JOIN sources s ON s.id = d.source_id AND s.status = 'ready'
LEFT JOIN chunks c ON c.document_id = d.id
WHERE d.project_id = $1 AND d.user_id = $2
ORDER BY s.created_at, s.id, d.position, c.ord
LIMIT 20000;
