-- name: GetDocTranslation :one
SELECT * FROM doc_translations WHERE user_id = $1 AND document_id = $2 AND lang = $3;

-- name: QueueDocTranslation :one
INSERT INTO doc_translations (user_id, document_id, lang)
SELECT d.user_id, d.id, sqlc.arg(lang)
FROM documents d WHERE d.id = sqlc.arg(document_id) AND d.user_id = sqlc.arg(user_id)
FOR KEY SHARE
ON CONFLICT (user_id, document_id, lang) DO UPDATE
SET status = 'pending', content = NULL, error = NULL, progress = 0, attempt_at = NULL,
    created_at = GREATEST(clock_timestamp(), doc_translations.created_at + interval '1 microsecond'),
    updated_at = clock_timestamp()
WHERE doc_translations.status = 'failed'
RETURNING *;

-- name: StartDocTranslation :one
UPDATE doc_translations
SET attempt_at = GREATEST(clock_timestamp(), attempt_at + interval '1 microsecond'),
    progress = 0, updated_at = clock_timestamp()
WHERE id = $1 AND user_id = $2 AND created_at = $3 AND status = 'pending'
RETURNING *;

-- name: GetDocTranslationSource :one
SELECT project_id, content FROM documents WHERE id = $1 AND user_id = $2;

-- name: UpdateDocTranslationProgress :execrows
UPDATE doc_translations SET progress = sqlc.arg(progress), updated_at = clock_timestamp()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND status = 'pending'
  AND created_at = sqlc.arg(created_at) AND attempt_at = sqlc.arg(attempt_at);

-- name: FinishDocTranslation :exec
UPDATE doc_translations
SET status = sqlc.arg(status), content = sqlc.narg(content), error = sqlc.narg(error),
    progress = CASE WHEN sqlc.arg(status) = 'ready' THEN 100 ELSE progress END,
    updated_at = clock_timestamp()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND status = 'pending'
  AND created_at = sqlc.arg(created_at) AND attempt_at = sqlc.arg(attempt_at);
