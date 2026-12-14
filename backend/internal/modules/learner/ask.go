package learner

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

// MaxQuestionsPerDay bounds how many memory questions one learner may ask per (Tehran) day.
const MaxQuestionsPerDay = 20

var errAskLimit = &problem{"ask_limit_reached", "امروز به سقف ۲۰ پرسش از حافظه رسیده‌اید. فردا دوباره بپرسید."}

const questionFields = `id, question, status, answer, evidence, error, created_at, answered_at`

func scanQuestion(row scanner) (api.MemoryQuestion, error) {
	var q api.MemoryQuestion
	var evidence []byte
	err := row.Scan(&q.Id, &q.Question, &q.Status, &q.Answer, &evidence, &q.Error, &q.CreatedAt, &q.AnsweredAt)
	if err != nil {
		return q, err
	}
	q.Evidence = []api.MemoryEvidence{}
	if len(evidence) != 0 {
		if err := json.Unmarshal(evidence, &q.Evidence); err != nil {
			return q, err
		}
	}
	return q, nil
}

// AskMemory stores a question and queues the model call that answers it.
func (s *Service) AskMemory(ctx context.Context, userID uuid.UUID, in api.MemoryQuestionInput) (api.MemoryQuestion, error) {
	question := strings.Join(strings.Fields(in.Question), " ")
	if n := len([]rune(question)); n < 3 || n > 300 {
		return api.MemoryQuestion{}, errInvalid
	}
	tier, err := jobs.MemoryTier(ctx, s.ai, userID)
	if err != nil {
		return api.MemoryQuestion{}, aiProblem(err)
	}
	dayStart, err := s.dayStart()
	if err != nil {
		return api.MemoryQuestion{}, err
	}
	var out api.MemoryQuestion
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Serialize concurrent asks so the daily limit cannot be overshot.
		if _, err := tx.Exec(ctx, `SELECT id FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID); err != nil {
			return err
		}
		var asked int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM memory_questions WHERE user_id = $1 AND created_at >= $2`,
			userID, dayStart).Scan(&asked); err != nil {
			return err
		}
		if asked >= MaxQuestionsPerDay {
			return errAskLimit
		}
		var id uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO memory_questions (user_id, question) VALUES ($1, $2) RETURNING id`,
			userID, question).Scan(&id); err != nil {
			return err
		}
		if err := s.jobs.EnqueueMemoryQuestion(ctx, tx, jobs.MemoryQuestionArgs{UserID: userID, QuestionID: id, Tier: tier}); err != nil {
			return err
		}
		out, err = scanQuestion(tx.QueryRow(ctx, `SELECT `+questionFields+` FROM memory_questions WHERE id = $1`, id))
		return err
	})
	return out, err
}

// dayStart is the start of the current Tehran day.
func (s *Service) dayStart() (time.Time, error) {
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		return time.Time{}, err
	}
	y, m, d := s.now().In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc), nil
}

func (s *Service) ListQuestions(ctx context.Context, userID uuid.UUID) ([]api.MemoryQuestion, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+questionFields+` FROM memory_questions WHERE user_id = $1
		ORDER BY created_at DESC, id DESC LIMIT 20`, userID)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (api.MemoryQuestion, error) { return scanQuestion(row) })
	if out == nil {
		out = []api.MemoryQuestion{}
	}
	return out, err
}

func (s *Service) GetQuestion(ctx context.Context, userID, id uuid.UUID) (api.MemoryQuestion, error) {
	q, err := scanQuestion(s.pool.QueryRow(ctx, `SELECT `+questionFields+` FROM memory_questions WHERE user_id = $1 AND id = $2`, userID, id))
	return q, missing(err)
}

func (s *Service) DeleteQuestion(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM memory_questions WHERE user_id = $1 AND id = $2`, userID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return errMissing
	}
	return err
}

