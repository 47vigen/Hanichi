-- name: GetLearnerProfile :one
SELECT user_id, study_habit, preferred_times, daily_minutes, seriousness, deadline,
       structure, methods, known_topics, updated_at
FROM learner_profiles
WHERE user_id = $1;

-- name: UpsertLearnerProfile :one
INSERT INTO learner_profiles (
    user_id, study_habit, preferred_times, daily_minutes, seriousness, deadline,
    structure, methods, known_topics, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now())
ON CONFLICT (user_id) DO UPDATE SET
    study_habit     = EXCLUDED.study_habit,
    preferred_times = EXCLUDED.preferred_times,
    daily_minutes   = EXCLUDED.daily_minutes,
    seriousness     = EXCLUDED.seriousness,
    deadline        = EXCLUDED.deadline,
    structure       = EXCLUDED.structure,
    methods         = EXCLUDED.methods,
    known_topics    = EXCLUDED.known_topics,
    updated_at      = now()
RETURNING user_id, study_habit, preferred_times, daily_minutes, seriousness, deadline,
          structure, methods, known_topics, updated_at;

-- name: MarkOnboarded :exec
UPDATE users SET onboarded_at = now()
WHERE id = $1 AND onboarded_at IS NULL;
