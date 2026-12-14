-- Every query takes user_id: rows of other users are never visible, even by id.

-- name: CreateProject :one
INSERT INTO projects (user_id, title, goal, urgency, importance)
VALUES ($1, $2, $3, COALESCE(sqlc.narg(urgency)::text, 'normal'), COALESCE(sqlc.narg(importance)::text, 'normal'))
RETURNING id, user_id, title, goal, status, title_generated, created_at, updated_at, pinned_at, urgency, importance;

-- name: ListProjects :many
SELECT p.id, p.title, p.goal, p.status, p.created_at, p.updated_at, p.pinned_at, p.urgency, p.importance,
       (SELECT count(*) FROM sources s WHERE s.project_id = p.id)::int   AS source_count,
       (SELECT count(*) FROM documents d WHERE d.project_id = p.id)::int AS document_count
FROM projects p
WHERE p.user_id = $1
ORDER BY (p.pinned_at IS NOT NULL) DESC, p.pinned_at ASC, p.created_at DESC, p.id;

-- name: GetProject :one
SELECT p.id, p.title, p.goal, p.status, p.created_at, p.updated_at, p.pinned_at, p.urgency, p.importance,
       (SELECT count(*) FROM sources s WHERE s.project_id = p.id)::int   AS source_count,
       (SELECT count(*) FROM documents d WHERE d.project_id = p.id)::int AS document_count
FROM projects p
WHERE p.id = $1 AND p.user_id = $2;

-- name: UpdateProject :one
-- A new title means the user chose it: the background job must leave it alone from now on.
UPDATE projects SET
    title           = COALESCE(sqlc.narg(title)::text, title),
    title_generated = CASE WHEN sqlc.narg(title)::text IS NOT NULL THEN false ELSE title_generated END,
    goal            = COALESCE(sqlc.narg(goal)::text, goal),
    pinned_at       = CASE sqlc.narg(pinned)::boolean
                          WHEN true THEN COALESCE(pinned_at, now())
                          WHEN false THEN NULL
                          ELSE pinned_at
                      END,
    urgency         = COALESCE(sqlc.narg(urgency)::text, urgency),
    importance      = COALESCE(sqlc.narg(importance)::text, importance),
    updated_at      = now()
WHERE id = $1 AND user_id = $2
RETURNING id;

-- name: SetGeneratedProjectTitle :execrows
UPDATE projects SET title = $3, updated_at = now()
WHERE id = $1 AND user_id = $2 AND title_generated;

-- name: GetProjectGoal :one
SELECT goal, title_generated, urgency, importance FROM projects WHERE id = $1 AND user_id = $2;

-- name: LockProject :one
SELECT id FROM projects WHERE id = $1 AND user_id = $2 FOR NO KEY UPDATE;

-- name: TouchProject :exec
UPDATE projects SET updated_at = now() WHERE id = $1 AND user_id = $2;

-- name: ListProjectUploadPaths :many
SELECT file_path FROM sources
WHERE project_id = $1 AND user_id = $2 AND file_path IS NOT NULL;

-- name: DeleteProject :execrows
DELETE FROM projects WHERE id = $1 AND user_id = $2;

-- name: CreateSource :one
INSERT INTO sources (project_id, user_id, kind, title, url, crawl, file_path, raw_text)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id;

-- name: ListSources :many
SELECT s.id, s.kind, s.title, s.url, s.status, s.error, s.progress, s.created_at,
       (SELECT count(*) FROM documents d WHERE d.source_id = s.id)::int AS document_count
FROM sources s
WHERE s.project_id = $1 AND s.user_id = $2
ORDER BY s.created_at, s.id;

-- name: GetSource :one
SELECT s.id, s.kind, s.title, s.url, s.status, s.error, s.progress, s.created_at,
       (SELECT count(*) FROM documents d WHERE d.source_id = s.id)::int AS document_count
FROM sources s
WHERE s.id = $1 AND s.project_id = $2 AND s.user_id = $3;

-- name: GetSourceFile :one
SELECT file_path FROM sources WHERE id = $1 AND project_id = $2 AND user_id = $3;

-- name: DeleteSource :execrows
DELETE FROM sources WHERE id = $1 AND project_id = $2 AND user_id = $3;

-- name: RequeueFailedSource :execrows
UPDATE sources SET status = 'queued', error = NULL, progress = NULL, updated_at = now()
WHERE id = $1 AND project_id = $2 AND user_id = $3 AND status = 'failed';

-- name: ListDocuments :many
SELECT d.id, d.source_id, d.title, d.url, d.char_count, d.lang,
       (row_number() OVER (ORDER BY s.created_at, s.id, d.position))::int AS position
FROM documents d
JOIN sources s ON s.id = d.source_id
WHERE d.project_id = $1 AND d.user_id = $2
ORDER BY s.created_at, s.id, d.position;

-- name: GetDocument :one
-- position is the document's place in the whole project's reading order, as in ListDocuments.
SELECT t.id, t.source_id, t.title, t.url, t.char_count, t.lang, t.content, t.position
FROM (
    SELECT d.id, d.source_id, d.title, d.url, d.char_count, d.lang, d.content,
           (row_number() OVER (ORDER BY s.created_at, s.id, d.position))::int AS position
    FROM documents d
    JOIN sources s ON s.id = d.source_id
    WHERE d.user_id = $2
      AND d.project_id = (SELECT x.project_id FROM documents x WHERE x.id = $1 AND x.user_id = $2)
) t
WHERE t.id = $1;

-- name: SearchChunks :many
-- Full-text search inside one project. websearch syntax: quoted phrases, OR, -exclude.
SELECT c.id, c.document_id, d.title AS document_title, c.heading_path, c.content,
       ts_rank(c.tsv, websearch_to_tsquery('simple', sqlc.arg(query)::text))::float4 AS rank
FROM chunks c
JOIN documents d ON d.id = c.document_id
WHERE c.user_id = $1
  AND c.project_id = $2
  AND c.tsv @@ websearch_to_tsquery('simple', sqlc.arg(query)::text)
ORDER BY rank DESC, c.document_id, c.ord
LIMIT sqlc.arg(max_results)::int;
