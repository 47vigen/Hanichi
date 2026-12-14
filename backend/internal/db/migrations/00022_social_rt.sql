-- +goose Up
-- Chat: one conversation per group (created lazily) and one per pair of users (direct).
CREATE TABLE conversations (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind       text NOT NULL CHECK (kind IN ('group', 'direct')),
    team_id    uuid UNIQUE REFERENCES teams (id) ON DELETE CASCADE,
    -- Sorted "uidA:uidB" so a pair has exactly one direct conversation.
    direct_key text UNIQUE,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK ((kind = 'group' AND team_id IS NOT NULL AND direct_key IS NULL)
        OR (kind = 'direct' AND team_id IS NULL AND direct_key IS NOT NULL))
);

-- Participants of direct conversations only; group participants are the current team members.
CREATE TABLE conversation_members (
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    user_id         uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    PRIMARY KEY (conversation_id, user_id)
);
CREATE INDEX conversation_members_user_idx ON conversation_members (user_id);

CREATE TABLE chat_messages (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    sender_id       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    text            text NOT NULL CHECK (char_length(text) BETWEEN 1 AND 2000),
    client_id       text CHECK (char_length(client_id) <= 64),
    created_at      timestamptz NOT NULL DEFAULT clock_timestamp(),
    deleted_at      timestamptz
);
CREATE INDEX chat_messages_conversation_idx ON chat_messages (conversation_id, created_at DESC, id DESC);
CREATE INDEX chat_messages_sender_idx ON chat_messages (sender_id, created_at DESC);

CREATE TABLE chat_reads (
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    user_id         uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    last_read_at    timestamptz NOT NULL,
    PRIMARY KEY (conversation_id, user_id)
);

-- Comments and questions on plan steps. anchor_step_id is the canonical step: the manager's
-- step for a group project (members' copies link to it through plan_steps.team_step_id).
-- team_id is the group the comment was written in; NULL means a private note on a personal project.
CREATE TABLE step_comments (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    anchor_step_id uuid NOT NULL REFERENCES plan_steps (id) ON DELETE CASCADE,
    team_id        uuid REFERENCES teams (id) ON DELETE CASCADE,
    author_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    parent_id      uuid REFERENCES step_comments (id) ON DELETE CASCADE,
    kind           text NOT NULL DEFAULT 'comment' CHECK (kind IN ('comment', 'question')),
    visibility     text NOT NULL DEFAULT 'everyone' CHECK (visibility IN ('everyone', 'managers')),
    text           text NOT NULL CHECK (char_length(text) BETWEEN 1 AND 2000),
    resolved       boolean NOT NULL DEFAULT false,
    created_at     timestamptz NOT NULL DEFAULT clock_timestamp(),
    edited_at      timestamptz,
    deleted_at     timestamptz
);
CREATE INDEX step_comments_anchor_idx ON step_comments (anchor_step_id, created_at, id);
CREATE INDEX step_comments_author_idx ON step_comments (author_id, created_at DESC);

CREATE TABLE notifications (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('join_request', 'join_approved', 'join_rejected', 'group_joined',
        'invite_accepted', 'step_comment', 'comment_reply', 'question_resolved', 'plan_updated',
        'podcast_ready', 'direct_message', 'announcement')),
    title      text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200),
    body       text CHECK (char_length(body) <= 500),
    link       text CHECK (char_length(link) <= 300),
    actor_id   uuid REFERENCES users (id) ON DELETE SET NULL,
    read_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX notifications_user_created_idx ON notifications (user_id, created_at DESC, id DESC);
CREATE INDEX notifications_user_unread_idx ON notifications (user_id) WHERE read_at IS NULL;

-- +goose Down
DROP TABLE notifications;
DROP TABLE step_comments;
DROP TABLE chat_reads;
DROP TABLE chat_messages;
DROP TABLE conversation_members;
DROP TABLE conversations;