// MemoryMode reports how the learner's AI calls are served: "server" or an MCP agent mode.
func (s *Service) MemoryMode(ctx context.Context, userID uuid.UUID) (string, error) {
	return s.q.GetMCPMode(ctx, userID)
}

// AskAndWait asks a question and waits up to wait for the answer; it returns the question as it
// stands, which may still be updating.
func (s *Service) AskAndWait(ctx context.Context, userID uuid.UUID, question string, wait time.Duration) (api.MemoryQuestion, error) {
	q, err := s.AskMemory(ctx, userID, api.MemoryQuestionInput{Question: question})
	if err != nil {
		return q, err
	}
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for q.Status == "updating" {
		select {
		case <-ctx.Done():
			return q, nil
		case <-deadline.C:
			return q, nil
		case <-tick.C:
			if q, err = s.GetQuestion(ctx, userID, q.Id); err != nil {
				return q, err
			}
		}
	}
	return q, nil
}

// MemoryContext is the compact JSON the model answers a memory question from: the card, the
// memory items and aggregated activity numbers of the last 30 days.
func (s *Service) MemoryContext(ctx context.Context, userID uuid.UUID) (string, error) {
	now := s.now()
	since := now.AddDate(0, 0, -30)
	today, err := localDate(now, nil)
	if err != nil {
		return "", err
	}
	card, err := loadCard(ctx, s.pool, userID)
	if err != nil {
		return "", err
	}
	var summary *string
	err = s.pool.QueryRow(ctx, `SELECT summary FROM learner_memories WHERE user_id = $1`, userID).Scan(&summary)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	items, err := memoryItems(ctx, s.pool, userID)
	if err != nil {
		return "", err
	}
	type item struct {
		ID      uuid.UUID  `json:"id"`
		Kind    string     `json:"kind"`
		Text    string     `json:"text"`
		Project *uuid.UUID `json:"projectId,omitempty"`
		Stale   bool       `json:"stale,omitempty"`
	}
	list := make([]item, 0, 40)
	// Fresh facts first, stale ones last, so a cap drops the weakest.
	for _, wantStale := range []bool{false, true} {
		for _, it := range items {
			if len(list) == 40 {
				break
			}
			if it.Stale != nil && *it.Stale == wantStale {
				list = append(list, item{it.Id, string(it.Kind), it.Text, it.ProjectId, wantStale})
			}
		}
	}
	activity, err := s.activityAggregates(ctx, userID, since, today)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(struct {
		Card     *api.LearnerCard `json:"card"`
		Summary  *string          `json:"summary"`
		Items    []item           `json:"memoryItems"`
		Activity json.RawMessage  `json:"activityLast30Days"`
	}{card, summary, list, activity})
	return string(data), err
}

