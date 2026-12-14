package teams

import (
	"context"
	"math"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/auth"
	"github.com/mahtifarahani/hanichi/backend/internal/textnorm"
)

const (
	// similarThreshold is the lowest trigram word-similarity (before the member boost) that counts as a match.
	// Unrelated Persian words score below 0.2 and a goal that merely shares a common word or two stays under
	// 0.4, while a name, title or URL word contained in the goal (or the reverse) scores 0.85–1.
	similarThreshold = 0.5
	// similarReverse weighs "the group's name appears inside my goal" below "my goal appears inside the name".
	similarReverse = 0.85
	similarDesc    = 0.8 // public descriptions are looser text than names and titles
	similarGoal    = 0.7 // a project's goal text
	similarURLWord = 0.9 // a distinctive URL word (react, tanstack) found in a name or title
	similarMax     = 1000
	similarPhrase  = 200
)

var (
	errGoal       = &teamError{400, "invalid_goal", "هدف باید حداکثر ۱۰۰۰ نویسه باشد."}
	errSimilarLim = &teamError{400, "invalid_limit", "تعداد نتیجه باید بین ۱ تا ۲۰ باشد."}
)

// categoryKeywords are normalised words that hint at a group category. They only add a small boost
// to a group that already matches by text.
var categoryKeywords = map[api.GroupCategory][]string{
	api.GroupCategoryLanguage:       {"انگلیسی", "زبان", "english", "ielts", "toefl", "آلمانی", "فرانسه", "عربی", "ترکی", "language"},
	api.GroupCategoryProgramming:    {"برنامه", "برنامهنویسی", "کدنویسی", "programming", "code", "coding", "developer", "پایتون", "python", "javascript", "react", "go", "java", "sql", "api", "docs"},
	api.GroupCategoryScience:        {"فیزیک", "شیمی", "زیست", "علوم", "science", "physics", "chemistry", "biology"},
	api.GroupCategoryMath:           {"ریاضی", "آمار", "جبر", "حسابان", "math", "calculus", "statistics"},
	api.GroupCategoryArt:            {"طراحی", "نقاشی", "موسیقی", "عکاسی", "گیتار", "art", "design", "music"},
	api.GroupCategoryBusiness:       {"کسبوکار", "بازاریابی", "مدیریت", "کارآفرینی", "business", "marketing", "startup"},
	api.GroupCategoryPersonalGrowth: {"عادت", "کتاب", "انگیزه", "مطالعه", "habit", "productivity"},
	api.GroupCategoryExam:           {"کنکور", "آزمون", "امتحان", "ارشد", "دکتری", "exam", "konkur"},
}

type similarRow struct {
	ID       uuid.UUID
	Base     float64
	Members  int
	Project  *uuid.UUID
	Category string
}

const similarSQL = `
SELECT t.id, t.category, members.total::int,
       GREATEST(ns.s, ds.s, ps.s)::float8 AS base, ps.id
FROM teams t
LEFT JOIN team_members me ON me.team_id = t.id AND me.user_id = $2
CROSS JOIN LATERAL (SELECT count(*) AS total FROM team_members WHERE team_id = t.id) members
CROSS JOIN LATERAL (SELECT GREATEST(word_similarity($1, hn_normalize(t.name)),
                                    $3 * word_similarity(hn_normalize(t.name), $1),
                                    $7 * COALESCE((SELECT max(word_similarity(w, hn_normalize(t.name))) FROM unnest($8::text[]) w), 0)) AS s) ns
CROSS JOIN LATERAL (SELECT CASE WHEN t.access = 'public' AND t.description IS NOT NULL
                                THEN $4 * word_similarity($1, hn_normalize(t.description)) ELSE 0 END AS s) ds
LEFT JOIN LATERAL (
    -- Project titles and goals of a private group are visible to members only.
    SELECT tp.id, GREATEST(word_similarity($1, hn_normalize(p.title)),
                           $3 * word_similarity(hn_normalize(p.title), $1),
                           $5 * word_similarity($1, hn_normalize(p.goal)),
                           $7 * COALESCE((SELECT max(word_similarity(w, hn_normalize(p.title))) FROM unnest($8::text[]) w), 0)) AS s
    FROM team_projects tp JOIN projects p ON p.id = tp.manager_project_id
    WHERE tp.team_id = t.id AND (t.access = 'public' OR me.user_id IS NOT NULL)
    ORDER BY 2 DESC, tp.id LIMIT 1
) ps ON true
WHERE GREATEST(ns.s, ds.s, COALESCE(ps.s, 0)) >= $6`

