-- +goose Up
CREATE TABLE user_mcp_settings (
    user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    mode text NOT NULL CHECK (mode IN ('auto', 'server', 'agent'))
);

CREATE TABLE mcp_tokens (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name text NOT NULL,
    prefix text NOT NULL,
    secret_hash bytea NOT NULL UNIQUE CHECK (octet_length(secret_hash) = 32),
    scopes text[] NOT NULL CHECK (
        cardinality(scopes) BETWEEN 1 AND 3 AND scopes <@ ARRAY['read', 'write', 'generate']
    ),
    created_at timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    rate_minute timestamptz,
    rate_count int NOT NULL DEFAULT 0
);
CREATE INDEX mcp_tokens_user_idx ON mcp_tokens (user_id, created_at DESC);

CREATE TABLE agent_jobs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    fingerprint bytea NOT NULL CHECK (octet_length(fingerprint) = 32),
    tier text NOT NULL CHECK (tier IN ('weak', 'medium', 'strong')),
    kind text NOT NULL,
    title text NOT NULL,
    subject_id uuid NOT NULL,
    project_id uuid REFERENCES projects (id) ON DELETE CASCADE,
    system_prompt text NOT NULL,
    user_content text NOT NULL,
    json_schema jsonb,
    max_tokens int NOT NULL,
    river_job_id bigint NOT NULL DEFAULT 0,
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'claimed', 'done', 'expired')),
    created_at timestamptz NOT NULL DEFAULT now(),
    requested_at timestamptz NOT NULL DEFAULT now(),
    claimed_at timestamptz,
    UNIQUE (user_id, tier, river_job_id, fingerprint)
);
CREATE INDEX agent_jobs_open_idx ON agent_jobs (user_id, created_at) WHERE status IN ('pending', 'claimed');
CREATE INDEX agent_jobs_subject_idx ON agent_jobs (user_id, subject_id, created_at);

CREATE TABLE agent_completions (
    job_id uuid PRIMARY KEY REFERENCES agent_jobs (id) ON DELETE CASCADE,
    output text NOT NULL,
    submitted_at timestamptz NOT NULL DEFAULT now(),
    consumed_at timestamptz
);

-- +goose Down
DROP TABLE agent_completions;
DROP TABLE agent_jobs;
DROP TABLE mcp_tokens;
DROP TABLE user_mcp_settings;
