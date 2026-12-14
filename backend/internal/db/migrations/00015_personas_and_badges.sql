-- +goose Up
CREATE TABLE ai_personas (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         text NOT NULL,
    tagline      text NOT NULL DEFAULT '',
    avatar       text NOT NULL DEFAULT 'sparkles',
    tone         text NOT NULL CHECK (tone IN ('balanced', 'friendly', 'strict', 'socratic', 'casual', 'concise')),
    traits       text[] NOT NULL DEFAULT '{}',
    instructions text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ai_personas_user_created_idx ON ai_personas (user_id, created_at ASC);

CREATE TABLE user_ai_preferences (
    user_id           uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    active_persona_id text NOT NULL DEFAULT 'balanced',
    updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE user_badges (
    user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    badge_key   text NOT NULL,
    unlocked_at timestamptz NOT NULL DEFAULT now(),
    seen_at     timestamptz,
    PRIMARY KEY (user_id, badge_key)
);
CREATE INDEX user_badges_user_unlocked_idx ON user_badges (user_id, unlocked_at ASC);

-- Speed badges use the study budget at plan creation. Existing plans have no
-- historical budget, so initialize them with the learner's current goal.
ALTER TABLE plans ADD COLUMN initial_daily_goal_minutes int NOT NULL DEFAULT 30
    CHECK (initial_daily_goal_minutes > 0);
UPDATE plans p SET initial_daily_goal_minutes = lp.daily_minutes
FROM learner_profiles lp WHERE lp.user_id = p.user_id;

-- +goose Down
ALTER TABLE plans DROP COLUMN initial_daily_goal_minutes;
DROP TABLE user_badges;
DROP TABLE user_ai_preferences;
DROP TABLE ai_personas;
