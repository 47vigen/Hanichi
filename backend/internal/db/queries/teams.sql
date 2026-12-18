-- name: InsertTeam :one
INSERT INTO teams (name, description, category, access)
VALUES ($1, $2, $3, $4)
ON CONFLICT (code) DO NOTHING
RETURNING *;

-- name: ListUserTeams :many
SELECT sqlc.embed(teams), m.role,
       COALESCE((SELECT avg(stars) FROM team_ratings WHERE team_id = teams.id), 0)::real AS rating_avg,
       (SELECT count(*) FROM team_ratings WHERE team_id = teams.id)::int AS rating_count,
       (SELECT count(*) FROM team_join_requests WHERE team_id = teams.id AND status = 'pending')::int AS pending_count,
       (SELECT count(*) FROM team_members WHERE team_id = teams.id)::int AS member_count,
       (SELECT count(*) FROM team_projects WHERE team_id = teams.id)::int AS project_count
FROM team_members m JOIN teams ON teams.id = m.team_id
WHERE m.user_id = $1 ORDER BY teams.created_at, teams.id;

-- name: GetTeamMembership :one
SELECT sqlc.embed(teams), m.role
FROM teams JOIN team_members m ON m.team_id = teams.id
WHERE teams.id = $1 AND m.user_id = $2;

-- name: LockTeam :one
SELECT * FROM teams WHERE id = $1 FOR NO KEY UPDATE;

-- name: UpdateTeamSettings :exec
UPDATE teams SET name = COALESCE(sqlc.narg(name), name),
    visibility = COALESCE(sqlc.narg(visibility), visibility),
    category = COALESCE(sqlc.narg(category), category),
    access = COALESCE(sqlc.narg(access), access),
    description = CASE WHEN sqlc.arg(set_description)::boolean THEN sqlc.narg(description) ELSE description END
WHERE id = sqlc.arg(id);

-- name: DeleteTeam :exec
DELETE FROM teams WHERE id = $1;

-- name: InsertTeamMember :exec
INSERT INTO team_members (team_id, user_id, role) VALUES ($1, $2, $3);

-- name: GetTeamMember :one
SELECT * FROM team_members WHERE team_id = $1 AND user_id = $2;

-- name: ListTeamMembers :many
SELECT m.user_id, m.role, m.joined_at, u.name, u.email, u.avatar_key
FROM team_members m JOIN users u ON u.id = m.user_id
WHERE m.team_id = $1
ORDER BY CASE m.role WHEN 'owner' THEN 0 WHEN 'manager' THEN 1 ELSE 2 END, m.joined_at, m.user_id;

-- name: CountTeamOwners :one
SELECT count(*) FROM team_members WHERE team_id = $1 AND role = 'owner';

-- name: SetTeamMemberRole :exec
UPDATE team_members SET role = $3 WHERE team_id = $1 AND user_id = $2;

-- name: DeleteTeamMember :exec
DELETE FROM team_members WHERE team_id = $1 AND user_id = $2;

-- name: InsertTeamInvite :one
INSERT INTO team_invites (team_id, inviter_id, token_hash, role, label, expires_at)
VALUES ($1, $2, $3, $4, $5, clock_timestamp() + make_interval(days => sqlc.arg(days)::int))
RETURNING *;

-- name: ListTeamInvites :many
SELECT id, role, label, expires_at, used_at, created_at FROM team_invites WHERE team_id = $1
ORDER BY created_at DESC, id;

-- name: DeleteTeamInvite :execrows
DELETE FROM team_invites WHERE team_id = $1 AND id = $2;

-- name: DeleteOutstandingInvitesByInviter :exec
DELETE FROM team_invites
WHERE team_id = $1 AND inviter_id = sqlc.arg(inviter_id) AND used_at IS NULL;

-- name: PreviewTeamInvite :one
SELECT i.role, i.expires_at, t.name AS team_name, COALESCE(u.name, '')::text AS inviter_name,
       EXISTS (SELECT 1 FROM team_members WHERE team_id = t.id AND user_id = sqlc.arg(user_id)) AS already_member
