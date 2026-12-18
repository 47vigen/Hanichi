-- +goose Up

-- 1. Per-project study budget overrides (nullable: falls back to learner_profiles / defaults).
ALTER TABLE projects
    ADD COLUMN daily_minutes       int  CHECK (daily_minutes IS NULL OR daily_minutes BETWEEN 15 AND 360),
    ADD COLUMN study_days_per_week int  CHECK (study_days_per_week IS NULL OR study_days_per_week BETWEEN 1 AND 7),
    ADD COLUMN target_date         date;

-- 2. First-class roadmap role on sources (at most one authoritative roadmap per project).
ALTER TABLE sources
    ADD COLUMN role text NOT NULL DEFAULT 'reference'
        CHECK (role IN ('reference', 'roadmap'));
CREATE UNIQUE INDEX sources_project_roadmap_uidx
    ON sources (project_id)
    WHERE role = 'roadmap';

-- 3. Assessment modes + deterministic mastery metadata + roadmap phase alignment.
ALTER TABLE assessments
    ADD COLUMN mode text NOT NULL DEFAULT 'full'
        CHECK (mode IN ('full', 'skipped_beginner', 'all_none_completed', 'self_check_only'));

ALTER TABLE assessment_concepts
    ADD COLUMN phase_index        int,
    ADD COLUMN phase_title        text,
    ADD COLUMN est_minutes        int              CHECK (est_minutes IS NULL OR est_minutes BETWEEN 10 AND 600),
    ADD COLUMN is_core            boolean          NOT NULL DEFAULT true,
    ADD COLUMN mastery_confidence text             CHECK (mastery_confidence IS NULL OR mastery_confidence IN ('low', 'medium', 'high')),
    ADD COLUMN mastery_score      double precision CHECK (mastery_score IS NULL OR mastery_score BETWEEN 0 AND 1),
    ADD COLUMN mastery_source     text             NOT NULL DEFAULT 'system'
        CHECK (mastery_source IN ('system', 'user'));

-- 4. Plan scope mode, structured metadata (deferred topics + resources), and step phase grouping.
ALTER TABLE plans
    ADD COLUMN scope_mode text  NOT NULL DEFAULT 'full'
        CHECK (scope_mode IN ('full', 'core_first', 'overview', 'deepen')),
    ADD COLUMN plan_meta  jsonb NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE plan_steps
    ADD COLUMN phase_index int,
    ADD COLUMN phase_title text;

-- +goose Down
ALTER TABLE plan_steps
    DROP COLUMN phase_title,
    DROP COLUMN phase_index;

ALTER TABLE plans
    DROP COLUMN plan_meta,
    DROP COLUMN scope_mode;

ALTER TABLE assessment_concepts
    DROP COLUMN mastery_source,
    DROP COLUMN mastery_score,
    DROP COLUMN mastery_confidence,
    DROP COLUMN is_core,
    DROP COLUMN est_minutes,
    DROP COLUMN phase_title,
    DROP COLUMN phase_index;

ALTER TABLE assessments
    DROP COLUMN mode;

DROP INDEX sources_project_roadmap_uidx;
ALTER TABLE sources
    DROP COLUMN role;

ALTER TABLE projects
    DROP COLUMN target_date,
    DROP COLUMN study_days_per_week,
    DROP COLUMN daily_minutes;
