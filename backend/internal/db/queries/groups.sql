-- name: ExploreGroups :many
SELECT sqlc.embed(teams), COALESCE(member.role, '')::text AS my_role,
       pending.id AS my_request_id, COALESCE(mine.stars, 0)::int AS my_stars,
       members.total::int AS member_count,
       (SELECT count(*) FROM team_projects WHERE team_id = teams.id)::int AS project_count,
       ratings.total::int AS rating_count, COALESCE(ratings.average, 0)::real AS rating_avg,
       COALESCE(owner.handle::text, '')::text AS owner_handle, owner.name AS owner_name, owner.avatar_key AS owner_avatar_key
FROM teams
LEFT JOIN team_members member ON member.team_id = teams.id AND member.user_id = sqlc.arg(user_id)
LEFT JOIN team_join_requests pending ON pending.team_id = teams.id AND pending.user_id = sqlc.arg(user_id) AND pending.status = 'pending'
LEFT JOIN team_ratings mine ON mine.team_id = teams.id AND mine.user_id = sqlc.arg(user_id)
LEFT JOIN LATERAL (
    SELECT m.user_id
    FROM team_members m
    WHERE m.team_id = teams.id AND m.role = 'owner'
    ORDER BY m.joined_at, m.user_id LIMIT 1
) designated_owner ON true
LEFT JOIN users owner ON owner.id = designated_owner.user_id AND owner.profile_shared AND owner.handle IS NOT NULL
CROSS JOIN LATERAL (
    SELECT count(*) AS total FROM team_members WHERE team_id = teams.id
) members
CROSS JOIN LATERAL (
    SELECT count(*) AS total, avg(stars) AS average, COALESCE(sum(stars), 0) AS points
    FROM team_ratings WHERE team_id = teams.id
) ratings
WHERE (sqlc.narg(team_id)::uuid IS NULL OR teams.id = sqlc.narg(team_id))
  AND (sqlc.narg(category)::text IS NULL OR teams.category = sqlc.narg(category))
  AND (sqlc.narg(access)::text IS NULL OR teams.access = sqlc.narg(access))
  AND CASE
    WHEN sqlc.arg(search)::text = '' THEN true
    WHEN left(sqlc.arg(search)::text, 1) = '@' THEN EXISTS (
        SELECT 1 FROM team_members m JOIN users u ON u.id = m.user_id
        WHERE m.team_id = teams.id AND m.role = 'owner' AND u.profile_shared
          AND lower(u.handle) = lower(substr(sqlc.arg(search)::text, 2))
    )
    WHEN EXISTS (SELECT 1 FROM teams exact WHERE exact.code = upper(sqlc.arg(search)::text))
        THEN teams.code = upper(sqlc.arg(search)::text)
    ELSE teams.name ILIKE sqlc.arg(pattern)::text
        OR (teams.access = 'public' AND teams.description ILIKE sqlc.arg(pattern)::text)
  END
ORDER BY CASE WHEN sqlc.arg(sort_order)::text = 'popular' THEN members.total END DESC,
         CASE WHEN sqlc.arg(sort_order)::text = 'rating' THEN (ratings.points + 10.5) / (ratings.total + 3) END DESC,
         CASE WHEN sqlc.arg(sort_order)::text = 'rating' THEN ratings.total END DESC,
         teams.created_at DESC, teams.id
LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::bigint;

-- name: ListGroupProjectPreviews :many
SELECT tp.team_id, tp.id, p.title,
       (SELECT count(*) FROM plan_steps WHERE plan_id = tp.source_plan_id)::int AS total_steps
FROM team_projects tp JOIN projects p ON p.id = tp.manager_project_id
WHERE tp.team_id = ANY(sqlc.arg(team_ids)::uuid[])
ORDER BY tp.created_at, tp.id;

-- name: ListGroupCategoryCounts :many
SELECT category, count(*)::int AS total FROM teams GROUP BY category;

-- name: GetGroupStats :one
SELECT count(*)::int AS rating_count, COALESCE(avg(stars), 0)::real AS rating_avg,
       (SELECT count(*) FROM team_join_requests req WHERE req.team_id = sqlc.arg(team_id) AND status = 'pending')::int AS pending_count
FROM team_ratings r WHERE r.team_id = sqlc.arg(team_id);