FROM team_invites i JOIN teams t ON t.id = i.team_id LEFT JOIN users u ON u.id = i.inviter_id
WHERE i.token_hash = sqlc.arg(token_hash) AND i.used_at IS NULL AND i.expires_at > clock_timestamp();

-- name: FindInviteTeam :one
SELECT team_id FROM team_invites WHERE token_hash = $1;

-- name: RedeemableTeamInvite :one
SELECT id, role, (used_at IS NOT NULL)::boolean AS used, expires_at <= clock_timestamp() AS expired
FROM team_invites WHERE team_id = $1 AND token_hash = $2;

-- name: MarkTeamInviteUsed :exec
UPDATE team_invites SET used_at = clock_timestamp() WHERE id = $1;

-- name: InsertTeamProject :one
INSERT INTO team_projects (team_id, manager_project_id, source_plan_id, manager_id) VALUES ($1, $2, $3, $4)
ON CONFLICT (team_id, manager_project_id) DO NOTHING
RETURNING *;

-- name: ListTeamProjects :many
SELECT tp.id, tp.manager_project_id, tp.created_at, p.title,
       COALESCE(CASE WHEN tp.manager_id = sqlc.arg(user_id) THEN p.id ELSE c.project_id END::text, '')::text AS my_project_id,
       (SELECT count(*) FROM plan_steps s JOIN plans pl ON pl.id = s.plan_id WHERE pl.project_id = p.id)::int AS total_steps
FROM team_projects tp JOIN projects p ON p.id = tp.manager_project_id
LEFT JOIN team_project_copies c ON c.team_project_id = tp.id AND c.user_id = sqlc.arg(user_id)
WHERE tp.team_id = sqlc.arg(team_id) ORDER BY tp.created_at, tp.id;

-- name: DeleteTeamProject :execrows
DELETE FROM team_projects WHERE team_id = $1 AND id = $2;

-- name: GetTeamProgressProject :one
SELECT p.title FROM team_projects tp JOIN projects p ON p.id = tp.manager_project_id
WHERE tp.team_id = $1 AND tp.id = $2;

-- name: LockTeamSourceProjects :many
SELECT sqlc.embed(team_projects)
FROM team_projects JOIN projects p ON p.id = team_projects.manager_project_id
WHERE team_projects.team_id = $1 ORDER BY p.id FOR NO KEY UPDATE OF p;

-- name: InsertTeamProjectCopy :exec
INSERT INTO team_project_copies (team_project_id, team_id, user_id, project_id) VALUES ($1, $2, $3, $4);

-- name: CloneTeamProject :one
INSERT INTO projects (user_id, title, goal, status, title_generated, urgency, importance)
SELECT sqlc.arg(user_id), p.title, p.goal, 'planned', false, p.urgency, p.importance
FROM projects p WHERE p.id = sqlc.arg(source_project_id) RETURNING id;

-- name: CloneTeamSources :many
-- The copied source is a snapshot. Upload paths belong to the source owner's private store.
WITH source_map AS MATERIALIZED (
    SELECT s.*, gen_random_uuid() AS copy_id FROM sources s WHERE s.project_id = sqlc.arg(source_project_id)
), copied_sources AS (
    INSERT INTO sources (id, project_id, user_id, kind, role, title, url, crawl, raw_text, status, error, created_at)
    SELECT s.copy_id, sqlc.arg(project_id), sqlc.arg(user_id), s.kind, s.role, s.title, s.url, s.crawl, s.raw_text,
           CASE WHEN s.status = 'ready' THEN 'ready' ELSE 'failed' END,
           CASE WHEN s.status <> 'ready' THEN 'منبع هنگام اشتراک‌گذاری آماده نبود.' END, s.created_at
    FROM source_map s RETURNING id
), document_map AS MATERIALIZED (
    SELECT d.*, m.copy_id AS copy_source_id, gen_random_uuid() AS copy_id
    FROM documents d JOIN source_map m ON m.id = d.source_id JOIN copied_sources c ON c.id = m.copy_id
), copied_documents AS (
    INSERT INTO documents (id, source_id, project_id, user_id, title, url, position, content, char_count, lang, team_document_id)
    SELECT d.copy_id, d.copy_source_id, sqlc.arg(project_id), sqlc.arg(user_id),
           d.title, d.url, d.position, d.content, d.char_count, d.lang, CASE WHEN sqlc.arg(linked)::boolean THEN d.id END
    FROM document_map d
    RETURNING id, project_id, user_id
), copied_chunks AS (
    INSERT INTO chunks (document_id, project_id, user_id, ord, heading_path, content, embedding)
    SELECT d.id, d.project_id, d.user_id, c.ord, c.heading_path, c.content, c.embedding
    FROM copied_documents d JOIN document_map m ON m.copy_id = d.id JOIN chunks c ON c.document_id = m.id
)
SELECT m.id AS source_id, d.id AS copy_id FROM document_map m JOIN copied_documents d ON d.id = m.copy_id;

