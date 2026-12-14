// Package profile stores the learner's onboarding answers.
package profile

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

var ErrNotFound = errors.New("profile not found")

// ValidationError carries a Persian message that is safe to show to the user.
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

type Service struct {
	q *sqlc.Queries
}

func NewService(q *sqlc.Queries) *Service { return &Service{q: q} }

func (s *Service) Get(ctx context.Context, userID uuid.UUID) (sqlc.LearnerProfile, error) {
	p, err := s.q.GetLearnerProfile(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.LearnerProfile{}, ErrNotFound
	}
	return p, err
}

// Save replaces the profile and, on the first save, marks the user as onboarded.
func (s *Service) Save(ctx context.Context, userID uuid.UUID, in api.LearnerProfileInput) (sqlc.LearnerProfile, error) {
	in, err := validate(in)
	if err != nil {
		return sqlc.LearnerProfile{}, err
	}
	var deadline *time.Time
	if in.Deadline != nil {
		t := in.Deadline.Time
		deadline = &t
	}
	p, err := s.q.UpsertLearnerProfile(ctx, sqlc.UpsertLearnerProfileParams{
		UserID:         userID,
		StudyHabit:     string(in.StudyHabit),
		PreferredTimes: toStrings(in.PreferredTimes),
		DailyMinutes:   int32(in.DailyMinutes),
		Seriousness:    string(in.Seriousness),
		Deadline:       deadline,
		Structure:      string(in.Structure),
		Methods:        toStrings(in.Methods),
		KnownTopics:    in.KnownTopics,
	})
	if err != nil {
		return sqlc.LearnerProfile{}, err
	}
	// Only sets onboarded_at while it is still NULL, so it is never reset.
	if err := s.q.MarkOnboarded(ctx, userID); err != nil {
		return sqlc.LearnerProfile{}, err
	}
	return p, nil
}

func toStrings[T ~string](in []T) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = string(v)
	}
	return out
}

func bad(msg string) error { return &ValidationError{msg} }

// validate enforces the rules the OpenAPI schema cannot express and cleans the input.
// The generated validator already rejects unknown enum values and bad sizes.
func validate(in api.LearnerProfileInput) (api.LearnerProfileInput, error) {
	if in.Seriousness == api.Deadline {
		if in.Deadline == nil {
			return in, bad("وقتی هدف شما «ددلاین مشخص» است، تاریخ ددلاین را وارد کنید.")
		}
	} else {
		in.Deadline = nil
	}

	topics := make([]string, 0, len(in.KnownTopics))
	seen := make(map[string]bool, len(in.KnownTopics))
	for _, t := range in.KnownTopics {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if utf8.RuneCountInString(t) > 60 {
			return in, bad("هر موضوع حداکثر ۶۰ نویسه می‌تواند باشد.")
		}
		key := strings.ToLower(t)
		if seen[key] {
			continue
		}
		seen[key] = true
		topics = append(topics, t)
	}
	if len(topics) > 50 {
		return in, bad("حداکثر ۵۰ موضوع می‌توانید وارد کنید.")
	}
	in.KnownTopics = topics
	return in, nil
}
