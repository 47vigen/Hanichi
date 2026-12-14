package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"time"
)

const CookieName = "hn_session"

// newToken returns a random session token and the hash stored in the database.
func newToken() (raw string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", nil, err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, hashToken(raw), nil
}

func hashToken(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

// Cookies builds the Set-Cookie header values for the session cookie.
type Cookies struct {
	Secure bool
	TTL    time.Duration
}

func (c Cookies) set(token string) string {
	return (&http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(c.TTL.Seconds()),
		HttpOnly: true,
		Secure:   c.Secure,
		SameSite: http.SameSiteLaxMode,
	}).String()
}

func (c Cookies) clear() string {
	return (&http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   c.Secure,
		SameSite: http.SameSiteLaxMode,
	}).String()
}

type ctxKey struct{}

type requestAuth struct {
	token string
	user  *User
}

// Middleware resolves the session cookie into a user on the request context.
// It never rejects a request; handlers decide whether a user is required.
func Middleware(svc *Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ra := &requestAuth{}
			if c, err := r.Cookie(CookieName); err == nil && c.Value != "" {
				ra.token = c.Value
				if u, err := svc.UserByToken(r.Context(), c.Value); err == nil {
					ra.user = &u
				}
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, ra)))
		})
	}
}

// CurrentUser returns the signed-in user, if any.
func CurrentUser(ctx context.Context) (User, bool) {
	ra, _ := ctx.Value(ctxKey{}).(*requestAuth)
	if ra == nil || ra.user == nil {
		return User{}, false
	}
	return *ra.user, true
}

func currentToken(ctx context.Context) string {
	ra, _ := ctx.Value(ctxKey{}).(*requestAuth)
	if ra == nil {
		return ""
	}
	return ra.token
}