-- name: CloneTeamPlan :one
INSERT INTO plans (project_id, user_id, status, overview, scope_mode, plan_meta, initial_daily_goal_minutes)
SELECT sqlc.arg(project_id), sqlc.arg(user_id), 'ready', p.overview, p.scope_mode, p.plan_meta,
       COALESCE((SELECT daily_minutes FROM learner_profiles WHERE user_id = sqlc.arg(user_id)), 30)
FROM plans p WHERE p.id = sqlc.arg(source_plan_id) RETURNING id;

-- name: CloneTeamSteps :exec
-- Copy the concept map used by the plan. Personal ratings, answers and results stay with the author.
WITH original AS (
    SELECT a.id FROM assessments a
    JOIN plans p ON p.project_id = a.project_id
    WHERE p.id = sqlc.arg(source_plan_id)
    AND EXISTS (SELECT 1 FROM assessment_concepts c WHERE c.assessment_id = a.id)
), copied AS (
    INSERT INTO assessments (project_id, user_id, status)
    SELECT sqlc.arg(project_id), sqlc.arg(user_id), 'self_check' FROM original
    RETURNING id
), concept_map AS MATERIALIZED (
    SELECT c.*, gen_random_uuid() AS copy_id FROM assessment_concepts c JOIN original a ON a.id = c.assessment_id
), copied_concepts AS (
    INSERT INTO assessment_concepts (id, assessment_id, user_id, position, title, summary, analogy, prerequisite_ids, phase_index, phase_title, est_minutes, is_core)
    SELECT c.copy_id, copied.id, sqlc.arg(user_id), c.position, c.title, c.summary, c.analogy,
           ARRAY(SELECT p.copy_id FROM unnest(c.prerequisite_ids) WITH ORDINALITY AS prereq(id, ord)
                 JOIN concept_map p ON p.id = prereq.id ORDER BY prereq.ord),
           c.phase_index, c.phase_title, c.est_minutes, c.is_core
    FROM concept_map c CROSS JOIN copied RETURNING id
)
INSERT INTO plan_steps (plan_id, user_id, position, title, summary, concept_ids, phase_index, phase_title, team_step_id)
SELECT sqlc.arg(plan_id), sqlc.arg(user_id), s.position, s.title, s.summary,
       ARRAY(SELECT c.id FROM unnest(s.concept_ids) WITH ORDINALITY AS original(id, ord)
             JOIN concept_map m ON m.id = original.id JOIN copied_concepts c ON c.id = m.copy_id
             ORDER BY original.ord),
       s.phase_index, s.phase_title, CASE WHEN sqlc.arg(linked)::boolean THEN s.id END
FROM plan_steps s WHERE s.plan_id = sqlc.arg(source_plan_id);

-- name: CloneTeamTasks :exec
INSERT INTO plan_tasks (step_id, plan_id, user_id, position, kind, title, minutes, document_id, focus, prompt, hint, solution, team_task_id)
SELECT s.id, s.plan_id, s.user_id, t.position,
       CASE WHEN t.kind = 'read' AND d.id IS NULL THEN 'lesson' ELSE t.kind END,
       t.title, t.minutes, d.id, t.focus, t.prompt, t.hint, t.solution, CASE WHEN sqlc.arg(linked)::boolean THEN t.id END
FROM plan_steps s
JOIN plan_steps original ON original.plan_id = sqlc.arg(source_plan_id) AND original.position = s.position
JOIN plan_tasks t ON t.step_id = original.id
LEFT JOIN unnest(sqlc.arg(source_document_ids)::uuid[]) WITH ORDINALITY AS original_document(id, ord)
    ON original_document.id = t.document_id
