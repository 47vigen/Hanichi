package ai

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/openai/openai-go/v3"
	"google.golang.org/genai"
)

var (
	errUnknownProvider = errors.New("ai: unknown provider")
	// ErrNotConfigured means the tier has neither a user key nor a server default.
	ErrNotConfigured = errors.New("ai: tier has no key configured")
	// ErrQuotaExceeded means the server default key's daily limit is used up.
	ErrQuotaExceeded = errors.New("ai: daily quota exceeded")
)

// FailureKind is a coarse, provider-independent cause of a failed call.
type FailureKind string

const (
	FailInvalidKey    FailureKind = "invalid_key"
	FailModelNotFound FailureKind = "model_not_found"
	FailRateLimited   FailureKind = "rate_limited"
	FailTimeout       FailureKind = "timeout"
	FailNetwork       FailureKind = "network"
	FailOther         FailureKind = "provider_error"
)

// Failure is a provider error reduced to a safe, Persian, user-facing form.
// It deliberately drops the SDK error text, which may echo request details.
type Failure struct {
	Kind    FailureKind
	Status  int // HTTP status from the provider, 0 if none
	Message string
}

func (f *Failure) Error() string { return "ai: provider call failed: " + string(f.Kind) }

var failureMessages = map[FailureKind]string{
	FailInvalidKey:    "کلید API نامعتبر است یا اجازه‌ی استفاده از این مدل را ندارد.",
	FailModelNotFound: "مدل پیدا نشد؛ نام مدل (و در صورت نیاز نشانی سرویس) را بررسی کنید.",
	FailRateLimited:   "ارائه‌دهنده به‌دلیل محدودیت نرخ یا اعتبار حساب درخواست را نپذیرفت؛ کمی بعد دوباره تلاش کنید.",
	FailTimeout:       "پاسخی در زمان مقرر نرسید؛ دوباره تلاش کنید.",
	FailNetwork:       "اتصال به ارائه‌دهنده برقرار نشد؛ نشانی سرویس و اتصال شبکه را بررسی کنید.",
	FailOther:         "ارائه‌دهنده خطا برگرداند؛ کمی بعد دوباره تلاش کنید.",
}

// Classify maps an SDK or transport error to a Failure.
func Classify(err error) *Failure {
	var f *Failure
	if errors.As(err, &f) {
		return f
	}
	status := providerStatus(err)
	kind := FailOther
	switch {
	case errors.Is(err, context.DeadlineExceeded) || isNetTimeout(err):
		kind = FailTimeout
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		kind = FailInvalidKey
	case status == http.StatusNotFound:
		kind = FailModelNotFound
	case status == http.StatusTooManyRequests || status == http.StatusPaymentRequired:
		kind = FailRateLimited
	case status == http.StatusBadRequest && looksLikeBadKey(err):
		// Google answers an invalid key with 400 instead of 401.
		kind = FailInvalidKey
	case status == 0:
		kind = FailNetwork
	}
	return &Failure{Kind: kind, Status: status, Message: failureMessages[kind]}
}

func providerStatus(err error) int {
	var a *anthropic.Error
	if errors.As(err, &a) {
		return a.StatusCode
	}
	var o *openai.Error
	if errors.As(err, &o) {
		return o.StatusCode
	}
	var g genai.APIError
	if errors.As(err, &g) {
		return g.Code
	}
	return 0
}

func isNetTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}

func looksLikeBadKey(err error) bool {
	m := strings.ToLower(err.Error())
	return strings.Contains(m, "api key not valid") || strings.Contains(m, "api_key_invalid")
}
