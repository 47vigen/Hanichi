-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Persian-aware normalisation, mirrored by textnorm.Normalize in Go:
-- Arabic yeh/alef maqsura -> ی, Arabic kaf -> ک, heh variants -> ه, Persian/Arabic digits -> ASCII,
-- remove ZWNJ/ZWJ, tatweel and diacritics, lowercase.
-- +goose StatementBegin
CREATE FUNCTION hn_normalize(value text) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
    SELECT lower(regexp_replace(
        translate(value,
            E'\u064A\u0649\u0643\u06C0\u0629\u06F0\u06F1\u06F2\u06F3\u06F4\u06F5\u06F6\u06F7\u06F8\u06F9\u0660\u0661\u0662\u0663\u0664\u0665\u0666\u0667\u0668\u0669',
            E'\u06CC\u06CC\u06A9\u0647\u0647' || '01234567890123456789'),
        E'[\u200C\u200D\u0640\u064B-\u065F\u0670]', '', 'g'))
$$;
-- +goose StatementEnd

CREATE INDEX teams_name_trgm_idx ON teams USING gin (hn_normalize(name) gin_trgm_ops);
CREATE INDEX teams_description_trgm_idx ON teams USING gin (hn_normalize(description) gin_trgm_ops) WHERE access = 'public';

-- Personalised project starters: one row per user. items holds the AI ideas of items_day (local day);
-- requested_at is set while a generation job is queued or running.
CREATE TABLE project_starter_ideas (
    user_id       uuid        PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    items_day     date,
    generated_at  timestamptz,
    items         jsonb       NOT NULL DEFAULT '[]',
    requested_at  timestamptz,
    refresh_day   date,
    refresh_count int         NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE project_starter_ideas;
DROP INDEX teams_description_trgm_idx;
DROP INDEX teams_name_trgm_idx;
DROP FUNCTION hn_normalize(text);
