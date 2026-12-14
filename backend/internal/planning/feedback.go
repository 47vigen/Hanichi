package planning

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

// RecentFeedback is learner-provided data for generation, with each rating out of five.
type RecentFeedback struct {
	Scope   string `json:"scope"`
	Project string `json:"project"`
	Step    string `json:"step"`
	Rating  int32  `json:"rating"`
	Comment string `json:"comment,omitempty"`
}

func LoadRecentFeedback(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID) ([]RecentFeedback, error) {
	rows, err := q.ListRecentStepFeedback(ctx, sqlc.ListRecentStepFeedbackParams{UserID: userID, ProjectID: projectID})
	if err != nil {
		return nil, err
	}
	return FormatRecentFeedback(rows), nil
}

// FormatRecentFeedback keeps text bounded and in separate JSON data fields for the prompts.
func FormatRecentFeedback(rows []sqlc.ListRecentStepFeedbackRow) []RecentFeedback {
	out := make([]RecentFeedback, 0, len(rows))
	for _, row := range rows {
		scope := "در پروژه‌های دیگر کاربر"
		if row.SameProject {
			scope = "در همین پروژه"
		}
		out = append(out, RecentFeedback{
			Scope: scope, Project: Clip(row.ProjectTitle, 120), Step: Clip(row.StepTitle, 120),
			Rating: row.Rating, Comment: Clip(strings.TrimSpace(row.Comment), 400),
		})
	}
	return out
}
