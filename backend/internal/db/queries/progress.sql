-- name: LockHeartbeatUser :one
SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE;

-- name: GetHeartbeatReferences :one
SELECT
    COALESCE((SELECT project_id::text FROM documents
              WHERE documents.id = sqlc.narg(document_id)::uuid AND documents.user_id = sqlc.arg(user_id)), '')::text AS document_project,
    COALESCE((SELECT p.project_id::text FROM plan_tasks t
              JOIN plans p ON p.id = t.plan_id AND p.user_id = t.user_id
              WHERE t.id = sqlc.narg(task_id)::uuid AND t.user_id = sqlc.arg(user_id)), '')::text AS task_project;

-- name: LockHeartbeatProject :one
SELECT id FROM projects WHERE id = $1 AND user_id = $2 FOR KEY SHARE;

-- name: GetHeartbeatState :one
SELECT h.last_seen_at, h.minute_seconds, h.session_id,
       COALESCE(s.project_id::text, '')::text AS session_project
FROM heartbeat_state h
LEFT JOIN study_sessions s ON s.id = h.session_id AND s.user_id = h.user_id
WHERE h.user_id = $1;

-- name: RecordHeartbeat :exec
WITH session AS (
    INSERT INTO study_sessions (id, user_id, project_id, kind, started_at, last_seen_at, active_seconds)
    VALUES (sqlc.arg(session_id), sqlc.arg(user_id), sqlc.narg(project_id), sqlc.arg(kind),
            sqlc.arg(seen_at), sqlc.arg(seen_at), sqlc.arg(credited_seconds))
    ON CONFLICT (id) DO UPDATE
    SET last_seen_at = EXCLUDED.last_seen_at,
        active_seconds = study_sessions.active_seconds + EXCLUDED.active_seconds
    WHERE study_sessions.user_id = EXCLUDED.user_id
    RETURNING id
), state AS (
    INSERT INTO heartbeat_state (user_id, session_id, last_seen_at, minute_seconds)
    SELECT sqlc.arg(user_id), id, sqlc.arg(seen_at), sqlc.arg(minute_seconds)
    FROM session
    ON CONFLICT (user_id) DO UPDATE
    SET session_id = EXCLUDED.session_id,
        last_seen_at = EXCLUDED.last_seen_at,
        minute_seconds = EXCLUDED.minute_seconds
    RETURNING user_id
)
INSERT INTO activity_days (user_id, local_date, project_id, active_seconds)
SELECT user_id, sqlc.arg(local_date), sqlc.narg(project_id), sqlc.arg(credited_seconds)
FROM state WHERE sqlc.arg(credited_seconds) > 0
ON CONFLICT (user_id, local_date, project_id) DO UPDATE
SET active_seconds = activity_days.active_seconds + EXCLUDED.active_seconds;

-- name: ListProgressDays :many
SELECT day::date AS day, sum(active_seconds)::bigint AS active_seconds,
       sum(tasks_done)::bigint AS tasks_done, sum(reviews)::bigint AS reviews, sum(quiz_items)::bigint AS quiz_items
FROM (
    SELECT a.local_date AS day, sum(a.active_seconds) AS active_seconds,
           0::bigint AS tasks_done, 0::bigint AS reviews, 0::bigint AS quiz_items
    FROM activity_days a
    WHERE a.user_id = sqlc.arg(user_id) AND a.local_date <= sqlc.arg(through_date)::date
      AND (sqlc.narg(project_id)::uuid IS NULL OR a.project_id = sqlc.narg(project_id))
    GROUP BY 1
    UNION ALL
    SELECT (t.done_at AT TIME ZONE sqlc.arg(zone)::text)::date, 0, count(*), 0, 0
    FROM plan_tasks t
    JOIN plans p ON p.id = t.plan_id AND p.user_id = t.user_id
    WHERE t.user_id = sqlc.arg(user_id) AND t.done_at < sqlc.arg(history_end)::timestamptz
      AND (sqlc.narg(project_id)::uuid IS NULL OR p.project_id = sqlc.narg(project_id))
    GROUP BY 1
    UNION ALL
    SELECT (r.reviewed_at AT TIME ZONE sqlc.arg(zone)::text)::date, 0, 0, count(*), 0
    FROM card_reviews r
    JOIN cards c ON c.id = r.card_id AND c.user_id = r.user_id
    WHERE r.user_id = sqlc.arg(user_id)
      AND r.reviewed_at >= sqlc.arg(range_start)::timestamptz AND r.reviewed_at < sqlc.arg(range_end)::timestamptz
      AND (sqlc.narg(project_id)::uuid IS NULL OR c.project_id = sqlc.narg(project_id))
    GROUP BY 1
    UNION ALL
    SELECT (i.answered_at AT TIME ZONE sqlc.arg(zone)::text)::date, 0, 0, 0, count(*)
    FROM quiz_items i
    JOIN quizzes q ON q.id = i.quiz_id AND q.user_id = i.user_id
    WHERE i.user_id = sqlc.arg(user_id)
      AND i.answered_at >= sqlc.arg(range_start)::timestamptz AND i.answered_at < sqlc.arg(range_end)::timestamptz
      AND (sqlc.narg(project_id)::uuid IS NULL OR q.project_id = sqlc.narg(project_id))
    GROUP BY 1
) activity
GROUP BY 1 ORDER BY 1;

-- name: ListProgressProjects :many
WITH selected AS (
    SELECT pr.id AS project_id, pr.title, pr.status, pr.created_at, p.id AS plan_id
    FROM projects pr
    LEFT JOIN plans p ON p.project_id = pr.id AND p.user_id = pr.user_id AND p.status = 'ready'
    WHERE pr.user_id = sqlc.arg(user_id)
      AND CASE WHEN sqlc.narg(project_id)::uuid IS NULL THEN pr.status <> 'archived'
               ELSE pr.id = sqlc.narg(project_id) END
), steps AS (
    SELECT st.plan_id, st.id,
           count(t.id) > 0 AND count(t.id) = count(t.done_at) AS completed,
           sum(t.minutes) FILTER (WHERE t.done_at IS NULL) AS remaining_minutes
    FROM selected
    JOIN plan_steps st ON st.plan_id = selected.plan_id AND st.user_id = sqlc.arg(user_id)
    LEFT JOIN plan_tasks t ON t.plan_id = st.plan_id AND t.step_id = st.id AND t.user_id = st.user_id
    GROUP BY st.plan_id, st.id
), plan_totals AS (
    SELECT plan_id, count(*) AS total_steps, count(*) FILTER (WHERE completed) AS completed_steps,
           sum(remaining_minutes) AS remaining_minutes
    FROM steps GROUP BY plan_id
), time_totals AS (
    SELECT a.project_id, sum(a.active_seconds) AS active_seconds
    FROM activity_days a JOIN selected ON selected.project_id = a.project_id
    WHERE a.user_id = sqlc.arg(user_id) AND a.local_date BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date
    GROUP BY a.project_id
)
SELECT s.project_id, s.title, s.status, (s.plan_id IS NOT NULL)::boolean AS ready,
       COALESCE(p.total_steps, 0)::bigint AS total_steps,
       COALESCE(p.completed_steps, 0)::bigint AS completed_steps,
       COALESCE(p.remaining_minutes, 0)::bigint AS remaining_minutes,
       COALESCE(t.active_seconds, 0)::bigint AS active_seconds
FROM selected s
LEFT JOIN plan_totals p ON p.plan_id = s.plan_id
LEFT JOIN time_totals t ON t.project_id = s.project_id
ORDER BY s.created_at DESC, s.project_id;