// activityAggregates returns numbers only (counts, rates, minutes) per project, never raw answers.
func (s *Service) activityAggregates(ctx context.Context, userID uuid.UUID, since, today time.Time) (json.RawMessage, error) {
	var data json.RawMessage
	err := s.pool.QueryRow(ctx, `SELECT jsonb_build_object(
		'projects', ARRAY(SELECT row_to_json(d) FROM (
			SELECT p.id AS "projectId", p.title,
				(SELECT count(*) FROM plan_steps s JOIN plans pl ON pl.id = s.plan_id WHERE pl.project_id = p.id) AS steps,
				(SELECT count(*) FROM plan_steps s JOIN plans pl ON pl.id = s.plan_id WHERE pl.project_id = p.id AND s.completed_at IS NOT NULL) AS "stepsDone",
				COALESCE((SELECT sum(active_seconds) / 60 FROM activity_days a WHERE a.user_id = $1 AND a.project_id = p.id AND a.local_date > $3::date - 30), 0) AS "minutes30d"
			FROM projects p WHERE p.user_id = $1 AND p.status <> 'archived' ORDER BY p.updated_at DESC LIMIT 15) d),
		'study', (SELECT row_to_json(d) FROM (
			SELECT COALESCE(sum(active_seconds) FILTER (WHERE local_date > $3::date - 7), 0) / 60 AS "minutes7d",
				COALESCE(sum(active_seconds), 0) / 60 AS "minutes30d",
				count(DISTINCT local_date) AS "activeDays30d"
			FROM activity_days WHERE user_id = $1 AND local_date > $3::date - 30) d),
		'quizzes', ARRAY(SELECT row_to_json(d) FROM (
			SELECT q.project_id AS "projectId", count(*) AS answered, count(*) FILTER (WHERE i.correct IS FALSE) AS wrong,
				round(avg(i.score)::numeric, 2) AS "avgScore"
			FROM quiz_items i JOIN quizzes q ON q.id = i.quiz_id AND q.user_id = i.user_id
			WHERE i.user_id = $1 AND i.answered_at >= $2 AND i.grading_status = 'graded'
			GROUP BY q.project_id) d),
		'quizWeakConcepts', ARRAY(SELECT row_to_json(d) FROM (
			SELECT q.project_id AS "projectId", i.concept_title AS concept, count(*) AS answered,
				count(*) FILTER (WHERE i.correct IS FALSE) AS wrong
			FROM quiz_items i JOIN quizzes q ON q.id = i.quiz_id AND q.user_id = i.user_id
			WHERE i.user_id = $1 AND i.answered_at >= $2 AND i.grading_status = 'graded' AND i.concept_title IS NOT NULL
			GROUP BY q.project_id, i.concept_title HAVING count(*) FILTER (WHERE i.correct IS FALSE) > 0
			ORDER BY count(*) FILTER (WHERE i.correct IS FALSE) DESC, i.concept_title LIMIT 10) d),
		'cards', ARRAY(SELECT row_to_json(d) FROM (
			SELECT c.project_id AS "projectId", count(*) AS reviews,
				count(*) FILTER (WHERE r.rating = 'again') AS again, count(*) FILTER (WHERE r.rating = 'hard') AS hard,
				round((count(*) FILTER (WHERE r.rating IN ('good', 'easy')))::numeric / count(*), 2) AS retention
			FROM card_reviews r JOIN cards c ON c.id = r.card_id AND c.user_id = r.user_id
			WHERE r.user_id = $1 AND r.reviewed_at >= $2 GROUP BY c.project_id) d),
		'exercises', ARRAY(SELECT row_to_json(d) FROM (
			SELECT e.project_id AS "projectId", count(*) AS submissions,
				count(*) FILTER (WHERE sub.score >= 0.7) AS passed, count(*) FILTER (WHERE sub.score < 0.7) AS failed,
				round(avg(sub.score)::numeric, 2) AS "avgScore"
			FROM code_submissions sub JOIN code_exercises e ON e.id = sub.exercise_id AND e.user_id = sub.user_id
			WHERE sub.user_id = $1 AND sub.created_at >= $2 AND sub.status = 'ready' AND sub.score IS NOT NULL
			GROUP BY e.project_id) d),
		'assessments', ARRAY(SELECT row_to_json(d) FROM (
			SELECT a.project_id AS "projectId",
				count(*) FILTER (WHERE c.mastery = 'solid') AS solid, count(*) FILTER (WHERE c.mastery = 'partial') AS partial,
				count(*) FILTER (WHERE c.mastery = 'weak') AS weak, count(*) FILTER (WHERE c.mastery = 'none') AS "none"
			FROM assessment_concepts c JOIN assessments a ON a.id = c.assessment_id AND a.user_id = c.user_id
			WHERE c.user_id = $1 AND c.mastery IS NOT NULL GROUP BY a.project_id) d),
		'reflections', ARRAY(SELECT row_to_json(d) FROM (
			SELECT project_id AS "projectId", local_date AS date, left(text, 200) AS text FROM reflections
			WHERE user_id = $1 AND local_date > $3::date - 30 ORDER BY local_date DESC LIMIT 5) d)
	)`, userID, since, today).Scan(&data)
	return data, err
}
