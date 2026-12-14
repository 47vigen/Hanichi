package learner

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

func recentSignals(ctx context.Context, db queryer, userID uuid.UUID, projectID *uuid.UUID, since, until, date, through time.Time) (json.RawMessage, error) {
	var data json.RawMessage
	err := db.QueryRow(ctx, `SELECT jsonb_build_object(
		'concepts', ARRAY(SELECT row_to_json(d) FROM (
			SELECT a.project_id, c.id AS concept_id, c.title, c.mastery
			FROM assessment_concepts c JOIN assessments a ON a.id = c.assessment_id AND a.user_id = c.user_id
			WHERE c.user_id = $1 AND ($2::uuid IS NULL OR a.project_id = $2)
			ORDER BY a.updated_at DESC, c.position LIMIT 80) d),
		'activity', ARRAY(SELECT row_to_json(d) FROM (
			SELECT project_id, local_date, active_seconds FROM activity_days
			WHERE user_id = $1 AND local_date BETWEEN $4 AND $6 AND ($2::uuid IS NULL OR project_id = $2)
			ORDER BY local_date DESC LIMIT 60) d),
		'sessions', ARRAY(SELECT row_to_json(d) FROM (
			SELECT project_id, kind, started_at, active_seconds FROM study_sessions
			WHERE user_id = $1 AND last_seen_at >= $3 AND last_seen_at < $5 AND ($2 IS NULL OR project_id = $2)
			ORDER BY last_seen_at DESC LIMIT 25) d),
		'quizAnswers', ARRAY(SELECT row_to_json(d) FROM (
			SELECT q.project_id, i.concept_key, i.concept_title,
				left(COALESCE(i.answer_text, i.choices[i.answer_choice_index + 1]), 180) AS answer,
				i.correct, i.score, q.score AS quiz_score
			FROM quiz_items i JOIN quizzes q ON q.id = i.quiz_id AND q.user_id = i.user_id
			WHERE i.user_id = $1 AND i.answered_at >= $3 AND i.answered_at < $5 AND ($2 IS NULL OR q.project_id = $2)
			ORDER BY i.answered_at DESC LIMIT 35) d),
		'cardLapses', ARRAY(SELECT row_to_json(d) FROM (
			SELECT c.project_id, c.concept_key, c.concept_title, left(c.front, 120) AS front, c.lapses,
				count(*) FILTER (WHERE r.rating = 'again') AS recent_again,
				count(*) FILTER (WHERE r.rating = 'hard') AS recent_hard
			FROM card_reviews r JOIN cards c ON c.id = r.card_id AND c.user_id = r.user_id
			WHERE r.user_id = $1 AND r.reviewed_at >= $3 AND r.reviewed_at < $5 AND ($2 IS NULL OR c.project_id = $2)
			GROUP BY c.id HAVING bool_or(r.rating IN ('again', 'hard'))
			ORDER BY max(r.reviewed_at) DESC LIMIT 25) d),
		'codeSubmissions', ARRAY(SELECT row_to_json(d) FROM (
			SELECT e.project_id, e.concept_key, e.concept_title, e.title, s.score FROM code_submissions s
			JOIN code_exercises e ON e.id = s.exercise_id AND e.user_id = s.user_id
			WHERE s.user_id = $1 AND s.created_at >= $3 AND s.created_at < $5 AND s.score IS NOT NULL AND ($2 IS NULL OR e.project_id = $2)
			ORDER BY s.created_at DESC LIMIT 20) d),
		'annotations', ARRAY(SELECT row_to_json(d) FROM (
			SELECT project_id, kind, left(exact, 180) AS excerpt, left(body, 180) AS note, resolved_at
			FROM annotations WHERE user_id = $1 AND updated_at >= $3 AND updated_at < $5 AND kind IN ('weak', 'reread')
				AND ($2 IS NULL OR project_id = $2)
			ORDER BY updated_at DESC LIMIT 25) d),
		'questions', ARRAY(SELECT row_to_json(d) FROM (
			SELECT project_id, mode, left(question, 240) AS question, left(exact, 180) AS excerpt
			FROM doc_questions WHERE user_id = $1 AND created_at >= $3 AND created_at < $5 AND ($2 IS NULL OR project_id = $2)
			ORDER BY created_at DESC LIMIT 20) d),
		'stepFeedback', ARRAY(SELECT row_to_json(d) FROM (
			SELECT project_id, step_title, rating, left(comment, 400) AS comment FROM (
				SELECT f.id, f.project_id, p.title AS step_title, f.rating, f.comment, f.updated_at
				FROM step_feedback f JOIN plan_steps p ON p.id = f.step_id AND p.user_id = f.user_id
				WHERE f.user_id = $1 AND f.updated_at >= $3 AND f.updated_at < $5 AND ($2 IS NULL OR f.project_id = $2)
				UNION ALL
				SELECT id, project_id, step_title, rating, comment, updated_at
				FROM step_feedback_history WHERE user_id = $1 AND updated_at >= $3 AND updated_at < $5 AND ($2 IS NULL OR project_id = $2)
			) f ORDER BY updated_at DESC LIMIT 25) d),
		'reflections', ARRAY(SELECT row_to_json(d) FROM (
			SELECT project_id, local_date, left(text, 600) AS text
			FROM reflections WHERE user_id = $1 AND local_date BETWEEN $4 AND $6 AND ($2 IS NULL OR project_id = $2 OR project_id IS NULL)
			ORDER BY local_date DESC, updated_at DESC LIMIT 20) d),
		'deletedExamples', ARRAY(SELECT row_to_json(d) FROM (
			SELECT project_id, title, url FROM deleted_task_examples
			WHERE user_id = $1 AND deleted_at >= $3 AND deleted_at < $5 AND ($2 IS NULL OR project_id = $2)
			ORDER BY deleted_at DESC LIMIT 20) d)
	)`, userID, projectID, since, date, until, through).Scan(&data)
	return data, err
}
