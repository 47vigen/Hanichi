package ai

import (
	"net/url"
	"strings"
	"unicode/utf8"
)

// ValidationError carries a Persian message that is safe to show to the user.
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

func invalid(msg string) error { return &ValidationError{msg} }

// SaveInput is a user's request to use their own provider for a tier.
type SaveInput struct {
	Kind    Kind
	Model   string
	BaseURL *string
	APIKey  *string // nil or blank keeps the stored key
}

// storedKey describes the key already saved for the tier, if any.
type storedKey struct {
	Kind    Kind
	BaseURL string
}

// normalizeBaseURL checks a user-supplied endpoint: https only, except http on localhost.
func normalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", invalid("نشانی سرویس (Base URL) برای این ارائه‌دهنده لازم است.")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", invalid("نشانی سرویس معتبر نیست.")
	}
	host := u.Hostname()
	local := host == "localhost" || host == "127.0.0.1"
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return "", invalid("نشانی سرویس باید با https شروع شود (http فقط برای localhost مجاز است).")
	}
	return strings.TrimRight(u.String(), "/"), nil
}

// validateSave returns the cleaned input. stored is nil when the tier has no user key yet.
func validateSave(in SaveInput, stored *storedKey) (SaveInput, error) {
	if !in.Kind.Valid() {
		return in, invalid("ارائه‌دهنده معتبر نیست.")
	}
	in.Model = strings.TrimSpace(in.Model)
	if in.Model == "" || utf8.RuneCountInString(in.Model) > 120 {
		return in, invalid("نام مدل لازم است و نباید از ۱۲۰ نویسه بیشتر باشد.")
	}

	var baseURL string
	rawURL := ""
	if in.BaseURL != nil {
		rawURL = strings.TrimSpace(*in.BaseURL)
	}
	if in.Kind == OpenAICompatible || rawURL != "" {
		var err error
		if baseURL, err = normalizeBaseURL(rawURL); err != nil {
			return in, err
		}
	}
	in.BaseURL = nil
	if baseURL != "" {
		in.BaseURL = &baseURL
	}

	key := ""
	if in.APIKey != nil {
		key = strings.TrimSpace(*in.APIKey)
	}
	in.APIKey = nil
	switch {
	case key == "":
		// Reusing a stored key is only safe while it keeps going to the same place,
		// otherwise a hijacked session could redirect the key to another endpoint.
		if stored == nil || stored.Kind != in.Kind || stored.BaseURL != baseURL {
			return in, invalid("برای این تنظیمات باید کلید API وارد کنید.")
		}
	case utf8.RuneCountInString(key) < 8 || utf8.RuneCountInString(key) > 400:
		return in, invalid("کلید API باید بین ۸ تا ۴۰۰ نویسه باشد.")
	default:
		in.APIKey = &key
	}
	return in, nil
}

// keyHint is shown instead of the key: an ellipsis and its last four characters.
func keyHint(key string) string {
	r := []rune(key)
	if len(r) > 4 {
		r = r[len(r)-4:]
	}
	return "…" + string(r)
}