// SimilarGroups returns the groups that resemble a goal the user is about to create.
func (s *Service) SimilarGroups(ctx context.Context, userID uuid.UUID, params api.FindSimilarGroupsParams) ([]api.SimilarGroup, error) {
	limit := 5
	if params.Limit != nil {
		if *params.Limit < 1 || *params.Limit > 20 {
			return nil, errSimilarLim
		}
		limit = *params.Limit
	}
	goal := ""
	words := []string{}
	if params.Goal != nil {
		if utf8.RuneCountInString(*params.Goal) > similarMax || strings.ContainsRune(*params.Goal, 0) {
			return nil, errGoal
		}
		goal = textnorm.Goal(*params.Goal)
		words = textnorm.URLWords(*params.Goal)
		if words == nil {
			words = textnorm.GoalTerms(*params.Goal)
		}
	}
	if r := []rune(goal); len(r) > similarPhrase {
		goal = string(r[:similarPhrase])
	}
	out := []api.SimilarGroup{}
	if utf8.RuneCountInString(goal) < 2 {
		return out, nil
	}
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL statement_timeout = '3s'"); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, similarSQL, goal, userID, similarReverse, similarDesc, similarGoal, similarThreshold, similarURLWord, words)
		if err != nil {
			return err
		}
		matches, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (similarRow, error) {
			var r similarRow
			err := row.Scan(&r.ID, &r.Category, &r.Members, &r.Base, &r.Project)
			return r, err
		})
		if err != nil {
			return err
		}
		for i := range matches {
			matches[i].Base = similarScore(matches[i], goal)
		}
		slices.SortFunc(matches, func(a, b similarRow) int {
			switch {
			case a.Base > b.Base:
				return -1
			case a.Base < b.Base:
				return 1
			}
			return strings.Compare(a.ID.String(), b.ID.String())
		})
		if len(matches) > limit {
			matches = matches[:limit]
		}
		q := s.q.WithTx(tx)
		for _, m := range matches {
			card, err := loadGroup(ctx, q, m.ID, userID)
			if err != nil {
				return err
			}
			item := api.SimilarGroup{Group: card, Score: float32(math.Round(m.Base*1000) / 1000)}
			if m.Project != nil && card.Projects != nil {
				for _, p := range *card.Projects {
					if p.Id == *m.Project {
						preview := p
						item.MatchedProject = &preview
						break
					}
				}
			}
			out = append(out, item)
		}
		return nil
	})
	return out, err
}

// similarScore adds a slight boost for popular groups and for a category hinted at by the goal, capped at 1.
func similarScore(r similarRow, goal string) float64 {
	score := r.Base * (1 + 0.04*math.Log(float64(max(r.Members, 1))))
	goalWords := strings.Fields(goal)
	for _, kw := range categoryKeywords[api.GroupCategory(r.Category)] {
		if slices.Contains(goalWords, kw) {
			score += 0.05
			break
		}
	}
	return math.Min(score, 1)
}

func (h *TeamsHandler) FindSimilarGroups(ctx context.Context, req api.FindSimilarGroupsRequestObject) (api.FindSimilarGroupsResponseObject, error) {
	u, ok := auth.CurrentUser(ctx)
	if !ok {
		return api.FindSimilarGroups401JSONResponse{UnauthorizedJSONResponse: unauthorized}, nil
	}
	out, err := h.svc.SimilarGroups(ctx, u.ID, req.Params)
	if err != nil {
		status, body := responseError(err)
		if status == http.StatusBadRequest {
			return api.FindSimilarGroups400JSONResponse{BadRequestJSONResponse: api.BadRequestJSONResponse(body)}, nil
		}
		return nil, err
	}
	return api.FindSimilarGroups200JSONResponse(out), nil
}
