package practice

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	openapi "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

func Quiz(row sqlc.Quiz) api.Quiz {
	return api.Quiz{
		Id: &row.ID, ProjectId: row.ProjectID, Date: openapi.Date{Time: row.LocalDate},
		Status: api.QuizStatus(row.Status), Items: []api.QuizItem{}, Score: floatPointer(row.Score),
		Summary: stringPointer(row.Summary), Error: stringPointer(row.Error),
		CreatedAt: &row.CreatedAt, CompletedAt: row.CompletedAt,
	}
}

func QuizItem(row sqlc.QuizItem) api.QuizItem {
	out := api.QuizItem{
		Id: row.ID, Position: int(row.Position), Kind: api.QuizItemKind(row.Kind), Prompt: row.Prompt,
		ConceptKey: stringPointer(row.ConceptKey), ConceptTitle: stringPointer(row.ConceptTitle),
		FromWeakMark: &row.FromWeakMark, GradingStatus: api.GradingStatus(row.GradingStatus),
	}
	if row.Kind == "choice" {
		out.Choices = &row.Choices
	}
	if row.GradingStatus == "unanswered" {
		return out
	}
	out.AnswerChoiceIndex = intPointer(row.AnswerChoiceIndex)
	out.AnswerText = stringPointer(row.AnswerText)
	out.CorrectChoiceIndex = intPointer(row.CorrectChoiceIndex)
	if row.Kind != "choice" {
		out.ExpectedAnswer = new(expectedAnswer(row))
	}
	out.Score = floatPointer(row.Score)
	if row.Correct.Valid {
		out.Correct = &row.Correct.Bool
	}
	out.Feedback = stringPointer(row.Feedback)
	return out
}

func expectedAnswer(row sqlc.QuizItem) string {
	switch row.Kind {
	case "choice":
		return row.Choices[row.CorrectChoiceIndex.Int32]
	case "cloze":
		return strings.Join(row.Answers, "، ")
	default:
		return row.ModelAnswer.String
	}
}

func intPointer(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	return new(int(v.Int32))
}

func floatPointer(v pgtype.Float8) *float32 {
	if !v.Valid {
		return nil
	}
	return new(float32(v.Float64))
}

type QuizAnswer struct {
	Choice pgtype.Int4
	Text   pgtype.Text
	Grade  *Grade
}

type Grade struct {
	Score    float64
	Correct  bool
	Feedback string
}

func PrepareAnswer(item sqlc.QuizItem, input api.QuizAnswerInput) (QuizAnswer, error) {
	invalid := InvalidInput("پاسخ با نوع سؤال سازگار نیست.")
	var out QuizAnswer
	switch item.Kind {
	case "choice":
		if input.ChoiceIndex == nil || input.Text != nil || input.Texts != nil ||
			*input.ChoiceIndex < 0 || *input.ChoiceIndex >= len(item.Choices) {
			return out, invalid
		}
		out.Choice = DBInt(input.ChoiceIndex)
		out.Grade = immediateGrade(item, boolScore(out.Choice.Int32 == item.CorrectChoiceIndex.Int32))
	case "cloze":
		if input.Texts == nil || input.ChoiceIndex != nil || input.Text != nil || len(*input.Texts) != len(item.Answers) {
			return out, invalid
		}
		texts := *input.Texts
		for _, text := range texts {
			if !ValidText(text, 500) || NormalizeCloze(text) == "" {
				return out, InvalidInput("برای هر جای خالی یک پاسخ وارد کنید.")
			}
		}
		out.Text = DBText(strings.Join(texts, "، "))
		score, err := gradeCloze(texts, item)
		if err != nil {
			return out, err
		}
		out.Grade = immediateGrade(item, score)
	case "short":
		if input.Text == nil || input.Texts != nil || input.ChoiceIndex != nil || !ValidText(*input.Text, 4000) {
			return out, invalid
		}
		out.Text = DBText(strings.TrimSpace(*input.Text))
	default:
		return out, invalid
	}
	return out, nil
}

