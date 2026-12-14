-- +goose Up
CREATE TABLE projects (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title           text        NOT NULL,
    goal            text        NOT NULL,
    status          text        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'assessing', 'planned', 'active', 'archived')),
    -- true until the user edits the title by hand; only then may the background job replace it.
    title_generated boolean     NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX projects_user_created_idx ON projects (user_id, created_at DESC);

-- file_path is relative to UPLOAD_DIR. raw_text holds pasted text until the source is deleted,
-- so a failed ingestion can be retried.
CREATE TABLE sources (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       text        NOT NULL CHECK (kind IN ('url', 'pdf', 'text')),
    title      text        NOT NULL,
    url        text,
    crawl      boolean     NOT NULL DEFAULT false,
    file_path  text,
    raw_text   text,
    status     text        NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'processing', 'ready', 'failed')),
    error      text,
    progress   text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sources_project_idx ON sources (project_id, created_at);
CREATE INDEX sources_user_idx ON sources (user_id);

-- position orders documents inside one source (crawl order, page range order).
CREATE TABLE documents (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id  uuid        NOT NULL REFERENCES sources (id) ON DELETE CASCADE,
    project_id uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id    uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title      text        NOT NULL,
    url        text,
    position   int         NOT NULL,
    content    text        NOT NULL,
    char_count int         NOT NULL,
    lang       text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX documents_project_idx ON documents (project_id, source_id, position);
CREATE INDEX documents_source_idx ON documents (source_id);

-- Chunks are what retrieval reads. tsv feeds full-text search now; embedding is filled by a later milestone.
CREATE TABLE chunks (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id  uuid        NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
    project_id   uuid        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    user_id      uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    ord          int         NOT NULL,
    heading_path text        NOT NULL DEFAULT '',
    content      text        NOT NULL,
    tsv          tsvector    GENERATED ALWAYS AS (to_tsvector('simple', heading_path || ' ' || content)) STORED,
    embedding    vector(1536),
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX chunks_tsv_idx ON chunks USING gin (tsv);
CREATE INDEX chunks_document_idx ON chunks (document_id, ord);
CREATE INDEX chunks_project_idx ON chunks (project_id);

-- +goose Down
DROP TABLE chunks;
DROP TABLE documents;
DROP TABLE sources;
DROP TABLE projects;
