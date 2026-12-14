-- +goose Up
CREATE TABLE reader_settings (
    user_id    uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    settings   jsonb       NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE annotations (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id   uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    document_id  uuid NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    kind         text NOT NULL CHECK (kind IN ('highlight', 'note', 'weak', 'reread')),
    color        text,
    exact        text NOT NULL,
    prefix       text,
    suffix       text,
    start_offset bigint NOT NULL CHECK (start_offset >= 0),
    end_offset   bigint NOT NULL CHECK (end_offset > start_offset),
    body         text,
    resolved_at  timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX annotations_document_idx ON annotations (document_id, user_id, start_offset, created_at, id);
CREATE INDEX annotations_project_idx ON annotations (project_id, user_id, created_at DESC, id);
CREATE INDEX annotations_reread_idx ON annotations (user_id, created_at, id) WHERE kind = 'reread' AND resolved_at IS NULL;

CREATE TABLE doc_questions (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id   uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    document_id  uuid NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    mode         text NOT NULL CHECK (mode IN ('ask', 'explain', 'simplify', 'translate')),
    question     text,
    exact        text,
    prefix       text,
    suffix       text,
    start_offset bigint CHECK (start_offset >= 0),
    end_offset   bigint CHECK (end_offset > start_offset),
    target_lang  text,
    status       text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'ready', 'failed')),
    answer       text,
    error        text,
    created_at   timestamptz NOT NULL DEFAULT now(),
    attempt_at   timestamptz
);
CREATE INDEX doc_questions_document_idx ON doc_questions (document_id, user_id, created_at DESC, id);

ALTER TABLE plan_tasks ADD COLUMN note text, ADD COLUMN note_updated_at timestamptz;

-- +goose Down
ALTER TABLE plan_tasks DROP COLUMN note_updated_at, DROP COLUMN note;
DROP TABLE doc_questions;
DROP TABLE annotations;
DROP TABLE reader_settings;
