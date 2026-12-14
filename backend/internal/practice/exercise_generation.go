package practice

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/planning"
)

type exerciseTaskContext struct {
	Title        string   `json:"title"`
	Instructions string   `json:"instructions"`
	Focus        string   `json:"focus,omitempty"`
	StepTitle    string   `json:"stepTitle"`
	StepSummary  string   `json:"stepSummary"`
	StepConcepts []string `json:"stepConceptKeys,omitempty"`
	Lesson       string   `json:"readyLessonContent,omitempty"`
}

type ExerciseMaterial struct {
	Goal               string                    `json:"projectGoal"`
	Profile            *planning.Profile         `json:"learnerProfile,omitempty"`
	Level              string                    `json:"learnerLevel,omitempty"`
	Concepts           []planning.Concept        `json:"concepts,omitempty"`
	Topic              *string                   `json:"topic,omitempty"`
	Language           *api.CodeLanguage         `json:"requestedLanguage,omitempty"`
	Task               *exerciseTaskContext      `json:"task,omitempty"`
	RecentStepFeedback []planning.RecentFeedback `json:"recentStepFeedback,omitempty"`
}

func CheckExerciseConcepts(ctx context.Context, q *sqlc.Queries, userID, projectID uuid.UUID, keys []string) error {
	concepts, ids, err := loadConceptSet(ctx, q, userID, projectID)
	if err != nil {
		return err
	}
	_, err = selectConcepts(keys, concepts, ids)
	return err
}

func LoadExerciseMaterial(ctx context.Context, q *sqlc.Queries, row sqlc.CodeExercise) (ExerciseMaterial, error) {
	userID, projectID := row.UserID, row.ProjectID
	var input api.ExerciseCreate
	if err := json.Unmarshal(row.Input, &input); err != nil {
		return ExerciseMaterial{}, err
	}
	m := ExerciseMaterial{Topic: input.Topic, Language: input.Language}
	project, err := q.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: projectID, UserID: userID})
	if err != nil {
		return m, err
	}
	m.Goal = project.Goal
	concepts, ids, err := loadConceptSet(ctx, q, userID, projectID)
	if err != nil {
		return m, err
	}
	m.Concepts = concepts
	if input.ConceptKeys != nil && len(*input.ConceptKeys) > 0 {
		m.Concepts, err = selectConcepts(*input.ConceptKeys, concepts, ids)
		if err != nil {
			return m, err
		}
	}
	assessment, err := q.GetAssessmentByProject(ctx, sqlc.GetAssessmentByProjectParams{UserID: userID, ProjectID: projectID})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return m, err
	}
	if assessment.Status == "completed" {
		var result struct{ Level string }
		if err := json.Unmarshal(assessment.Result, &result); err != nil {
			return m, err
		}
		m.Level = result.Level
	}
	profile, err := q.GetLearnerProfile(ctx, userID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return m, err
	}
	if err == nil {
		m.Profile = &planning.Profile{DailyMinutes: int(profile.DailyMinutes), KnownTopics: profile.KnownTopics,
			PreferredTimes: profile.PreferredTimes, StudyHabit: profile.StudyHabit, Seriousness: profile.Seriousness,
			Structure: profile.Structure, Methods: profile.Methods}
		if profile.Deadline != nil {
			m.Profile.Deadline = profile.Deadline.Format(time.DateOnly)
		}
	}
	if row.TaskID.Valid {
		taskID := uuid.UUID(row.TaskID.Bytes)
		task, err := q.GetPlanTask(ctx, sqlc.GetPlanTaskParams{ID: taskID, UserID: userID})
		if err != nil {
			return m, err
		}
		if task.ProjectID != projectID || task.PlanTask.Kind != "exercise" {
			return m, pgx.ErrNoRows
		}
		step, err := q.GetExerciseStepContext(ctx, sqlc.GetExerciseStepContextParams{ID: taskID, UserID: userID})
		if err != nil {
			return m, err
		}
		m.Task = &exerciseTaskContext{
			Title: task.PlanTask.Title, Instructions: task.PlanTask.Prompt.String, Focus: task.PlanTask.Focus.String,
			StepTitle: task.StepTitle, StepSummary: task.StepSummary, Lesson: clip(step.LessonContent, 24000),
		}
		for i, id := range ids {
			if slices.Contains(step.ConceptIds, id) {
				m.Task.StepConcepts = append(m.Task.StepConcepts, concepts[i].Key)
			}
		}
	}
	m.RecentStepFeedback, err = planning.LoadRecentFeedback(ctx, q, userID, projectID)
	return m, err
}

type generatedExercise struct {
	NotApplicable *bool            `json:"notApplicable"`
	Title         string           `json:"title"`
	Prompt        string           `json:"prompt"`
	Language      api.CodeLanguage `json:"language"`
	StarterCode   string           `json:"starterCode"`
	Tests         []api.CodeTest   `json:"tests"`
	Hints         []string         `json:"hints"`
	Solution      string           `json:"solution"`
	ConceptKey    string           `json:"conceptKey"`
}

