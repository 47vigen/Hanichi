-- +goose Up
CREATE TABLE plans (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid NOT NULL UNIQUE REFERENCES projects (id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status     text NOT NULL DEFAULT 'generating' CHECK (status IN ('generating', 'ready', 'failed')),
    error      text,
    overview   text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX plans_user_idx ON plans (user_id);

CREATE TABLE plan_steps (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id      uuid NOT NULL REFERENCES plans (id) ON DELETE CASCADE,
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    position     int  NOT NULL,
    title        text NOT NULL,
    summary      text NOT NULL,
    concept_ids  uuid[] NOT NULL DEFAULT '{}',
    completed_at timestamptz,
    UNIQUE (plan_id, position)
);
CREATE INDEX plan_steps_user_idx ON plan_steps (user_id);

CREATE TABLE plan_tasks (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    step_id           uuid NOT NULL REFERENCES plan_steps (id) ON DELETE CASCADE,
    plan_id           uuid NOT NULL REFERENCES plans (id) ON DELETE CASCADE,
    user_id           uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    position          int  NOT NULL,
    kind              text NOT NULL CHECK (kind IN ('read', 'lesson', 'exercise', 'recap')),
    title             text NOT NULL,
    minutes           int  NOT NULL CHECK (minutes BETWEEN 3 AND 90),
    document_id       uuid REFERENCES documents (id) ON DELETE SET NULL,
    focus             text,
    prompt            text,
    hint              text,
    solution          text,
    lesson_status     text NOT NULL DEFAULT 'none' CHECK (lesson_status IN ('none', 'generating', 'ready', 'failed')),
    lesson_content    text,
    lesson_error      text,
    done_at           timestamptz,
    lesson_updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (step_id, position)
);
CREATE INDEX plan_tasks_plan_idx ON plan_tasks (user_id, plan_id);
CREATE INDEX plan_tasks_activity_idx ON plan_tasks (user_id, plan_id, done_at DESC) WHERE done_at IS NOT NULL;
CREATE INDEX plan_tasks_document_idx ON plan_tasks (document_id) WHERE document_id IS NOT NULL;
CREATE INDEX sources_pending_project_idx ON sources (user_id, project_id) WHERE status IN ('queued', 'processing');

-- +goose Down
DROP INDEX sources_pending_project_idx;
DROP TABLE plan_tasks;
DROP TABLE plan_steps;
DROP TABLE plans;
