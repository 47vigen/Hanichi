-- +goose Up
-- Learner card: five short fields, each {"value": "...", "source": "ai|user"}; a missing key means unset.
CREATE TABLE learner_cards (
    user_id    uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    card       jsonb NOT NULL DEFAULT '{}',
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE learner_memories ADD COLUMN consolidated_at timestamptz;
ALTER TABLE learner_memory_items ADD COLUMN stale boolean NOT NULL DEFAULT false;

CREATE TABLE memory_questions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    question    text NOT NULL CHECK (char_length(question) BETWEEN 3 AND 300),
    status      text NOT NULL DEFAULT 'updating' CHECK (status IN ('updating', 'ready', 'failed')),
    answer      text,
    evidence    jsonb NOT NULL DEFAULT '[]',
    error       text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    answered_at timestamptz
);
CREATE INDEX memory_questions_user_idx ON memory_questions (user_id, created_at DESC, id DESC);

-- Cached AI advice for the managers of a team project, written from aggregates only.
CREATE TABLE team_project_insights (
    team_project_id uuid PRIMARY KEY REFERENCES team_projects (id) ON DELETE CASCADE,
    status          text NOT NULL DEFAULT 'ready' CHECK (status IN ('updating', 'ready', 'failed')),
    summary         text,
    generated_at    timestamptz,
    error           text,
    attempt_id      uuid NOT NULL DEFAULT gen_random_uuid(),
    requested_by    uuid REFERENCES users (id) ON DELETE SET NULL,
    requested_at    timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE team_project_insights, memory_questions, learner_cards;
ALTER TABLE learner_memory_items DROP COLUMN stale;
ALTER TABLE learner_memories DROP COLUMN consolidated_at;