func GenerateExercise(ctx context.Context, c ai.Completer, row sqlc.CodeExercise, m ExerciseMaterial) (sqlc.FinishCodeExerciseParams, error) {
	finish := sqlc.FinishCodeExerciseParams{
		ID: row.ID, UserID: row.UserID, AttemptAt: row.AttemptAt, Tests: []byte("[]"), Hints: []byte("[]"),
	}
	input, err := json.Marshal(m)
	if err != nil {
		return finish, err
	}
	out, err := ai.CompleteJSON(ctx, c, row.UserID, ai.Medium, ai.Request{Kind: "exercise",
		ProjectID: row.ProjectID, System: generationSystem,
		User: "Create one browser coding exercise grounded in the supplied subject and sized to the learner. " +
			"Use the task instructions, step, and ready lesson when present. For standalone exercises, focus on the topic and selected concepts when provided. " +
			planning.FeedbackRule + " " +
			"If the subject is not programming, set notApplicable=true, return empty strings and arrays for the rest, and stop. " +
			"Otherwise set notApplicable=false and use the requested language if given. Infer JavaScript, TypeScript, or Python from the subject otherwise. " +
			"Use TypeScript for TypeScript and React subjects by default. Prefer pure functions. For React, practice plain logic such as reducers, selectors or query key builders. " +
			"Write a short Persian title, a Persian Markdown prompt with examples, and 1–3 Persian hints ordered from gentle to concrete. " +
			"Keep identifiers and technical terms in English and keep the reference solution out of the prompt, tests, starter code, and hints. " +
			"Provide starter and solution code in the same language without Markdown fences. " +
			"Provide 2–6 tests with short Persian names. Each test runs after the learner's code in the same scope. " +
			"In JavaScript and TypeScript use assert(cond, message) or assertEqual(actual, expected, message). In Python use plain assert statements. " +
			"Use no imports, DOM, or network. Every test must pass for the reference solution. " +
			"Use the most relevant supplied concept key, or an empty string when none applies. Use concept titles in learner-facing text.\n\n" + string(input),
		JSON: exerciseSchema, MaxTokens: ai.JSONMaxTokens,
	}, func(out *generatedExercise) error { return validateGeneratedExercise(out, m.Language) })
	if err != nil {
		return finish, err
	}
	if *out.NotApplicable {
		finish.Status = "not_applicable"
		return finish, nil
	}
	finish.Status = "ready"
	finish.Title, finish.Prompt = DBText(out.Title), DBText(out.Prompt)
	finish.Language, finish.StarterCode, finish.Solution = DBText(string(out.Language)), DBText(out.StarterCode), DBText(out.Solution)
	finish.Tests, err = json.Marshal(out.Tests)
	if err != nil {
		return finish, err
	}
	finish.Hints, err = json.Marshal(out.Hints)
	if err != nil {
		return finish, err
	}
	titles := conceptTitles(m.Concepts)
	key := canonicalConceptKey(out.ConceptKey, titles)
	if key == "" {
		switch {
		case m.Task != nil && len(m.Task.StepConcepts) == 1:
			key = m.Task.StepConcepts[0]
		case len(m.Concepts) == 1:
			key = m.Concepts[0].Key
		}
	}
	finish.ConceptKey, finish.ConceptTitle = DBText(key), DBText(titles[key])
	return finish, nil
}

func validateGeneratedExercise(out *generatedExercise, requested *api.CodeLanguage) error {
	if out.NotApplicable == nil {
		return errors.New("notApplicable must be set")
	}
	if *out.NotApplicable {
		return nil
	}
	if !validCodeLanguage(out.Language) || (requested != nil && out.Language != *requested) {
		return errors.New("use a supported language matching the request")
	}
	if !ValidText(out.Title, 300) || !ValidText(out.Prompt, 16000) ||
		!ValidText(out.StarterCode, maxCodeLength) || !ValidText(out.Solution, maxCodeLength) ||
		strings.TrimSpace(out.StarterCode) == strings.TrimSpace(out.Solution) {
		return errors.New("provide a title, prompt, distinct starter code and solution within the size limits")
	}
	if len(out.Tests) < 2 || len(out.Tests) > 6 || len(out.Hints) < 1 || len(out.Hints) > 3 {
		return errors.New("provide 2 to 6 tests and 1 to 3 hints")
	}
	for _, test := range out.Tests {
		if !ValidText(test.Name, 300) || !ValidText(test.Code, maxCodeLength) {
			return errors.New("every test needs a short name and runnable code within the size limits")
		}
	}
	for _, hint := range out.Hints {
		if !ValidText(hint, 4000) {
			return errors.New("every hint needs text within the size limits")
		}
	}
	return nil
}

var exerciseSchema = &ai.JSONSchema{Name: "code_exercise", Schema: object(map[string]any{
	"notApplicable": field("boolean"), "title": field("string"), "prompt": field("string"),
	"language":    map[string]any{"type": "string", "enum": []string{"", "javascript", "typescript", "python"}},
	"starterCode": field("string"), "tests": array(object(map[string]any{"name": field("string"), "code": field("string")})),
	"hints": array(field("string")), "solution": field("string"), "conceptKey": field("string"),
})}