LEFT JOIN unnest(sqlc.arg(copy_document_ids)::uuid[]) WITH ORDINALITY AS copied_document(id, ord)
    ON copied_document.ord = original_document.ord
LEFT JOIN documents d ON d.id = copied_document.id
WHERE s.plan_id = sqlc.arg(plan_id);

-- name: ListTeamProgress :many
SELECT c.user_id, c.project_id, u.name, u.avatar_key, m.role,
       COALESCE(activity.recent_seconds / 60, 0)::int AS active_minutes_7d,
       COALESCE(activity.total_seconds / 60, 0)::int AS active_minutes_total,
       quiz.answered, COALESCE(quiz.avg_score, -1)::real AS quiz_avg_score,
       cards.reviewed, COALESCE(cards.retention, -1)::real AS retention,
       exercises.passed, COALESCE(exercises.avg_score, -1)::real AS exercise_avg_score,
       COALESCE(GREATEST(sessions.latest, tasks.latest, quiz.latest, cards.latest, exercises.latest), 'epoch')::timestamptz AS last_active_at
FROM team_project_copies c
JOIN team_members m ON m.team_id = c.team_id AND m.user_id = c.user_id
JOIN users u ON u.id = c.user_id
CROSS JOIN LATERAL (
    SELECT sum(active_seconds) AS total_seconds,
           sum(active_seconds) FILTER (WHERE local_date >= (now() AT TIME ZONE 'Asia/Tehran')::date - 6
               AND local_date <= (now() AT TIME ZONE 'Asia/Tehran')::date) AS recent_seconds
    FROM activity_days WHERE user_id = c.user_id AND project_id = c.project_id
) activity
CROSS JOIN LATERAL (
    SELECT max(last_seen_at) AS latest FROM study_sessions
    WHERE user_id = c.user_id AND project_id = c.project_id
) sessions
CROSS JOIN LATERAL (
    SELECT max(t.done_at) AS latest FROM plan_tasks t JOIN plans p ON p.id = t.plan_id
    WHERE t.user_id = c.user_id AND p.project_id = c.project_id
) tasks
CROSS JOIN LATERAL (
    SELECT count(i.answered_at)::int AS answered, avg(i.score)::real AS avg_score, max(i.answered_at) AS latest
    FROM quizzes q JOIN quiz_items i ON i.quiz_id = q.id AND i.user_id = q.user_id
    WHERE q.user_id = c.user_id AND q.project_id = c.project_id
) quiz
CROSS JOIN LATERAL (
    SELECT count(*)::int AS reviewed, avg((r.rating IN ('good', 'easy'))::int)::real AS retention, max(r.reviewed_at) AS latest
    FROM cards ca JOIN card_reviews r ON r.card_id = ca.id AND r.user_id = ca.user_id
    WHERE ca.user_id = c.user_id AND ca.project_id = c.project_id
) cards
CROSS JOIN LATERAL (
    SELECT count(DISTINCT e.id) FILTER (WHERE s.status = 'ready' AND s.score >= 0.7)::int AS passed,
           avg(s.score) FILTER (WHERE s.status = 'ready')::real AS avg_score, max(s.created_at) AS latest
    FROM code_exercises e JOIN code_submissions s ON s.exercise_id = e.id AND s.user_id = e.user_id
    WHERE e.user_id = c.user_id AND e.project_id = c.project_id
) exercises
WHERE c.team_project_id = sqlc.arg(team_project_id) AND (sqlc.arg(show_all)::boolean OR c.user_id = sqlc.arg(user_id))
ORDER BY m.joined_at, c.user_id;

-- name: ListTeamProgressSteps :many
SELECT p.project_id, s.id, s.position, s.title, s.completed_at,
       EXISTS (SELECT 1 FROM plan_tasks t WHERE t.step_id = s.id AND t.done_at IS NOT NULL) AS started
FROM plans p JOIN plan_steps s ON s.plan_id = p.id
WHERE p.project_id = ANY(sqlc.arg(project_ids)::uuid[]) ORDER BY p.project_id, s.position;
