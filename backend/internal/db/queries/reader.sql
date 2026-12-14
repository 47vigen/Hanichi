-- name: GetReaderSettings :one
SELECT settings FROM reader_settings WHERE user_id = $1;

-- name: PutReaderSettings :exec
INSERT INTO reader_settings (user_id, settings) VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET settings = excluded.settings, updated_at = clock_timestamp();

-- name: CheckReaderDocument :one
SELECT id FROM documents WHERE id = $1 AND user_id = $2;

-- name: CheckReaderTask :one
SELECT id FROM plan_tasks
WHERE id = $1 AND user_id = $2 AND kind = 'lesson' AND lesson_status = 'ready';

-- name: CheckReadyDocTranslation :one
SELECT id FROM doc_translations
WHERE user_id = $1 AND document_id = $2 AND lang = $3 AND status = 'ready' AND content IS NOT NULL;

-- name: InsertAnnotation :one
INSERT INTO annotations (user_id, project_id, document_id, kind, color, exact, prefix, suffix, start_offset, end_offset, body, translation_lang)
SELECT d.user_id, d.project_id, d.id, sqlc.arg(kind), sqlc.narg(color), sqlc.narg(exact),
       sqlc.narg(prefix), sqlc.narg(suffix), sqlc.narg(start_offset), sqlc.narg(end_offset), sqlc.narg(body), sqlc.narg(translation_lang)
FROM documents d WHERE d.id = sqlc.arg(source_id) AND d.user_id = sqlc.arg(user_id)
FOR KEY SHARE
RETURNING *;

-- name: InsertTaskAnnotation :one
INSERT INTO annotations (user_id, project_id, task_id, kind, color, exact, prefix, suffix, start_offset, end_offset, body)
SELECT t.user_id, p.project_id, t.id, sqlc.arg(kind), sqlc.narg(color), sqlc.narg(exact),
       sqlc.narg(prefix), sqlc.narg(suffix), sqlc.narg(start_offset), sqlc.narg(end_offset), sqlc.narg(body)
FROM plan_tasks t
JOIN plans p ON p.id = t.plan_id AND p.user_id = t.user_id
WHERE t.id = sqlc.arg(source_id) AND t.user_id = sqlc.arg(user_id)
  AND t.kind = 'lesson' AND t.lesson_status = 'ready'
FOR SHARE OF t
RETURNING *;

-- name: ListDocumentAnnotations :many
SELECT * FROM annotations WHERE document_id = sqlc.arg(document_id)::uuid AND user_id = sqlc.arg(user_id)
ORDER BY start_offset NULLS LAST, created_at, id;

-- name: ListTaskAnnotations :many
SELECT * FROM annotations WHERE task_id = sqlc.arg(task_id)::uuid AND user_id = sqlc.arg(user_id)
ORDER BY start_offset NULLS LAST, created_at, id;

-- name: LockAnnotation :one
SELECT * FROM annotations WHERE id = $1 AND user_id = $2 FOR UPDATE;

-- name: UpdateAnnotation :one
UPDATE annotations
SET color = COALESCE(sqlc.narg(color), color),
    body = CASE WHEN sqlc.arg(update_body)::boolean THEN sqlc.narg(body) ELSE body END,
    resolved_at = CASE sqlc.narg(resolved)::boolean
        WHEN true THEN COALESCE(resolved_at, clock_timestamp())
        WHEN false THEN NULL
        ELSE resolved_at END,
    updated_at = clock_timestamp()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING *;

-- name: DeleteAnnotation :execrows
DELETE FROM annotations WHERE id = $1 AND user_id = $2;

-- name: ListProjectAnnotations :many
SELECT sqlc.embed(annotations), d.title AS document_title, t.title AS task_title
FROM annotations
LEFT JOIN documents d ON d.id = annotations.document_id AND d.user_id = annotations.user_id
LEFT JOIN plan_tasks t ON t.id = annotations.task_id AND t.user_id = annotations.user_id
WHERE annotations.project_id = sqlc.arg(project_id) AND annotations.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(kind)::text IS NULL OR annotations.kind = sqlc.narg(kind))
ORDER BY annotations.created_at DESC, annotations.id;

-- name: ListTodayRereads :many
SELECT a.id, a.document_id, d.title AS document_title, a.task_id, t.title AS task_title,
       a.project_id, p.title AS project_title,
       left(a.exact, 300)::text AS quote, a.created_at
FROM annotations a
LEFT JOIN documents d ON d.id = a.document_id AND d.user_id = a.user_id
LEFT JOIN plan_tasks t ON t.id = a.task_id AND t.user_id = a.user_id
JOIN projects p ON p.id = a.project_id AND p.user_id = a.user_id
WHERE a.user_id = sqlc.arg(user_id) AND a.kind = 'reread' AND a.resolved_at IS NULL
  AND a.created_at < sqlc.arg(before)
