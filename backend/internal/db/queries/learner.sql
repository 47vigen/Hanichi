-- name: LearnerPromptSummary :one
SELECT summary FROM learner_memories WHERE user_id = $1;

-- name: LearnerPromptItems :many
SELECT kind, text, pinned FROM learner_memory_items
WHERE user_id = sqlc.arg(user_id)
ORDER BY pinned DESC, stale ASC,
    (project_id IS NOT DISTINCT FROM sqlc.narg(project_id)::uuid) DESC,
    (project_id IS NULL) DESC, (source = 'user') DESC, updated_at DESC, id
LIMIT 100;

-- name: LearnerPromptCard :one
SELECT card FROM learner_cards WHERE user_id = $1;

-- name: RequestLearnerMemory :one
INSERT INTO learner_memories (user_id, status, attempt_id)
VALUES (sqlc.arg(user_id), 'updating', sqlc.arg(attempt_id))
ON CONFLICT (user_id) DO UPDATE
SET status = 'updating', attempt_id = excluded.attempt_id, requested_at = now(), error = NULL
WHERE learner_memories.status <> 'updating'
  AND (sqlc.arg(manual)::boolean OR learner_memories.requested_at <= now() - interval '6 hours')
RETURNING attempt_id;

-- name: LearnerStudyPattern :one
SELECT
    (SELECT COALESCE(sum(active_seconds), 0)::int / 60 FROM activity_days
     WHERE activity_days.user_id = sqlc.arg(user_id) AND local_date BETWEEN sqlc.arg(today)::date - 6 AND sqlc.arg(today)::date)::int AS minutes,
    (SELECT count(DISTINCT local_date) FROM activity_days
     WHERE activity_days.user_id = sqlc.arg(user_id) AND local_date BETWEEN sqlc.arg(today)::date - 6 AND sqlc.arg(today)::date)::int AS days,
    (SELECT COALESCE(round(avg(active_seconds) / 60), 0) FROM study_sessions
     WHERE study_sessions.user_id = sqlc.arg(user_id) AND last_seen_at >= sqlc.arg(since)::timestamptz AND active_seconds > 0)::int AS avg_minutes,
    ARRAY(SELECT extract(hour FROM started_at AT TIME ZONE 'Asia/Tehran')::int AS hour
          FROM study_sessions WHERE study_sessions.user_id = sqlc.arg(user_id) AND last_seen_at >= sqlc.arg(since)::timestamptz AND active_seconds > 0
          GROUP BY hour ORDER BY sum(active_seconds) DESC, hour LIMIT 3)::int[] AS hours;
