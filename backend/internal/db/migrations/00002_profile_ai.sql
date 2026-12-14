-- +goose Up
ALTER TABLE users ADD COLUMN onboarded_at timestamptz;

CREATE TABLE learner_profiles (
    user_id         uuid        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    study_habit     text        NOT NULL CHECK (study_habit IN ('light', 'moderate', 'heavy')),
    preferred_times text[]      NOT NULL CHECK (
        cardinality(preferred_times) BETWEEN 1 AND 5
        AND preferred_times <@ ARRAY['morning', 'noon', 'evening', 'night', 'varies']::text[]
    ),
    daily_minutes   int         NOT NULL CHECK (daily_minutes IN (15, 30, 60, 90, 120)),
    seriousness     text        NOT NULL CHECK (seriousness IN ('curious', 'career', 'deadline')),
    deadline        date,
    structure       text        NOT NULL CHECK (structure IN ('structured', 'flexible')),
    methods         text[]      NOT NULL CHECK (
        cardinality(methods) BETWEEN 1 AND 5
        AND methods <@ ARRAY['reading', 'examples', 'practice', 'qa', 'video']::text[]
    ),
    known_topics    text[]      NOT NULL DEFAULT '{}' CHECK (cardinality(known_topics) <= 50),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CHECK ((seriousness = 'deadline') = (deadline IS NOT NULL))
);

-- api_key_ciphertext is AES-256-GCM (nonce || sealed); key_version names the master key used.
CREATE TABLE ai_settings (
    user_id            uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    tier               text        NOT NULL CHECK (tier IN ('strong', 'medium', 'weak')),
    provider           text        NOT NULL CHECK (provider IN ('anthropic', 'openai', 'google', 'openrouter', 'openai_compatible')),
    model              text        NOT NULL,
    base_url           text,
    api_key_ciphertext bytea       NOT NULL,
    api_key_hint       text        NOT NULL,
    key_version        int         NOT NULL,
    updated_at         timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, tier)
);

CREATE TABLE ai_usage (
    user_id    uuid   NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    day        date   NOT NULL,
    tier       text   NOT NULL CHECK (tier IN ('strong', 'medium', 'weak')),
    requests   int    NOT NULL DEFAULT 0,
    tokens_in  bigint NOT NULL DEFAULT 0,
    tokens_out bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, day, tier)
);

-- +goose Down
DROP TABLE ai_usage;
DROP TABLE ai_settings;
DROP TABLE learner_profiles;
ALTER TABLE users DROP COLUMN onboarded_at;
