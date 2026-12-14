package learner

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

type Service struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
	jobs *jobs.Inserter
	ai   jobs.LearnerPreflighter
	now  func() time.Time
}

func NewService(pool *pgxpool.Pool, inserter *jobs.Inserter, pre jobs.LearnerPreflighter) *Service {
	return &Service{pool: pool, q: sqlc.New(pool), jobs: inserter, ai: pre, now: time.Now}
}

type problem struct{ code, message string }

func (e *problem) Error() string { return e.message }

// ToolMessage is the Persian text MCP clients may see for this error.
func (e *problem) ToolMessage() string { return e.message }

var (
	errInvalid            = &problem{"invalid_request", "اطلاعات واردشده معتبر نیست."}
	errMissing            = &problem{"not_found", "مورد درخواستی پیدا نشد."}
	errUpdating           = &problem{"memory_updating", "حافظه در حال به‌روزرسانی است."}
	errPlanNotReady       = &problem{"plan_not_ready", "برنامه هنوز آماده نیست."}
	errReviewGenerating   = &problem{"review_generating", "مرور برنامه در حال آماده شدن است."}
	errReviewNotReady     = &problem{"review_not_ready", "این مرور آمادهٔ تصمیم‌گیری نیست."}
	errPlanChanged        = &problem{"plan_changed", "برنامه از زمان این مرور دوباره ساخته شده است."}
	errExamplesGenerating = &problem{"examples_generating", "مثال‌ها در حال آماده شدن هستند."}
	errAI                 = &problem{"ai_not_configured", "ابتدا هوش مصنوعی را تنظیم کنید."}
	errQuota              = &problem{"quota_exceeded", "سهمیهٔ روزانهٔ هوش مصنوعی تمام شده است."}
)

func aiProblem(err error) error {
	switch {
	case errors.Is(err, ai.ErrNotConfigured):
		return errAI
	case errors.Is(err, ai.ErrQuotaExceeded):
		return errQuota
	default:
		return err
	}
}

func missing(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return errMissing
	}
	return err
}

func localDate(now time.Time, tz *string) (time.Time, error) {
	name := "Asia/Tehran"
	if tz != nil && *tz != "" {
		name = *tz
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.Time{}, errInvalid
	}
	y, m, d := now.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC), nil
}

func bounded(s string, limit int) bool {
	return s != "" && utf8.RuneCountInString(s) <= limit
}

func clip(s string, limit int) string {
	r := []rune(strings.TrimSpace(s))
	return string(r[:min(limit, len(r))])
}

type queryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type scanner interface{ Scan(...any) error }
