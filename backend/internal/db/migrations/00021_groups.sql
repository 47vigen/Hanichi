-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION generate_group_code() RETURNS text LANGUAGE sql VOLATILE AS $$
    SELECT string_agg(substr('ABCDEFGHJKLMNPQRSTUVWXYZ23456789', 1 + floor(random() * 32)::int, 1), '' ORDER BY position)
    FROM generate_series(1, 8) AS position;
$$;
-- +goose StatementEnd

ALTER TABLE teams
    ADD COLUMN description text CHECK (char_length(description) <= 600),
    ADD COLUMN category text NOT NULL DEFAULT 'other'
        CHECK (category IN ('language', 'programming', 'science', 'math', 'art', 'business', 'personal_growth', 'exam', 'other')),
    ADD COLUMN access text NOT NULL DEFAULT 'private' CHECK (access IN ('public', 'private')),
    ADD COLUMN code text UNIQUE CHECK (code ~ '^[A-HJ-NP-Z2-9]{8}$');

-- +goose StatementBegin
DO $$
DECLARE
    team record;
BEGIN
    FOR team IN SELECT id FROM teams LOOP
        LOOP
            BEGIN
                UPDATE teams SET code = generate_group_code() WHERE id = team.id;
                EXIT;
            EXCEPTION WHEN unique_violation THEN
                -- Regenerate if another team already has this code.
            END;
        END LOOP;
    END LOOP;
END;
$$;
-- +goose StatementEnd

ALTER TABLE teams ALTER COLUMN code SET DEFAULT generate_group_code(), ALTER COLUMN code SET NOT NULL;
CREATE INDEX teams_category_access_created_idx ON teams (category, access, created_at DESC);
CREATE INDEX teams_access_created_idx ON teams (access, created_at DESC);
CREATE INDEX teams_created_idx ON teams (created_at DESC);

CREATE TABLE team_ratings (
    team_id uuid NOT NULL,
    user_id uuid NOT NULL,
    stars int NOT NULL CHECK (stars BETWEEN 1 AND 5),
    comment text CHECK (char_length(comment) <= 300),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (team_id, user_id),
    FOREIGN KEY (team_id, user_id) REFERENCES team_members (team_id, user_id) ON DELETE CASCADE
);
CREATE INDEX team_ratings_recent_idx ON team_ratings (team_id, updated_at DESC, user_id);

CREATE TABLE team_join_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id uuid NOT NULL REFERENCES teams (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    message text CHECK (char_length(message) <= 300),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'cancelled')),
    created_at timestamptz NOT NULL DEFAULT now(),
    decided_at timestamptz,
    decided_by uuid REFERENCES users (id) ON DELETE SET NULL
);
CREATE UNIQUE INDEX team_join_requests_pending_user_idx ON team_join_requests (team_id, user_id) WHERE status = 'pending';
CREATE INDEX team_join_requests_pending_created_idx ON team_join_requests (team_id, created_at, id) WHERE status = 'pending';
CREATE INDEX team_join_requests_user_created_idx ON team_join_requests (user_id, created_at DESC, id);

-- Keep quota usage when the source group or destination project is deleted.
CREATE TABLE group_action_events (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    action text NOT NULL CHECK (action IN ('request', 'clone')),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX group_action_events_user_action_idx ON group_action_events (user_id, action, created_at);

-- +goose Down
DROP TABLE group_action_events;
DROP TABLE team_join_requests;
DROP TABLE team_ratings;
DROP INDEX teams_created_idx;
DROP INDEX teams_access_created_idx;
DROP INDEX teams_category_access_created_idx;
ALTER TABLE teams DROP COLUMN code, DROP COLUMN access, DROP COLUMN category, DROP COLUMN description;
DROP FUNCTION generate_group_code();
