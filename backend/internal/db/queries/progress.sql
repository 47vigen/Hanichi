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

-- name: GetBadgeMetrics :one
WITH steps AS (
    SELECT s.plan_id, COALESCE(s.completed_at, CASE WHEN count(t.id) = count(t.done_at) THEN max(t.done_at) END) AS completed_at,
           COALESCE(sum(t.minutes), 0) AS minutes
    FROM plan_steps s
    LEFT JOIN plan_tasks t ON t.plan_id = s.plan_id AND t.step_id = s.id AND t.user_id = s.user_id
    WHERE s.user_id = sqlc.arg(user_id)
    GROUP BY s.id
), finished AS (
    SELECT greatest(1, ceil(extract(epoch FROM max(s.completed_at) - p.created_at) / 86400)) AS actual_days,
           ceil(sum(s.minutes) / p.initial_daily_goal_minutes) AS estimated_days
    FROM plans p JOIN steps s ON s.plan_id = p.id
    WHERE p.user_id = sqlc.arg(user_id) AND p.status = 'ready'
    GROUP BY p.id
    HAVING count(*) = count(s.completed_at)
), task_events AS (
    SELECT t.done_at AT TIME ZONE sqlc.arg(zone)::text AS local_time, p.project_id
    FROM plan_tasks t
    JOIN plans p ON p.id = t.plan_id AND p.user_id = t.user_id
    WHERE t.user_id = sqlc.arg(user_id) AND t.done_at IS NOT NULL
), study_days AS (
    SELECT a.local_date AS day, sum(a.active_seconds)::bigint AS seconds
    FROM activity_days a WHERE a.user_id = sqlc.arg(user_id)
    GROUP BY a.local_date
), streak_days AS (
    -- Same threshold as the streak on GET /progress.
    SELECT day FROM study_days WHERE seconds >= 300
    UNION
    SELECT local_time::date FROM task_events
), streak_runs AS (
    SELECT count(*) AS length
    FROM (SELECT day, row_number() OVER (ORDER BY day)::int AS n FROM streak_days) days
    GROUP BY day - n
), active_days AS (
    SELECT day FROM study_days
    UNION
    SELECT local_time::date FROM task_events
), activity_gaps AS (
    SELECT day - lag(day) OVER (ORDER BY day) AS gap FROM active_days
), projects_by_day AS (
    SELECT day, count(DISTINCT project_id) AS projects
    FROM (
        SELECT local_date AS day, project_id
        FROM activity_days WHERE user_id = sqlc.arg(user_id) AND project_id IS NOT NULL
        UNION ALL
        SELECT local_time::date, project_id FROM task_events
    ) activity
    GROUP BY day
), study_hours AS (
    SELECT extract(hour FROM local_time)::int AS hour FROM task_events
    UNION ALL
    SELECT extract(hour FROM event_time AT TIME ZONE sqlc.arg(zone)::text)::int
    FROM study_sessions s
    CROSS JOIN LATERAL (VALUES (s.started_at), (s.last_seen_at)) AS events(event_time)
    WHERE s.user_id = sqlc.arg(user_id) AND s.active_seconds > 0
)
SELECT
    (SELECT count(*) FROM steps WHERE completed_at IS NOT NULL)::bigint AS completed_steps,
    (SELECT count(*) FROM finished)::bigint AS finished_projects,
    EXISTS (SELECT 1 FROM finished WHERE estimated_days >= 2 AND actual_days < estimated_days) AS ahead_of_schedule,
    EXISTS (SELECT 1 FROM finished WHERE estimated_days >= 3 AND actual_days <= estimated_days * 0.7) AS speed_runner,
    EXISTS (SELECT 1 FROM finished WHERE estimated_days >= 2 AND abs(actual_days - estimated_days) <= 1) AS right_on_time,
    COALESCE((SELECT max(length) FROM streak_runs), 0)::bigint AS longest_streak,
    COALESCE((SELECT max(seconds) / 60 FROM study_days), 0)::bigint AS max_day_minutes,
    (SELECT count(*) FROM card_reviews WHERE card_reviews.user_id = sqlc.arg(user_id))::bigint AS total_reviews,
    (SELECT count(*) FROM quizzes WHERE quizzes.user_id = sqlc.arg(user_id) AND status = 'completed' AND score = 1)::bigint AS perfect_quizzes,
    (SELECT count(DISTINCT exercise_id) FROM code_submissions
     WHERE code_submissions.user_id = sqlc.arg(user_id) AND status = 'ready' AND score >= 0.7)::bigint AS passed_exercises,
    (SELECT count(*) FROM annotations WHERE annotations.user_id = sqlc.arg(user_id) AND kind IN ('highlight', 'note'))::bigint AS total_annotations,
    ((SELECT count(*) FROM step_feedback WHERE step_feedback.user_id = sqlc.arg(user_id))
     + (SELECT count(*) FROM step_feedback_history WHERE step_feedback_history.user_id = sqlc.arg(user_id)))::bigint AS total_feedback,
    EXISTS (SELECT 1 FROM study_hours WHERE hour BETWEEN 0 AND 3) AS night_owl,
    EXISTS (SELECT 1 FROM study_hours WHERE hour BETWEEN 5 AND 6) AS early_bird,
    EXISTS (SELECT 1 FROM study_days thu JOIN study_days fri ON fri.day = thu.day + 1
            WHERE extract(isodow FROM thu.day) = 4) AS weekend_warrior,
    EXISTS (SELECT 1 FROM activity_gaps WHERE gap >= 5) AS comeback_kid,
    COALESCE((SELECT max(projects) FROM projects_by_day), 0)::bigint AS max_projects_in_one_day,
    COALESCE((SELECT sum(seconds) FROM study_days), 0)::bigint AS total_active_seconds;

-- name: UnlockBadges :exec
INSERT INTO user_badges (user_id, badge_key)
SELECT sqlc.arg(user_id), unnest(sqlc.arg(badge_keys)::text[])
ON CONFLICT (user_id, badge_key) DO NOTHING;

-- name: ListUnlockedBadges :many
SELECT badge_key, unlocked_at, seen_at FROM user_badges WHERE user_id = $1
ORDER BY unlocked_at ASC, badge_key;

-- name: MarkBadgeSeen :execrows
UPDATE user_badges SET seen_at = COALESCE(seen_at, now()) WHERE user_id = $1 AND badge_key = $2;
