package practice

import (
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

const maxCodeLength = 50000

func validCodeLanguage(language api.CodeLanguage) bool {
	switch language {
	case api.Javascript, api.Typescript, api.Python:
		return true
	default:
		return false
	}
}

func ValidateExerciseCreate(in api.ExerciseCreate) error {
	if in.Topic != nil && !boundedText(*in.Topic, 300) {
		return InvalidInput("موضوع تمرین معتبر نیست.")
	}
	if in.ConceptKeys != nil && len(*in.ConceptKeys) > 5 {
		return InvalidInput("حداکثر پنج مفهوم برای تمرین انتخاب کنید.")
	}
	if (in.Topic == nil || strings.TrimSpace(*in.Topic) == "") && (in.ConceptKeys == nil || len(*in.ConceptKeys) == 0) {
		return InvalidInput("برای تمرین یک موضوع یا دست‌کم یک مفهوم انتخاب کنید.")
	}
	if in.Language != nil && !validCodeLanguage(*in.Language) {
		return InvalidInput("زبان برنامه‌نویسی معتبر نیست.")
	}
	return nil
}

func ValidateSubmission(in api.SubmissionCreate) error {
	if in.Code == "" || !boundedText(in.Code, maxCodeLength) {
		return InvalidInput("کد باید بین ۱ تا ۵۰٬۰۰۰ نویسه باشد.")
	}
	if !validCodeLanguage(in.Language) {
		return InvalidInput("زبان برنامه‌نویسی معتبر نیست.")
	}
	run := in.Run
	if run.Total < 0 || run.Passed < 0 || run.Passed > run.Total || run.DurationMs < 0 ||
		run.Results == nil || len(run.Results) > 50 ||
		(run.Stdout != nil && !boundedText(*run.Stdout, 20000)) ||
		(run.Error != nil && !boundedText(*run.Error, 4000)) {
		return InvalidInput("گزارش اجرای آزمون‌ها معتبر نیست.")
	}
	for _, result := range run.Results {
		if strings.ContainsRune(result.Name, 0) || (result.Message != nil && !boundedText(*result.Message, 2000)) {
			return InvalidInput("نتیجهٔ یکی از آزمون‌ها معتبر نیست.")
		}
	}
	return nil
}

func boundedText(s string, maxLength int) bool {
	return !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= maxLength
}

func Exercise(row sqlc.CodeExercise) (api.CodeExercise, error) {
	revealed := row.SolutionRevealedAt != nil
	out := api.CodeExercise{
		Id:        row.ID,
		ProjectId: row.ProjectID, TaskId: uuidPointer(row.TaskID), Status: api.ExerciseStatus(row.Status),
		CreatedAt: row.CreatedAt, Title: stringPointer(row.Title), Prompt: stringPointer(row.Prompt),
		StarterCode: stringPointer(row.StarterCode), SolutionRevealed: &revealed, Error: stringPointer(row.Error),
		ConceptKey: stringPointer(row.ConceptKey), ConceptTitle: stringPointer(row.ConceptTitle),
	}
	if row.Language.Valid {
		language := api.CodeLanguage(row.Language.String)
		out.Language = &language
	}
	if revealed {
		out.Solution = stringPointer(row.Solution)
	}
	if out.Status == api.ExerciseStatusReady {
		if err := json.Unmarshal(row.Tests, &out.Tests); err != nil {
			return api.CodeExercise{}, err
		}
		if err := json.Unmarshal(row.Hints, &out.Hints); err != nil {
			return api.CodeExercise{}, err
		}
	}
	return out, nil
}

func Submission(row sqlc.CodeSubmission) (api.CodeSubmission, error) {
	out := api.CodeSubmission{
		Id: row.ID, ExerciseId: row.ExerciseID, Code: row.Code, Language: api.CodeLanguage(row.Language),
		Status: api.SubmissionStatus(row.Status), CreatedAt: row.CreatedAt,
		Review: stringPointer(row.Review), Error: stringPointer(row.Error),
	}
	if row.Score.Valid {
		score := float32(row.Score.Float64)
		out.Score = &score
	}
	if err := json.Unmarshal(row.Run, &out.Run); err != nil {
		return api.CodeSubmission{}, err
	}
	return out, nil
}
