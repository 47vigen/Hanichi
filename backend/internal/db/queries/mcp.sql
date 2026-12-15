-- name: GetMCPMode :one
SELECT COALESCE((SELECT mode FROM user_mcp_settings WHERE user_id = $1), 'auto')::text;

-- name: SetMCPMode :exec
INSERT INTO user_mcp_settings (user_id, mode) VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET mode = EXCLUDED.mode;

-- name: LockMCPTokenOwner :one
SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE;

-- name: CountMCPTokens :one
SELECT count(*) FROM mcp_tokens WHERE user_id = $1;

-- name: InsertMCPToken :one
INSERT INTO mcp_tokens (user_id, name, prefix, secret_hash, scopes)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, prefix, scopes, created_at, last_used_at;

-- name: ListMCPTokens :many
SELECT id, name, prefix, scopes, created_at, last_used_at
FROM mcp_tokens WHERE user_id = $1 ORDER BY created_at DESC, id;

-- name: RevokeMCPToken :execrows
DELETE FROM mcp_tokens WHERE id = $1 AND user_id = $2;

-- name: FindMCPToken :one
SELECT id, user_id, scopes FROM mcp_tokens WHERE secret_hash = $1;

-- name: TouchMCPToken :execrows
UPDATE mcp_tokens
SET last_used_at = now(), rate_minute = date_trunc('minute', now()),
    rate_count = CASE WHEN rate_minute = date_trunc('minute', now()) THEN rate_count + 1 ELSE 1 END
WHERE id = $1 AND (rate_minute IS DISTINCT FROM date_trunc('minute', now()) OR rate_count < 120);

-- name: LastMCPSeen :one
SELECT last_used_at FROM mcp_tokens WHERE user_id = $1 AND last_used_at IS NOT NULL
ORDER BY last_used_at DESC LIMIT 1;

-- name: ConsumeAgentCompletion :one
-- During a multi-call River job, earlier replies must be replayable when a later call parks it.
UPDATE agent_completions c SET consumed_at = COALESCE(c.consumed_at, now())
FROM agent_jobs j
WHERE c.job_id = j.id AND j.user_id = $1 AND j.tier = $2 AND j.river_job_id = $3
  AND j.fingerprint = $4 AND j.status = 'done'
RETURNING c.output;

-- name: UpsertAgentJob :one
INSERT INTO agent_jobs (user_id, tier, fingerprint, kind, title, subject_id, project_id, system_prompt, user_content, json_schema, max_tokens, river_job_id)
VALUES ($1, $2, $3, $4, $5, sqlc.arg(subject_id), NULLIF(sqlc.arg(project_id)::uuid, '00000000-0000-0000-0000-000000000000'::uuid),
        $6, $7, $8, $9, $10)
ON CONFLICT (user_id, tier, river_job_id, fingerprint) DO UPDATE
SET requested_at = now(),
    created_at = CASE WHEN agent_jobs.status = 'expired' THEN now() ELSE agent_jobs.created_at END,
    status = CASE WHEN agent_jobs.status = 'expired' THEN 'pending' ELSE agent_jobs.status END,
    claimed_at = CASE WHEN agent_jobs.status = 'expired' THEN NULL ELSE agent_jobs.claimed_at END
RETURNING id, created_at, status;

-- name: ExpireOtherAgentJobs :exec
UPDATE agent_jobs SET status = 'expired'
WHERE user_id = $1 AND river_job_id = $2 AND river_job_id <> 0 AND id <> $3
  AND status IN ('pending', 'claimed');

-- name: ExpireInactiveAgentJobs :exec
UPDATE agent_jobs SET status = 'expired'
WHERE user_id = $1 AND status IN ('pending', 'claimed')
  AND requested_at < now() - interval '1 day';

-- name: ListOpenAgentJobs :many
SELECT j.id, j.kind, j.title, j.created_at, j.claimed_at,
       COALESCE(j.project_id::text, '')::text AS project_id, p.title AS project_title
FROM agent_jobs j LEFT JOIN projects p ON p.id = j.project_id AND p.user_id = j.user_id
WHERE j.user_id = $1 AND j.status IN ('pending', 'claimed')
ORDER BY j.created_at, j.id;

-- name: CountOpenAgentJobs :one
SELECT count(*) FROM agent_jobs WHERE user_id = $1 AND status IN ('pending', 'claimed');

-- name: ClaimAgentJob :one
UPDATE agent_jobs SET status = 'claimed', claimed_at = COALESCE(claimed_at, now())
WHERE id = $1 AND user_id = $2 AND status IN ('pending', 'claimed')
RETURNING id, kind, title,
          COALESCE(project_id::text, '')::text AS project_id,
          COALESCE(subject_id::text, '')::text AS subject_id,
          system_prompt, user_content, json_schema, max_tokens;

-- name: LockAgentJob :one
SELECT status, kind,
       COALESCE(project_id::text, '')::text AS project_id,
       COALESCE(subject_id::text, '')::text AS subject_id,
       json_schema, river_job_id FROM agent_jobs
WHERE id = $1 AND user_id = $2 FOR UPDATE;

