package practice

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

type CodeReview struct {
	Score  *float64 `json:"score"`
	Review string   `json:"review"`
}

func ReviewCode(ctx context.Context, c ai.Completer, exercise sqlc.CodeExercise, submission sqlc.CodeSubmission) (CodeReview, error) {
	input, err := json.Marshal(struct {
		Title    string          `json:"exerciseTitle"`
		Prompt   string          `json:"exercisePrompt"`
		Language string          `json:"language"`
		Tests    json.RawMessage `json:"tests"`
		Code     string          `json:"learnerCode"`
		Run      json.RawMessage `json:"clientReportedRun"`
	}{exercise.Title.String, exercise.Prompt.String, submission.Language, exercise.Tests, submission.Code, submission.Run})
	if err != nil {
		return CodeReview{}, err
	}
	return ai.CompleteJSON(ctx, c, submission.UserID, ai.Strong, ai.Request{Kind: "review",
		ProjectID: exercise.ProjectID, System: generationSystem,
		User: "Review the learner's code against the exercise requirements and tests. The clientReportedRun is the client's unverified report. " +
			"Read the code and tests to judge correctness independently. Return score between 0 and 1 and a Persian Markdown review. " +
			"Start with a short standalone paragraph explaining the most important mistake and its correction when the score is below 0.6. " +
			"Cover correctness, bugs or edge cases, and relevant idiomatic improvements. Include a small improved snippet if useful and end with one actionable next step. " +
			"Keep code and technical terms in English and avoid giving a complete solution.\n\n" + string(input),
		JSON: codeReviewSchema, MaxTokens: ai.JSONMaxTokens,
	}, func(out *CodeReview) error {
		out.Review = strings.TrimSpace(out.Review)
		if out.Score == nil || *out.Score < 0 || *out.Score > 1 || !ValidText(out.Review, 20000) {
			return errors.New("provide a score between 0 and 1 and a nonempty review within the size limit")
		}
		return nil
	})
}

func CodeReviewCard(exercise sqlc.CodeExercise, review CodeReview) sqlc.InsertCardParams {
	source := "manual"
	if exercise.ConceptKey.Valid {
		source = "concept"
	}
	mistake, _, _ := strings.Cut(strings.ReplaceAll(review.Review, "\r\n", "\n"), "\n\n")
	return sqlc.InsertCardParams{
		UserID: exercise.UserID, ProjectID: exercise.ProjectID, TaskID: exercise.TaskID,
		Kind: "basic", Source: source, ConceptKey: exercise.ConceptKey, ConceptTitle: exercise.ConceptTitle,
		Front: "در تمرین «" + exercise.Title.String + "» اشتباه اصلی چه بود و چطور آن را برطرف می‌کنید؟",
		Back:  clip(strings.TrimSpace(mistake), 8000),
	}
}

var codeReviewSchema = &ai.JSONSchema{Name: "code_review", Schema: object(map[string]any{
	"score": field("number"), "review": field("string"),
})}