-- name: GetGroupAccess :one
SELECT t.access, COALESCE(m.role, '')::text AS role
FROM teams t LEFT JOIN team_members m ON m.team_id = t.id AND m.user_id = sqlc.arg(user_id)
WHERE t.id = sqlc.arg(team_id);

-- name: GetGroupProjectForClone :one
SELECT sqlc.embed(team_projects)
FROM team_projects JOIN projects p ON p.id = team_projects.manager_project_id
WHERE team_projects.team_id = $1 AND team_projects.id = $2
FOR NO KEY UPDATE OF p;

-- name: LockGroupActionQuota :exec
SELECT pg_advisory_xact_lock(hashtextextended('group-action:' || sqlc.arg(action)::text || ':' || sqlc.arg(user_key)::text, 0));

-- name: PruneGroupActionEvents :exec
DELETE FROM group_action_events
WHERE user_id = $1 AND action = $2 AND created_at <= statement_timestamp() - interval '24 hours';

-- name: CountGroupActionEvents :one
SELECT count(*) FROM group_action_events
WHERE user_id = $1 AND action = $2 AND created_at > statement_timestamp() - interval '24 hours';

-- name: InsertGroupActionEvent :exec
INSERT INTO group_action_events (user_id, action) VALUES ($1, $2);

-- name: UpsertGroupRating :exec
INSERT INTO team_ratings (team_id, user_id, stars, comment) VALUES ($1, $2, $3, $4)
ON CONFLICT (team_id, user_id) DO UPDATE SET stars = EXCLUDED.stars, comment = EXCLUDED.comment, updated_at = clock_timestamp();

-- name: DeleteGroupRating :exec
DELETE FROM team_ratings WHERE team_id = $1 AND user_id = $2;

-- name: ListGroupReviews :many
SELECT r.user_id, r.stars, r.comment, r.updated_at, u.name, u.avatar_key,
       COALESCE(CASE WHEN u.profile_shared THEN u.handle::text END, '')::text AS handle
FROM team_ratings r JOIN users u ON u.id = r.user_id
WHERE r.team_id = $1
ORDER BY r.updated_at DESC, r.user_id LIMIT 50;

-- name: HasPendingGroupRequest :one
SELECT EXISTS (SELECT 1 FROM team_join_requests WHERE team_id = $1 AND user_id = $2 AND status = 'pending');

-- name: InsertGroupJoinRequest :one
INSERT INTO team_join_requests (team_id, user_id, message)
VALUES ($1, $2, $3) RETURNING id;

-- name: GetGroupJoinRequest :one
SELECT * FROM team_join_requests WHERE team_id = $1 AND id = $2 FOR UPDATE;

-- name: DecideGroupJoinRequest :exec
UPDATE team_join_requests
SET status = $2, decided_by = $3, decided_at = clock_timestamp()
WHERE id = $1;

-- name: CancelGroupJoinRequest :execrows
UPDATE team_join_requests
SET status = 'cancelled', decided_by = user_id, decided_at = clock_timestamp()
WHERE id = $1 AND user_id = $2 AND status = 'pending';

-- name: GetGroupJoinRequestView :one
SELECT sqlc.embed(team_join_requests), t.name AS team_name, u.name AS user_name, u.avatar_key,
       COALESCE(u.handle::text, '')::text AS handle
FROM team_join_requests
JOIN teams t ON t.id = team_join_requests.team_id
JOIN users u ON u.id = team_join_requests.user_id
WHERE team_join_requests.id = $1;

-- name: ListPendingGroupJoinRequests :many
SELECT sqlc.embed(team_join_requests), t.name AS team_name, u.name AS user_name, u.avatar_key,
       COALESCE(u.handle::text, '')::text AS handle
FROM team_join_requests
JOIN teams t ON t.id = team_join_requests.team_id
JOIN users u ON u.id = team_join_requests.user_id
WHERE team_join_requests.team_id = $1 AND team_join_requests.status = 'pending'
ORDER BY team_join_requests.created_at, team_join_requests.id;

-- name: ListUserGroupJoinRequests :many
SELECT sqlc.embed(team_join_requests), t.name AS team_name, u.name AS user_name, u.avatar_key,
       COALESCE(u.handle::text, '')::text AS handle
FROM team_join_requests
JOIN teams t ON t.id = team_join_requests.team_id
JOIN users u ON u.id = team_join_requests.user_id
WHERE team_join_requests.user_id = $1
ORDER BY team_join_requests.created_at DESC, team_join_requests.id DESC;
