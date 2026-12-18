package jobs

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

const (
	titleSystemPrompt = "You name learning projects. Reply with ONLY a short Persian title of at most 6 words for the learning goal the user gives. " +
		"Keep names of technologies and products as written (for example TanStack Query). No quotes, no ending punctuation, no explanation."
	titleMaxWords = 6
	titleMaxRunes = 60
)

// Completer is the part of *ai.Service the title job needs.
type Completer interface {
	Complete(ctx context.Context, userID uuid.UUID, t ai.Tier, req ai.Request) (ai.Response, error)
}

// TitleWorker replaces a derived project title with a short AI-written one.
// Every failure to get a title is silent: the derived title stays.
type TitleWorker struct {
	river.WorkerDefaults[TitleArgs]

	Queries *sqlc.Queries
	AI      Completer
	Log     *slog.Logger
}

const titleMaxTokens = 2048

func (w *TitleWorker) Timeout(*river.Job[TitleArgs]) time.Duration { return time.Minute }

func (w *TitleWorker) Work(ctx context.Context, job *river.Job[TitleArgs]) error {
	if job.JobRow != nil {
		ctx = ai.WithRiverJob(ctx, job.ID)
	}
	a := job.Args
	g, err := w.Queries.GetProjectGoal(ctx, sqlc.GetProjectGoalParams{ID: a.ProjectID, UserID: a.UserID})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !g.TitleGenerated) {
		return nil
	}
	if err != nil {
		return err
	}

	goalSnippet := g.Goal
	if utf8.RuneCountInString(goalSnippet) > 500 {
		goalSnippet = strings.TrimSpace(string([]rune(goalSnippet)[:500]))
	}
	// The title itself is a few words, but reasoning models spend most of the budget thinking first;
	// a small limit returns an empty answer.
	res, err := w.AI.Complete(ctx, a.UserID, ai.Weak, ai.Request{Title: "انتخاب عنوان پروژه", ProjectID: a.ProjectID, System: titleSystemPrompt, User: goalSnippet, MaxTokens: titleMaxTokens})
	if err != nil {
		if parked := ParkForAgent(err); parked != nil {
			return parked
		}
		var f *ai.Failure
		if errors.Is(err, ai.ErrNotConfigured) || errors.Is(err, ai.ErrQuotaExceeded) || errors.As(err, &f) {
			w.Log.Debug("project title skipped", "reason", err.Error())
			return nil
		}
		return err
	}
	title := CleanTitle(res.Text)
	if title == "" {
		return nil
	}
	_, err = w.Queries.SetGeneratedProjectTitle(ctx, sqlc.SetGeneratedProjectTitleParams{ID: a.ProjectID, UserID: a.UserID, Title: title})
	return err
}

var titlePrefix = regexp.MustCompile(`(?i)^\s*(title|عنوان)\s*[:：]\s*`)

// CleanTitle reduces a model answer to a usable title: first line, no quotes or ending
// punctuation, at most 6 words and 60 characters. It returns "" when nothing usable is left.
func CleanTitle(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		line = titlePrefix.ReplaceAllString(line, "")
		for prev := ""; prev != line; {
			prev = line
			line = strings.Trim(line, " \t\"'`*#«»“”„‘’")
			line = strings.TrimRight(line, ".,;:!?،؛؟…۔ ")
		}
		words := strings.Fields(line)
		if len(words) > titleMaxWords {
			words = words[:titleMaxWords]
		}
		line = strings.Join(words, " ")
		if r := []rune(line); len(r) > titleMaxRunes {
			line = strings.TrimSpace(string(r[:titleMaxRunes]))
		}
		if utf8.RuneCountInString(line) < 2 {
			return ""
		}
		return line
	}
	return ""
}
