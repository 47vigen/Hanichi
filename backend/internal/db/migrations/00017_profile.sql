-- +goose Up
ALTER TABLE users
    ADD COLUMN handle text CHECK (handle ~ '^[a-z0-9_]{3,30}$'),
    ADD COLUMN avatar_key text CHECK (avatar_key ~ '^avatar-(0[1-9]|10)$'),
    ADD COLUMN bio text NOT NULL DEFAULT '' CHECK (char_length(bio) <= 160),
    ADD COLUMN profile_shared boolean NOT NULL DEFAULT false,
    ADD COLUMN show_badges boolean NOT NULL DEFAULT false,
    ADD COLUMN show_streak boolean NOT NULL DEFAULT false,
    ADD COLUMN show_heatmap boolean NOT NULL DEFAULT false,
    ADD COLUMN show_projects boolean NOT NULL DEFAULT false,
    ADD COLUMN featured_badges text[] NOT NULL DEFAULT '{}' CHECK (cardinality(featured_badges) <= 6),
    ADD CONSTRAINT users_shared_profile_has_handle CHECK (NOT profile_shared OR handle IS NOT NULL);

CREATE UNIQUE INDEX users_handle_lower_idx ON users (lower(handle)) WHERE handle IS NOT NULL;

-- +goose Down
DROP INDEX users_handle_lower_idx;
ALTER TABLE users
    DROP CONSTRAINT users_shared_profile_has_handle,
    DROP COLUMN handle,
    DROP COLUMN avatar_key,
    DROP COLUMN bio,
    DROP COLUMN profile_shared,
    DROP COLUMN show_badges,
    DROP COLUMN show_streak,
    DROP COLUMN show_heatmap,
    DROP COLUMN show_projects,
    DROP COLUMN featured_badges;
