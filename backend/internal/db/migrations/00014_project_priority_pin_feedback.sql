-- +goose Up
ALTER TABLE projects ADD COLUMN pinned_at timestamptz;
ALTER TABLE projects ADD COLUMN urgency text NOT NULL DEFAULT 'normal' CHECK (urgency IN ('low', 'normal', 'high'));
ALTER TABLE projects ADD COLUMN importance text NOT NULL DEFAULT 'normal' CHECK (importance IN ('low', 'normal', 'high'));
CREATE INDEX projects_user_pinned_idx ON projects (user_id, pinned_at DESC NULLS LAST, created_at DESC);

CREATE TABLE step_feedback (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    step_id    uuid NOT NULL REFERENCES plan_steps (id) ON DELETE CASCADE,
    rating     int NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment    text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, step_id)
);
CREATE INDEX step_feedback_user_recent_idx ON step_feedback (user_id, updated_at DESC);
CREATE INDEX step_feedback_project_recent_idx ON step_feedback (project_id, updated_at DESC);

-- Rebuilding a plan replaces its steps. Keep their feedback and titles for future generation.
CREATE TABLE step_feedback_history (
    id         uuid PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    step_title text NOT NULL,
    rating     int NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment    text NOT NULL,
    updated_at timestamptz NOT NULL
);
CREATE INDEX step_feedback_history_user_recent_idx ON step_feedback_history (user_id, updated_at DESC);
CREATE INDEX step_feedback_history_project_recent_idx ON step_feedback_history (project_id, updated_at DESC);

-- +goose Down
DROP TABLE step_feedback_history;
DROP TABLE step_feedback;
DROP INDEX projects_user_pinned_idx;
ALTER TABLE projects DROP COLUMN importance, DROP COLUMN urgency, DROP COLUMN pinned_at;
