-- +goose Up
CREATE TABLE teams (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    visibility text NOT NULL DEFAULT 'managers' CHECK (visibility IN ('managers', 'team')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE team_members (
    team_id uuid NOT NULL REFERENCES teams (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('owner', 'manager', 'member')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (team_id, user_id)
);
CREATE INDEX team_members_user_idx ON team_members (user_id);

CREATE TABLE team_invites (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id uuid NOT NULL REFERENCES teams (id) ON DELETE CASCADE,
    inviter_id uuid REFERENCES users (id) ON DELETE SET NULL,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    role text NOT NULL CHECK (role IN ('owner', 'manager', 'member')),
    label text CHECK (char_length(label) <= 120),
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX team_invites_team_idx ON team_invites (team_id);

CREATE TABLE team_projects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id uuid NOT NULL REFERENCES teams (id) ON DELETE CASCADE,
    manager_project_id uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    source_plan_id uuid NOT NULL REFERENCES plans (id) ON DELETE CASCADE,
    manager_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (team_id, manager_id) REFERENCES team_members (team_id, user_id) ON DELETE CASCADE,
    UNIQUE (team_id, manager_project_id),
    UNIQUE (id, team_id)
);
CREATE INDEX team_projects_manager_project_idx ON team_projects (manager_project_id);
CREATE INDEX team_projects_source_plan_idx ON team_projects (source_plan_id);

CREATE TABLE team_project_copies (
    team_project_id uuid NOT NULL,
    team_id uuid NOT NULL,
    user_id uuid NOT NULL,
    project_id uuid NOT NULL UNIQUE REFERENCES projects (id) ON DELETE CASCADE,
    FOREIGN KEY (team_project_id, team_id) REFERENCES team_projects (id, team_id) ON DELETE CASCADE,
    FOREIGN KEY (team_id, user_id) REFERENCES team_members (team_id, user_id) ON DELETE CASCADE,
    PRIMARY KEY (team_project_id, user_id)
);
CREATE INDEX team_project_copies_member_idx ON team_project_copies (team_id, user_id);

ALTER TABLE plan_steps ADD COLUMN team_step_id uuid REFERENCES plan_steps (id) ON DELETE SET NULL;
ALTER TABLE plan_tasks ADD COLUMN team_task_id uuid REFERENCES plan_tasks (id) ON DELETE SET NULL;
ALTER TABLE documents ADD COLUMN team_document_id uuid REFERENCES documents (id) ON DELETE SET NULL;
CREATE INDEX plan_steps_team_step_idx ON plan_steps (team_step_id);
CREATE INDEX plan_tasks_team_task_idx ON plan_tasks (team_task_id);
CREATE INDEX documents_team_document_idx ON documents (team_document_id);

-- +goose StatementBegin
CREATE FUNCTION detach_team_project_copy() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    -- Coordinate with edits, completion and rebuilding this copy.
    PERFORM 1 FROM projects WHERE id = OLD.project_id FOR NO KEY UPDATE;
    UPDATE plan_steps SET team_step_id = NULL
    WHERE team_step_id IS NOT NULL AND plan_id IN (SELECT id FROM plans WHERE project_id = OLD.project_id);
    UPDATE plan_tasks SET team_task_id = NULL
    WHERE team_task_id IS NOT NULL AND plan_id IN (SELECT id FROM plans WHERE project_id = OLD.project_id);
    UPDATE documents SET team_document_id = NULL WHERE project_id = OLD.project_id AND team_document_id IS NOT NULL;
    RETURN OLD;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER detach_team_project_copy BEFORE DELETE ON team_project_copies
FOR EACH ROW EXECUTE FUNCTION detach_team_project_copy();

-- +goose StatementBegin
CREATE FUNCTION check_team_owner() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM teams WHERE id = NEW.id)
       AND NOT EXISTS (SELECT 1 FROM team_members WHERE team_id = NEW.id AND role = 'owner') THEN
        RAISE EXCEPTION 'last_owner' USING ERRCODE = '23514';
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION check_remaining_team_owner() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.role = 'owner'
       AND EXISTS (SELECT 1 FROM teams WHERE id = OLD.team_id FOR NO KEY UPDATE)
       AND NOT EXISTS (SELECT 1 FROM team_members WHERE team_id = OLD.team_id AND role = 'owner') THEN
        RAISE EXCEPTION 'last_owner' USING ERRCODE = '23514';
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE CONSTRAINT TRIGGER team_requires_owner AFTER INSERT ON teams
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION check_team_owner();
CREATE CONSTRAINT TRIGGER team_retains_owner AFTER UPDATE OR DELETE ON team_members
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION check_remaining_team_owner();

-- +goose Down
DROP TRIGGER team_retains_owner ON team_members;
DROP TRIGGER team_requires_owner ON teams;
DROP FUNCTION check_remaining_team_owner();
DROP FUNCTION check_team_owner();
DROP TRIGGER detach_team_project_copy ON team_project_copies;
DROP FUNCTION detach_team_project_copy();
ALTER TABLE documents DROP COLUMN team_document_id;
ALTER TABLE plan_tasks DROP COLUMN team_task_id;
ALTER TABLE plan_steps DROP COLUMN team_step_id;
DROP TABLE team_project_copies;
DROP TABLE team_projects;
DROP TABLE team_invites;
DROP TABLE team_members;
DROP TABLE teams;
