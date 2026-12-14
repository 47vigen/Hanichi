-- +goose Up
CREATE TABLE doc_translations (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    document_id uuid NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    lang        text NOT NULL CHECK (lang IN ('fa', 'en')),
    status      text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'ready', 'failed')),
    content     text,
    error       text,
    progress    integer NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100),
    attempt_at  timestamptz,
    created_at  timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at  timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (user_id, document_id, lang)
);
CREATE INDEX doc_translations_document_idx ON doc_translations (document_id);

-- +goose Down
DROP TABLE doc_translations;
