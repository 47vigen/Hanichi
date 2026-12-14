-- +goose Up
CREATE TABLE voice_settings (
    user_id            uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    provider           text NOT NULL CHECK (provider IN ('piper', 'openai_compatible')),
    host_voice         text NOT NULL CHECK (host_voice <> ''),
    guest_voice        text NOT NULL CHECK (guest_voice <> ''),
    speed              real NOT NULL CHECK (speed BETWEEN 0.7 AND 1.5),
    model              text,
    base_url           text,
    api_key_ciphertext bytea,
    key_version        integer,
    CHECK ((provider = 'openai_compatible') =
        (model IS NOT NULL AND base_url IS NOT NULL AND api_key_ciphertext IS NOT NULL AND key_version IS NOT NULL))
);

CREATE TABLE step_podcasts (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    step_id      uuid NOT NULL UNIQUE REFERENCES plan_steps (id) ON DELETE CASCADE,
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status       text NOT NULL DEFAULT 'generating' CHECK (status IN ('generating', 'ready', 'failed')),
    progress     int NOT NULL DEFAULT 0 CHECK (progress BETWEEN 0 AND 100),
    title        text,
    transcript   jsonb NOT NULL DEFAULT '[]',
    duration_sec real,
    audio_path   text,
    error        text,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX step_podcasts_user_idx ON step_podcasts (user_id);

ALTER TABLE study_sessions DROP CONSTRAINT study_sessions_kind_check;
ALTER TABLE study_sessions ADD CONSTRAINT study_sessions_kind_check
    CHECK (kind IN ('read', 'lesson', 'review', 'quiz', 'code', 'assessment', 'other', 'listen'));

-- +goose Down
UPDATE study_sessions SET kind = 'other' WHERE kind = 'listen';
ALTER TABLE study_sessions DROP CONSTRAINT study_sessions_kind_check;
ALTER TABLE study_sessions ADD CONSTRAINT study_sessions_kind_check
    CHECK (kind IN ('read', 'lesson', 'review', 'quiz', 'code', 'assessment', 'other'));
DROP TABLE step_podcasts;
DROP TABLE voice_settings;
