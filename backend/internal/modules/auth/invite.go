package auth

import (
	"crypto/subtle"
	"os"
	"strings"
)

// inviteCodeOK reports whether sign-up may proceed. While REGISTRATION_INVITE_CODE is set, sign-up is
// invite-only and the given code must match it (trimmed, case-insensitive, constant-time). Unset = open.
func inviteCodeOK(given string) bool {
	want := strings.ToLower(strings.TrimSpace(os.Getenv("REGISTRATION_INVITE_CODE")))
	if want == "" {
		return true
	}
	got := strings.ToLower(strings.TrimSpace(given))
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
