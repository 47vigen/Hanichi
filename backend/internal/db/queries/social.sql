-- name: GetMyPublicProfile :one
SELECT handle, name, avatar_key, bio, profile_shared, show_badges, show_streak,
       show_heatmap, show_projects, featured_badges
FROM users WHERE id = sqlc.arg(user_id);

-- name: UpdateMyPublicProfile :one
UPDATE users
SET handle = sqlc.narg(handle),
    name = sqlc.arg(display_name),
    avatar_key = sqlc.narg(avatar_key),
    bio = sqlc.arg(bio),
    profile_shared = sqlc.arg(profile_shared),
    show_badges = sqlc.arg(show_badges),
    show_streak = sqlc.arg(show_streak),
    show_heatmap = sqlc.arg(show_heatmap),
    show_projects = sqlc.arg(show_projects),
    featured_badges = sqlc.arg(featured_badges)::text[]
WHERE id = sqlc.arg(user_id)
RETURNING handle, name, avatar_key, bio, profile_shared, show_badges, show_streak,
          show_heatmap, show_projects, featured_badges;

-- name: GetSharedProfileByHandle :one
-- Resolve the owner from the public handle before querying any shared sections.
SELECT id AS user_id, handle, name, avatar_key, bio, created_at,
       show_badges, show_streak, show_heatmap, show_projects, featured_badges
FROM users
WHERE handle IS NOT NULL AND lower(handle) = lower(sqlc.arg(handle)::text) AND profile_shared;

-- name: ListPublicProjects :many
WITH steps AS (
    SELECT st.plan_id,
           COALESCE(st.completed_at,
                    CASE WHEN count(t.done_at) = count(t.id) THEN max(t.done_at) END) AS completed_at
    FROM plan_steps st
    LEFT JOIN plan_tasks t ON t.step_id = st.id AND t.plan_id = st.plan_id AND t.user_id = st.user_id
    WHERE st.user_id = sqlc.arg(user_id)
    GROUP BY st.id
), totals AS (
    SELECT plan_id, count(*) AS total_steps, count(completed_at) AS completed_steps,
           CASE WHEN count(*) = count(completed_at) THEN max(completed_at) END AS completed_at
    FROM steps GROUP BY plan_id
)
SELECT pr.title, COALESCE(t.completed_steps, 0)::bigint AS completed_steps,
       COALESCE(t.total_steps, 0)::bigint AS total_steps,
       COALESCE(t.completed_at, 'epoch'::timestamptz)::timestamptz AS completed_at
FROM projects pr
LEFT JOIN plans p ON p.project_id = pr.id AND p.user_id = pr.user_id AND p.status = 'ready'
LEFT JOIN totals t ON t.plan_id = p.id
WHERE pr.user_id = sqlc.arg(user_id) AND pr.status <> 'archived'
ORDER BY pr.created_at DESC, pr.id;