-- name: FinishAgentJob :exec
UPDATE agent_jobs SET status = 'done' WHERE id = $1 AND user_id = $2;

-- name: InsertAgentCompletion :exec
INSERT INTO agent_completions (job_id, output) VALUES ($1, $2);

-- name: ListMCPRunway :many
WITH step_state AS (
    SELECT s.plan_id, s.position,
           COALESCE(sum(t.minutes) FILTER (WHERE t.done_at IS NULL), 0) AS minutes,
           count(*) FILTER (WHERE t.done_at IS NULL AND t.kind = 'lesson'
               AND (t.lesson_status <> 'ready' OR NULLIF(btrim(t.lesson_content), '') IS NULL)) > 0 AS blocked
    FROM plan_steps s
    LEFT JOIN plan_tasks t ON t.step_id = s.id AND t.user_id = s.user_id
    WHERE s.user_id = $1 AND s.completed_at IS NULL
    GROUP BY s.plan_id, s.position
), runway AS (
    SELECT *, bool_or(blocked) OVER (PARTITION BY plan_id ORDER BY position) AS blocked_so_far
    FROM step_state
)
SELECT p.id AS plan_id, pr.id AS project_id, pr.title,
       COALESCE(sum(r.minutes) FILTER (WHERE NOT r.blocked_so_far), 0)::bigint AS ready_minutes
FROM projects pr
JOIN plans p ON p.project_id = pr.id AND p.user_id = pr.user_id AND p.status = 'ready'
LEFT JOIN runway r ON r.plan_id = p.id
WHERE pr.user_id = $1 AND pr.status IN ('planned', 'active')
GROUP BY p.id, pr.id, pr.title
ORDER BY pr.id;

-- name: ListMCPUpcomingTasks :many
-- Include the whole step at the end of the window, since a partially prepared
-- step does not contribute to runway.
WITH step_minutes AS (
    SELECT s.id, s.position, sum(t.minutes) AS minutes
    FROM plan_steps s
    JOIN plan_tasks t ON t.step_id = s.id AND t.user_id = s.user_id
    WHERE s.plan_id = sqlc.arg(plan_id) AND s.user_id = sqlc.arg(user_id)
      AND s.completed_at IS NULL AND t.done_at IS NULL
    GROUP BY s.id, s.position
), upcoming AS (
    SELECT id, position, COALESCE(sum(minutes) OVER (
        ORDER BY position ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING
    ), 0)::bigint AS preceding_minutes
    FROM step_minutes
)
SELECT t.id, t.kind
FROM upcoming u JOIN plan_tasks t ON t.step_id = u.id AND t.user_id = sqlc.arg(user_id)
WHERE t.done_at IS NULL AND u.preceding_minutes < sqlc.arg(budget)::bigint
ORDER BY u.position, t.position;

-- name: LockMCPLessons :many
SELECT id, lesson_status FROM plan_tasks
WHERE user_id = $1 AND plan_id = $2 AND id = ANY(sqlc.arg(task_ids)::uuid[])
  AND kind = 'lesson' AND done_at IS NULL AND team_task_id IS NULL
ORDER BY id FOR UPDATE;

-- name: GetSubmittedAgentOutput :one
SELECT output FROM agent_completions WHERE job_id = $1;

-- name: HasActiveAgentGeneration :one
SELECT EXISTS (
    SELECT 1 FROM agent_jobs j LEFT JOIN agent_completions c ON c.job_id = j.id
    WHERE j.user_id = $1 AND j.subject_id = $2 AND j.kind = $3 AND j.created_at >= sqlc.arg(generation)::timestamptz
      AND (
        (j.status IN ('pending', 'claimed') AND j.requested_at >= now() - interval '1 day')
        OR (j.status = 'done' AND COALESCE(c.consumed_at, c.submitted_at) >= now() - interval '10 minutes')
      )
);

-- name: ConsumeFreshAgentCompletion :one
-- A worker whose prompt changed between runs (for example fresh web results) still
-- receives the reply submitted for the job it parked on: the oldest unconsumed reply of
-- the same River job, tier and kind.
WITH fresh AS (
  SELECT c.job_id FROM agent_completions c JOIN agent_jobs j ON j.id = c.job_id
  WHERE j.user_id = $1 AND j.tier = $2 AND j.river_job_id = $3 AND j.river_job_id <> 0
    AND j.kind = $4 AND j.status = 'done' AND c.consumed_at IS NULL
  ORDER BY c.submitted_at LIMIT 1
)
UPDATE agent_completions c SET consumed_at = now()
FROM fresh WHERE c.job_id = fresh.job_id
RETURNING c.output;

-- name: GetOpenAgentJobForRiverJob :one
-- Reuse the open job of a parked River job so an agent's claim is not expired by a re-run.
SELECT id, created_at, status FROM agent_jobs
WHERE user_id = $1 AND tier = $2 AND river_job_id = $3 AND river_job_id <> 0 AND kind = $4
  AND status IN ('pending', 'claimed')
ORDER BY created_at DESC LIMIT 1;
