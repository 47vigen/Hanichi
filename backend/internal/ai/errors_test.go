package ai

import (
	"context"
	"errors"
	"fmt"
	"net"
	"testing"

	"google.golang.org/genai"
)

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

func TestClassify(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want FailureKind
	}{
		{"deadline", fmt.Errorf("wrap: %w", context.DeadlineExceeded), FailTimeout},
		{"net timeout", &net.OpError{Err: timeoutErr{}}, FailTimeout},
		{"connection refused", errors.New("dial tcp: connection refused"), FailNetwork},
		{"google 401", genai.APIError{Code: 401}, FailInvalidKey},
		{"google 403", genai.APIError{Code: 403}, FailInvalidKey},
		{"google 400 bad key", genai.APIError{Code: 400, Message: "API key not valid. Please pass a valid API key."}, FailInvalidKey},
		{"google 400 other", genai.APIError{Code: 400, Message: "bad request"}, FailOther},
		{"google 404", genai.APIError{Code: 404}, FailModelNotFound},
		{"google 429", genai.APIError{Code: 429}, FailRateLimited},
		{"google 500", genai.APIError{Code: 500}, FailOther},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Classify(tt.err)
			if f.Kind != tt.want || f.Message == "" {
				t.Fatalf("kind = %s, want %s", f.Kind, tt.want)
			}
		})
	}
	// A Failure passes through unchanged.
	orig := Classify(context.DeadlineExceeded)
	if Classify(fmt.Errorf("x: %w", orig)) != orig {
		t.Fatal("Failure not preserved")
	}
}
