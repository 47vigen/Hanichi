package auth

import "testing"

func TestPasswordRoundTrip(t *testing.T) {
	h, err := hashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := verifyPassword("correct horse", h); err != nil || !ok {
		t.Fatalf("expected match, got ok=%v err=%v", ok, err)
	}
	if ok, _ := verifyPassword("wrong", h); ok {
		t.Fatal("expected mismatch")
	}
	if _, err := verifyPassword("x", "not-a-hash"); err == nil {
		t.Fatal("expected malformed hash error")
	}
}

func TestNormalizeEmail(t *testing.T) {
	got, err := normalizeEmail("  Ali@Example.COM ")
	if err != nil || got != "ali@example.com" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := normalizeEmail("Ali <ali@example.com>"); err == nil {
		t.Fatal("display-name form must be rejected")
	}
}
