-- +goose Up
CREATE TABLE learner_memories (
    user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    status text NOT NULL CHECK (status IN ('updating', 'ready', 'failed')),
    version int NOT NULL DEFAULT 0,
    summary text,
    refreshed_at timestamptz,
    error text,
    attempt_id uuid NOT NULL,
    requested_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE learner_memory_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id uuid REFERENCES projects (id) ON DELETE CASCADE,
    concept_id uuid REFERENCES assessment_concepts (id) ON DELETE SET NULL,
    kind text NOT NULL CHECK (kind IN ('goal', 'habit', 'note', 'preference', 'strength', 'weakness')),
    text text NOT NULL CHECK (char_length(text) BETWEEN 1 AND 300),
    evidence text,
    source text NOT NULL CHECK (source IN ('ai', 'user')),
    pinned boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX learner_memory_items_user_idx ON learner_memory_items (user_id, pinned DESC, kind);

CREATE TABLE learner_forgotten_facts (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    fingerprint text NOT NULL,
    PRIMARY KEY (user_id, fingerprint)
);

CREATE TABLE reflections (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id uuid REFERENCES projects (id) ON DELETE CASCADE,
    local_date date NOT NULL,
    text text NOT NULL CHECK (char_length(text) BETWEEN 1 AND 1000),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (user_id, local_date, project_id)
);

CREATE TABLE plan_reviews (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    plan_id uuid NOT NULL,
    plan_created_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'generating' CHECK (status IN ('generating', 'ready', 'applied', 'dismissed', 'failed')),
    trigger text NOT NULL CHECK (trigger IN ('manual', 'weekly')),
    week_start date NOT NULL,
    summary text,
    insights text[],
    pace_minutes_per_day int,
    changes jsonb NOT NULL DEFAULT '[]',
    error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    decided_at timestamptz
);
CREATE UNIQUE INDEX plan_reviews_generating_idx ON plan_reviews (user_id, project_id) WHERE status = 'generating';
CREATE INDEX plan_reviews_recent_idx ON plan_reviews (user_id, project_id, created_at DESC);
CREATE INDEX plan_reviews_ready_idx ON plan_reviews (user_id, created_at DESC) WHERE status = 'ready';

CREATE TABLE task_example_sets (
    task_id uuid PRIMARY KEY REFERENCES plan_tasks (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status text NOT NULL CHECK (status IN ('generating', 'ready', 'failed')),
    attempt_id uuid NOT NULL,
    error text
);

CREATE TABLE task_examples (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    task_id uuid NOT NULL REFERENCES plan_tasks (id) ON DELETE CASCADE,
    concept_id uuid REFERENCES assessment_concepts (id) ON DELETE SET NULL,
    kind text NOT NULL CHECK (kind IN ('web', 'generated')),
    title text NOT NULL,
    summary text NOT NULL,
    url text,
    source_name text,
    body text,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((kind = 'web' AND url IS NOT NULL) OR (kind = 'generated' AND url IS NULL AND body IS NOT NULL))
);
CREATE INDEX task_examples_task_idx ON task_examples (user_id, task_id, created_at);

CREATE TABLE deleted_task_examples (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    task_id uuid NOT NULL,
    title text NOT NULL,
    url text,
    deleted_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX deleted_task_examples_user_idx ON deleted_task_examples (user_id, deleted_at DESC);

CREATE INDEX study_sessions_recent_end_idx ON study_sessions (last_seen_at, user_id) WHERE active_seconds > 0;
CREATE INDEX activity_days_recent_learner_idx ON activity_days (local_date, user_id);

-- +goose Down
DROP INDEX activity_days_recent_learner_idx, study_sessions_recent_end_idx;
DROP TABLE deleted_task_examples, task_examples, task_example_sets, plan_reviews,
    reflections, learner_forgotten_facts, learner_memory_items, learner_memories;