ORDER BY a.created_at, a.id
LIMIT 10;

-- name: InsertDocQuestion :one
INSERT INTO doc_questions (user_id, project_id, document_id, mode, question, exact, prefix, suffix, start_offset, end_offset, target_lang, translation_lang)
SELECT d.user_id, d.project_id, d.id, sqlc.arg(mode), sqlc.narg(question), sqlc.narg(exact),
       sqlc.narg(prefix), sqlc.narg(suffix), sqlc.narg(start_offset), sqlc.narg(end_offset), sqlc.narg(target_lang), sqlc.narg(translation_lang)
FROM documents d WHERE d.id = sqlc.arg(source_id) AND d.user_id = sqlc.arg(user_id)
FOR KEY SHARE
RETURNING *;

-- name: InsertTaskQuestion :one
INSERT INTO doc_questions (user_id, project_id, task_id, mode, question, exact, prefix, suffix, start_offset, end_offset, target_lang)
SELECT t.user_id, p.project_id, t.id, sqlc.arg(mode), sqlc.narg(question), sqlc.narg(exact),
       sqlc.narg(prefix), sqlc.narg(suffix), sqlc.narg(start_offset), sqlc.narg(end_offset), sqlc.narg(target_lang)
FROM plan_tasks t
JOIN plans p ON p.id = t.plan_id AND p.user_id = t.user_id
WHERE t.id = sqlc.arg(source_id) AND t.user_id = sqlc.arg(user_id)
  AND t.kind = 'lesson' AND t.lesson_status = 'ready'
FOR SHARE OF t
RETURNING *;

-- name: ListDocQuestions :many
SELECT * FROM doc_questions WHERE document_id = sqlc.arg(document_id)::uuid AND user_id = sqlc.arg(user_id)
ORDER BY created_at DESC, id;

-- name: ListTaskQuestions :many
SELECT * FROM doc_questions WHERE task_id = sqlc.arg(task_id)::uuid AND user_id = sqlc.arg(user_id)
ORDER BY created_at DESC, id;

-- name: GetDocQuestion :one
SELECT * FROM doc_questions WHERE id = $1 AND user_id = $2;

-- name: DeleteDocQuestion :execrows
DELETE FROM doc_questions WHERE id = $1 AND user_id = $2;

-- name: StartDocQuestion :one
UPDATE doc_questions
SET attempt_at = GREATEST(clock_timestamp(), attempt_at + interval '1 microsecond')
WHERE id = $1 AND user_id = $2 AND created_at = $3 AND status = 'pending'
RETURNING *;

-- name: GetDocQuestionContext :one
SELECT d.title, COALESCE(dt.content, d.content)::text AS content, ''::text AS step_title,
       p.goal, lp.known_topics, a.result AS assessment_result
FROM documents d
JOIN projects p ON p.id = d.project_id AND p.user_id = d.user_id
LEFT JOIN learner_profiles lp ON lp.user_id = d.user_id
LEFT JOIN assessments a ON a.project_id = d.project_id AND a.user_id = d.user_id AND a.status = 'completed'
LEFT JOIN doc_translations dt ON dt.document_id = d.id AND dt.user_id = d.user_id
  AND dt.lang = sqlc.narg(translation_lang)::text AND dt.status = 'ready'
WHERE d.id = sqlc.arg(id) AND d.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(translation_lang)::text IS NULL OR dt.content IS NOT NULL);

-- name: GetTaskQuestionContext :one
SELECT t.title, COALESCE(t.lesson_content, '')::text AS content, s.title AS step_title,
       p.goal, lp.known_topics, a.result AS assessment_result
FROM plan_tasks t
JOIN plan_steps s ON s.id = t.step_id AND s.user_id = t.user_id
JOIN plans pl ON pl.id = t.plan_id AND pl.user_id = t.user_id
JOIN projects p ON p.id = pl.project_id AND p.user_id = t.user_id
LEFT JOIN learner_profiles lp ON lp.user_id = t.user_id
LEFT JOIN assessments a ON a.project_id = p.id AND a.user_id = t.user_id AND a.status = 'completed'
WHERE t.id = $1 AND t.user_id = $2
  AND t.kind = 'lesson' AND t.lesson_status = 'ready';

-- name: FinishDocQuestion :exec
UPDATE doc_questions SET status = sqlc.arg(status), answer = sqlc.narg(answer), error = sqlc.narg(error)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND status = 'pending'
  AND attempt_at = sqlc.arg(attempt_at);
