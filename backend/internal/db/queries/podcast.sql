-- name: GetVoiceSetting :one
SELECT * FROM voice_settings WHERE user_id = $1;

-- name: LockVoiceSettingsUser :one
SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE;

-- name: UpsertVoiceSetting :one
INSERT INTO voice_settings (user_id, provider, host_voice, guest_voice, speed, model, base_url, api_key_ciphertext, key_version)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (user_id) DO UPDATE SET
    provider = excluded.provider, host_voice = excluded.host_voice, guest_voice = excluded.guest_voice,
    speed = excluded.speed, model = excluded.model, base_url = excluded.base_url,
    api_key_ciphertext = excluded.api_key_ciphertext, key_version = excluded.key_version
RETURNING *;

-- name: LockPodcastStep :one
SELECT id FROM plan_steps WHERE id = $1 AND user_id = $2 FOR NO KEY UPDATE;

-- name: GetPodcastStep :one
SELECT s.title, s.summary, p.project_id
FROM plan_steps s JOIN plans p ON p.id = s.plan_id AND p.user_id = s.user_id
WHERE s.id = $1 AND s.user_id = $2;

-- name: ListPodcastConcepts :many
SELECT c.title, left(c.summary, 600)::text AS summary
FROM plan_steps s
JOIN plans p ON p.id = s.plan_id AND p.user_id = s.user_id
JOIN assessments a ON a.project_id = p.project_id AND a.user_id = s.user_id
JOIN assessment_concepts c ON c.assessment_id = a.id AND c.user_id = s.user_id AND c.id = ANY(s.concept_ids)
WHERE s.id = $1 AND s.user_id = $2
ORDER BY c.position LIMIT 30;

-- name: ListPodcastTasks :many
SELECT title, COALESCE(CASE WHEN lesson_status = 'ready' THEN left(lesson_content, 7000) END, '')::text AS lesson
FROM plan_tasks
WHERE step_id = $1 AND user_id = $2
ORDER BY position LIMIT 30;

-- name: GetStepPodcast :one
SELECT * FROM step_podcasts WHERE step_id = $1 AND user_id = $2;

-- name: GetPodcast :one
SELECT * FROM step_podcasts WHERE id = $1 AND user_id = $2;

-- name: CreatePodcast :one
INSERT INTO step_podcasts (step_id, user_id) VALUES ($1, $2) RETURNING *;

-- name: DeletePodcast :exec
DELETE FROM step_podcasts WHERE id = $1 AND user_id = $2;

-- name: UpdatePodcastProgress :execrows
UPDATE step_podcasts SET progress = greatest(progress, sqlc.arg(progress)::int)
WHERE id = $1 AND user_id = $2 AND status = 'generating';

-- name: FinishPodcast :execrows
UPDATE step_podcasts SET status = 'ready', progress = 100, title = $3,
    transcript = $4, duration_sec = $5, audio_path = $6
WHERE id = $1 AND user_id = $2 AND status = 'generating';

-- name: FailPodcast :exec
UPDATE step_podcasts SET status = 'failed', error = $3
WHERE id = $1 AND user_id = $2 AND status = 'generating';
