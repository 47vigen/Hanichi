-- +goose Up
CREATE TABLE card_batches (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    input      jsonb NOT NULL,
    status     text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'ready', 'failed')),
    error      text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX card_batches_project_idx ON card_batches (user_id, project_id);

CREATE TABLE cards (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id     uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    batch_id       uuid REFERENCES card_batches (id) ON DELETE SET NULL,
    kind           text NOT NULL CHECK (kind IN ('basic', 'cloze')),
    front          text NOT NULL,
    back           text NOT NULL DEFAULT '',
    source         text NOT NULL CHECK (source IN ('manual', 'annotation', 'lesson', 'document', 'concept', 'quiz')),
    annotation_id  uuid REFERENCES annotations (id) ON DELETE SET NULL,
    document_id    uuid REFERENCES documents (id) ON DELETE SET NULL,
    task_id        uuid REFERENCES plan_tasks (id) ON DELETE SET NULL,
    concept_key    text,
    concept_title  text,
    state          text NOT NULL DEFAULT 'new' CHECK (state IN ('new', 'learning', 'review', 'relearning')),
    due            timestamptz NOT NULL DEFAULT now(),
    stability      double precision NOT NULL DEFAULT 0,
    difficulty     double precision NOT NULL DEFAULT 0,
    elapsed_days   int NOT NULL DEFAULT 0,
    scheduled_days int NOT NULL DEFAULT 0,
    reps           int NOT NULL DEFAULT 0,
    lapses         int NOT NULL DEFAULT 0,
    last_review    timestamptz,
    suspended      boolean NOT NULL DEFAULT false,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX cards_project_idx ON cards (user_id, project_id, created_at DESC, id);
CREATE INDEX cards_due_idx ON cards (user_id, due, id) WHERE NOT suspended AND state <> 'new';
CREATE INDEX cards_new_idx ON cards (user_id, created_at, id) WHERE NOT suspended AND state = 'new';
CREATE INDEX cards_batch_idx ON cards (user_id, batch_id) WHERE batch_id IS NOT NULL;
CREATE INDEX cards_annotation_idx ON cards (annotation_id) WHERE annotation_id IS NOT NULL;
CREATE INDEX cards_document_idx ON cards (document_id) WHERE document_id IS NOT NULL;
CREATE INDEX cards_task_idx ON cards (task_id) WHERE task_id IS NOT NULL;

CREATE TABLE card_reviews (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    card_id     uuid NOT NULL REFERENCES cards (id) ON DELETE CASCADE,
    rating      text NOT NULL CHECK (rating IN ('again', 'hard', 'good', 'easy')),
    prior_state text NOT NULL CHECK (prior_state IN ('new', 'learning', 'review', 'relearning')),
    due         timestamptz NOT NULL,
    reviewed_at timestamptz NOT NULL,
    duration_ms int CHECK (duration_ms BETWEEN 0 AND 3600000)
);
CREATE INDEX card_reviews_day_idx ON card_reviews (user_id, reviewed_at);
CREATE INDEX card_reviews_card_idx ON card_reviews (card_id);

CREATE TABLE quizzes (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id    uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    local_date    date NOT NULL,
    generation_id uuid NOT NULL DEFAULT gen_random_uuid(),
    status        text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'ready', 'failed', 'completed')),
    error         text,
    score         double precision CHECK (score BETWEEN 0 AND 1),
    summary       text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    completed_at  timestamptz,
    UNIQUE (user_id, project_id, local_date)
);
CREATE INDEX quizzes_project_idx ON quizzes (project_id);

CREATE TABLE quiz_items (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id              uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    quiz_id              uuid NOT NULL REFERENCES quizzes (id) ON DELETE CASCADE,
    position             int NOT NULL CHECK (position BETWEEN 1 AND 10),
    kind                 text NOT NULL CHECK (kind IN ('choice', 'cloze', 'short')),
    prompt               text NOT NULL,
    choices              text[] NOT NULL DEFAULT '{}',
    correct_choice_index int,
    answers              text[] NOT NULL DEFAULT '{}',
    accepted_variants    jsonb NOT NULL DEFAULT '[]',
    model_answer         text,
    rubric               text,
    explanation          text,
    concept_key          text,
    concept_title        text,
    from_weak_mark       boolean NOT NULL DEFAULT false,
    grading_status       text NOT NULL DEFAULT 'unanswered' CHECK (grading_status IN ('unanswered', 'pending', 'graded', 'failed')),
    answer_choice_index  int,
    answer_text          text,
    correct              boolean,
    score                double precision CHECK (score BETWEEN 0 AND 1),
    feedback             text,
    UNIQUE (quiz_id, position),
    CHECK (kind <> 'choice' OR (cardinality(choices) >= 2 AND correct_choice_index IS NOT NULL
        AND correct_choice_index BETWEEN 0 AND cardinality(choices) - 1)),
    CHECK (kind <> 'cloze' OR cardinality(answers) > 0),
    CHECK (kind <> 'short' OR (model_answer IS NOT NULL AND rubric IS NOT NULL))
);
CREATE INDEX quiz_items_user_idx ON quiz_items (user_id);

-- +goose Down
DROP TABLE quiz_items;
DROP TABLE quizzes;
DROP TABLE card_reviews;
DROP TABLE cards;
DROP TABLE card_batches;
