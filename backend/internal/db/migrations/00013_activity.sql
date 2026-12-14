-- +goose Up
CREATE TABLE study_sessions (
    id             uuid PRIMARY KEY,
    user_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id     uuid REFERENCES projects (id) ON DELETE CASCADE,
    kind           text NOT NULL CHECK (kind IN ('read', 'lesson', 'review', 'quiz', 'code', 'assessment', 'other')),
    started_at     timestamptz NOT NULL,
    last_seen_at   timestamptz NOT NULL,
    active_seconds int NOT NULL CHECK (active_seconds >= 0)
);
CREATE INDEX study_sessions_user_seen_idx ON study_sessions (user_id, last_seen_at DESC);
CREATE INDEX study_sessions_project_idx ON study_sessions (project_id);

-- Keep one minute budget per user, even when the latest session is deleted.
CREATE TABLE heartbeat_state (
    user_id        uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    session_id     uuid REFERENCES study_sessions (id) ON DELETE SET NULL,
    last_seen_at   timestamptz NOT NULL,
    minute_seconds int NOT NULL CHECK (minute_seconds BETWEEN 0 AND 60)
);
CREATE INDEX heartbeat_state_session_idx ON heartbeat_state (session_id);

CREATE TABLE activity_days (
    user_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    local_date    date NOT NULL,
    project_id    uuid REFERENCES projects (id) ON DELETE CASCADE,
    active_seconds int NOT NULL CHECK (active_seconds > 0),
    UNIQUE NULLS NOT DISTINCT (user_id, local_date, project_id)
);
CREATE INDEX activity_days_project_idx ON activity_days (project_id, user_id, local_date);
CREATE INDEX plan_tasks_done_day_idx ON plan_tasks (user_id, done_at) WHERE done_at IS NOT NULL;

ALTER TABLE quiz_items ADD COLUMN answered_at timestamptz;
-- Older submissions have only the quiz completion or creation timestamp.
UPDATE quiz_items i
SET answered_at = COALESCE(q.completed_at, q.created_at)
FROM quizzes q
WHERE i.quiz_id = q.id AND i.user_id = q.user_id AND i.grading_status <> 'unanswered';
CREATE INDEX quiz_items_answered_idx ON quiz_items (user_id, answered_at) WHERE answered_at IS NOT NULL;

-- +goose Down
ALTER TABLE quiz_items DROP COLUMN answered_at;
DROP INDEX plan_tasks_done_day_idx;
DROP TABLE activity_days;
DROP TABLE heartbeat_state;
DROP TABLE study_sessions;
