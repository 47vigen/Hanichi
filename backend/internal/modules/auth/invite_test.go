package auth

import "testing"

func TestInviteCodeOK(t *testing.T) {
	t.Setenv("REGISTRATION_INVITE_CODE", "")
	if !inviteCodeOK("") {
		t.Fatal("open sign-up must accept an empty code")
	}
	t.Setenv("REGISTRATION_INVITE_CODE", "SecretCode")
	for code, want := range map[string]bool{"SecretCode": true, " secretcode ": true, "": false, "Secret": false, "SecretCode1": false} {
		if got := inviteCodeOK(code); got != want {
			t.Errorf("inviteCodeOK(%q) = %v, want %v", code, got, want)
		}
	}
}
