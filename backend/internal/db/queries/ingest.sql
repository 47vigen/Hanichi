-- Queries used by the background worker. Jobs carry user_id, so every query is still scoped by it.

-- name: GetSourceForIngest :one
SELECT id, project_id, user_id, kind, role, title, url, crawl, file_path, raw_text, status
FROM sources
WHERE id = $1 AND user_id = $2;

-- name: LockSource :one
-- Used inside the final transaction: if the source was deleted meanwhile there is no row.
SELECT id, project_id FROM sources WHERE id = $1 AND user_id = $2 FOR UPDATE;

-- name: MarkSourceProcessing :execrows
UPDATE sources SET status = 'processing', error = NULL, progress = NULL, updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: SetSourceProgress :exec
UPDATE sources SET progress = $3, updated_at = now() WHERE id = $1 AND user_id = $2;

-- name: MarkSourceReady :exec
UPDATE sources SET status = 'ready', error = NULL, progress = NULL, updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: MarkSourceFailed :exec
UPDATE sources SET status = 'failed', error = $3, progress = NULL, updated_at = now()
WHERE id = $1 AND user_id = $2;

-- name: DeleteSourceDocuments :exec
DELETE FROM documents WHERE source_id = $1 AND user_id = $2;

-- name: InsertDocument :one
INSERT INTO documents (source_id, project_id, user_id, title, url, position, content, char_count, lang)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING id;

-- name: InsertChunks :copyfrom
INSERT INTO chunks (document_id, project_id, user_id, ord, heading_path, content)
VALUES ($1, $2, $3, $4, $5, $6);