func boolScore(correct bool) float64 {
	if correct {
		return 1
	}
	return 0
}

func immediateGrade(item sqlc.QuizItem, score float64) *Grade {
	feedback := item.Explanation.String
	if feedback == "" {
		switch {
		case score == 1:
			feedback = "پاسخ درست است."
		case score > 0:
			feedback = "بخشی از پاسخ‌ها درست بود. جای خالی‌ها را به‌ترتیب با پاسخ مورد انتظار مقایسه کنید."
		default:
			feedback = "پاسخ با جواب مورد انتظار هم‌خوانی ندارد. پاسخ درست را مرور کنید."
		}
	}
	return &Grade{Score: score, Correct: score == 1, Feedback: feedback}
}

func gradeCloze(texts []string, item sqlc.QuizItem) (float64, error) {
	var variants [][]string
	if err := json.Unmarshal(item.AcceptedVariants, &variants); err != nil {
		return 0, fmt.Errorf("decode cloze variants: %w", err)
	}
	var matches int
	for i, text := range texts {
		normalized := NormalizeCloze(text)
		if normalized == NormalizeCloze(item.Answers[i]) ||
			(i < len(variants) && slices.ContainsFunc(variants[i], func(v string) bool { return NormalizeCloze(v) == normalized })) {
			matches++
		}
	}
	return float64(matches) / float64(len(texts)), nil
}

func NormalizeCloze(text string) string {
	text = strings.Map(func(r rune) rune {
		switch {
		case r == 'ي' || r == 'ى':
			return 'ی'
		case r == 'ك':
			return 'ک'
		case r == '\u200c':
			return -1
		case r >= '۰' && r <= '۹':
			return '0' + r - '۰'
		case r >= '٠' && r <= '٩':
			return '0' + r - '٠'
		default:
			return r
		}
	}, strings.ToLower(text))
	return strings.Join(strings.Fields(text), " ")
}

// SaveGrade runs in a transaction that holds the quiz row lock. This serializes
// completion checks even when different items are graded concurrently.
func SaveGrade(ctx context.Context, q *sqlc.Queries, quiz sqlc.Quiz, item sqlc.QuizItem, g Grade) (sqlc.QuizItem, error) {
	row, err := q.GradePracticeQuizItem(ctx, sqlc.GradePracticeQuizItemParams{
		ID: item.ID, UserID: item.UserID, GradingStatus: "graded", Feedback: DBText(g.Feedback),
		Correct: pgtype.Bool{Bool: g.Correct, Valid: true}, Score: pgtype.Float8{Float64: g.Score, Valid: true},
	})
	if err != nil {
		return row, err
	}
	if g.Score < 1 {
		back := expectedAnswer(row) + "\n\n" + g.Feedback
		if _, err := q.InsertCard(ctx, sqlc.InsertCardParams{
			UserID: row.UserID, ProjectID: quiz.ProjectID, Kind: "basic", Source: "quiz",
			Front: row.Prompt, Back: back, ConceptKey: row.ConceptKey, ConceptTitle: row.ConceptTitle,
		}); err != nil {
			return row, err
		}
	}
	stats, err := q.GetPracticeQuizGrades(ctx, sqlc.GetPracticeQuizGradesParams{QuizID: quiz.ID, UserID: quiz.UserID})
	if err != nil || stats.GradedCount != stats.ItemCount {
		return row, err
	}
	summary := fmt.Sprintf("آزمون تمام شد. از %d سؤال، به %d سؤال پاسخ درست دادی.", stats.ItemCount, stats.CorrectCount)
	if stats.Score < 1 {
		summary += " برای تمرین بیشتر، کارت‌های ساخته‌شده از پاسخ‌های ناقص یا نادرست را مرور کن."
	}
	return row, q.CompletePracticeQuiz(ctx, sqlc.CompletePracticeQuizParams{
		ID: quiz.ID, UserID: quiz.UserID, Summary: DBText(summary), Score: pgtype.Float8{Float64: stats.Score, Valid: true},
	})
}
