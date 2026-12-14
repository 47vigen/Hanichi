-- +goose Up
-- One level test per project: starting again deletes the old one and creates a new row.
-- result holds the AssessmentResult JSON once the status is completed.
CREATE TABLE assessments (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id   uuid        NOT NULL UNIQUE REFERENCES projects (id) ON DELETE CASCADE,
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status       text        NOT NULL CHECK (status IN ('mapping', 'self_check', 'questioning', 'answering', 'grading', 'completed', 'failed')),
    failed_stage text        CHECK (failed_stage IN ('mapping', 'questioning', 'grading')),
    error        text,
    result       jsonb,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'failed') = (failed_stage IS NOT NULL))
);
CREATE INDEX assessments_user_idx ON assessments (user_id);

-- position is the suggested learning order (1-based). prerequisite_ids reference other
-- concepts of the same assessment (validated by the application, acyclic).
CREATE TABLE assessment_concepts (
    id               uuid   PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id    uuid   NOT NULL REFERENCES assessments (id) ON DELETE CASCADE,
    user_id          uuid   NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    position         int    NOT NULL,
    title            text   NOT NULL,
    summary          text   NOT NULL,
    analogy          text,
    prerequisite_ids uuid[] NOT NULL DEFAULT '{}',
    self_rating      text   CHECK (self_rating IN ('know', 'some', 'none')),
    mastery          text   CHECK (mastery IN ('none', 'weak', 'partial', 'solid')),
    mastery_note     text,
    UNIQUE (assessment_id, position)
);
CREATE INDEX assessment_concepts_user_idx ON assessment_concepts (user_id);

-- correct_index and rubric are grading secrets: the API shows them only after completion
-- (correct_index as correctChoiceIndex, never the rubric).
CREATE TABLE assessment_questions (
    id            uuid             PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id uuid             NOT NULL REFERENCES assessments (id) ON DELETE CASCADE,
    concept_id    uuid             NOT NULL REFERENCES assessment_concepts (id) ON DELETE CASCADE,
    user_id       uuid             NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    position      int              NOT NULL,
    kind          text             NOT NULL CHECK (kind IN ('single_choice', 'short_text')),
    prompt        text             NOT NULL,
    options       text[]           NOT NULL DEFAULT '{}',
    correct_index int,
    rubric        text,
    answer        jsonb,
    score         double precision CHECK (score BETWEEN 0 AND 1),
    feedback      text,
    UNIQUE (assessment_id, position),
    CHECK (kind <> 'single_choice' OR (cardinality(options) BETWEEN 2 AND 5 AND correct_index BETWEEN 0 AND cardinality(options) - 1))
);
CREATE INDEX assessment_questions_user_idx ON assessment_questions (user_id);
CREATE INDEX assessment_questions_concept_idx ON assessment_questions (concept_id);

-- +goose Down
DROP TABLE assessment_questions;
DROP TABLE assessment_concepts;
DROP TABLE assessments;
