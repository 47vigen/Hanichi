-- +goose Up
CREATE TABLE code_exercises (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id              uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id           uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    task_id              uuid REFERENCES plan_tasks (id) ON DELETE CASCADE,
    input                jsonb NOT NULL DEFAULT '{}',
    status               text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'ready', 'failed', 'not_applicable')),
    title                text,
    prompt               text,
    language             text CHECK (language IN ('javascript', 'typescript', 'python')),
    starter_code         text,
    tests                jsonb NOT NULL DEFAULT '[]',
    hints                jsonb NOT NULL DEFAULT '[]',
    solution             text,
    solution_revealed_at timestamptz,
    concept_key          text,
    concept_title        text,
    error                text,
    last_card_date       date,
    attempt_at           timestamptz NOT NULL DEFAULT clock_timestamp(),
    created_at           timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX code_exercises_task_idx ON code_exercises (task_id) WHERE task_id IS NOT NULL;
CREATE INDEX code_exercises_project_idx ON code_exercises (user_id, project_id, created_at DESC, id DESC);

CREATE TABLE code_submissions (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    exercise_id uuid NOT NULL REFERENCES code_exercises (id) ON DELETE CASCADE,
    code        text NOT NULL,
    language    text NOT NULL CHECK (language IN ('javascript', 'typescript', 'python')),
    run         jsonb NOT NULL,
    status      text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'ready', 'failed')),
    score       double precision CHECK (score BETWEEN 0 AND 1),
    review      text,
    error       text,
    attempt_at  timestamptz NOT NULL DEFAULT clock_timestamp(),
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX code_submissions_exercise_idx ON code_submissions (user_id, exercise_id, created_at DESC, id DESC);
CREATE INDEX code_submissions_exercise_fk_idx ON code_submissions (exercise_id);

-- +goose Down
DROP TABLE code_submissions;
DROP TABLE code_exercises;
