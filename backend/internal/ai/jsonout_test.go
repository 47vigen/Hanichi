package ai

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestExtractJSON(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{`{"a":1}`, `{"a":1}`, true},
		{"```json\n{\"a\": {\"b\": \"}\"}}\n```", "{\"a\": {\"b\": \"}\"}}", true},
		{"Sure! Here you go:\n{\"a\":\"x \\\" }\"}\nHope it helps {", "{\"a\":\"x \\\" }\"}", true},
		{"{ broken {\"a\":1}", `{"a":1}`, true},
		{"no json here", "", false},
		{`{"a":`, "", false},
	}
	for _, c := range cases {
		got, ok := ExtractJSON(c.in)
		if ok != c.ok || got != c.want {
			t.Errorf("ExtractJSON(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

type scripted struct {
	replies []any // string or error
	reqs    []Request
}

func (s *scripted) Complete(_ context.Context, _ uuid.UUID, _ Tier, r Request) (Response, error) {
	s.reqs = append(s.reqs, r)
	if len(s.reqs) > len(s.replies) {
		return Response{}, errors.New("unexpected call")
	}
	switch v := s.replies[len(s.reqs)-1].(type) {
	case error:
		return Response{}, v
	case string:
		return Response{Text: v}, nil
	case Response:
		return v, nil
	}
	panic("bad script")
}

type item struct {
	N int `json:"n"`
}

func validPositive(v *item) error {
	if v.N <= 0 {
		return errors.New("n must be positive")
	}
	return nil
}

func TestCompleteJSON(t *testing.T) {
	ctx := context.Background()
	u := uuid.New()

	t.Run("cut-off answer is retried with a bigger budget, not echoed", func(t *testing.T) {
		s := &scripted{replies: []any{Response{Text: `{"n": `, Truncated: true}, `{"n": 4}`}}
		v, err := CompleteJSON(ctx, s, u, Strong, Request{User: "q", JSON: &JSONSchema{Name: "x"}}, validPositive)
		if err != nil || v.N != 4 || len(s.reqs) != 2 {
			t.Fatalf("v=%+v err=%v calls=%d", v, err, len(s.reqs))
		}
		if s.reqs[1].MaxTokens != JSONMaxTokens*2 || s.reqs[1].User != "q" {
			t.Fatalf("retry request = %+v", s.reqs[1])
		}
	})

	t.Run("cut off twice is an invalid output", func(t *testing.T) {
		cut := Response{Text: `{"n": `, Truncated: true}
		s := &scripted{replies: []any{cut, cut}}
		_, err := CompleteJSON(ctx, s, u, Strong, Request{User: "q", JSON: &JSONSchema{Name: "x"}}, validPositive)
		var inv *InvalidOutputError
		if !errors.As(err, &inv) || !strings.Contains(inv.Reason, "cut off") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("first answer is fine", func(t *testing.T) {
		s := &scripted{replies: []any{"```json\n{\"n\": 3}\n```"}}
		v, err := CompleteJSON(ctx, s, u, Strong, Request{User: "q", JSON: &JSONSchema{Name: "x"}}, validPositive)
		if err != nil || v.N != 3 || len(s.reqs) != 1 {
			t.Fatalf("v=%+v err=%v calls=%d", v, err, len(s.reqs))
		}
		if s.reqs[0].MaxTokens != JSONMaxTokens {
			t.Errorf("max tokens = %d", s.reqs[0].MaxTokens)
		}
	})
	t.Run("one repair with the error", func(t *testing.T) {
		s := &scripted{replies: []any{"not json at all", `{"n": 2}`}}
		v, err := CompleteJSON(ctx, s, u, Strong, Request{User: "q"}, validPositive)
		if err != nil || v.N != 2 || len(s.reqs) != 2 {
			t.Fatalf("v=%+v err=%v calls=%d", v, err, len(s.reqs))
		}
		if r := s.reqs[1].User; !strings.Contains(r, "no complete JSON") || !strings.Contains(r, "not json at all") || !strings.HasPrefix(r, "q") {
			t.Errorf("repair prompt = %q", r)
		}
	})
	t.Run("semantic failure then repair", func(t *testing.T) {
		s := &scripted{replies: []any{`{"n": 0}`, `{"n": 5}`}}
		v, err := CompleteJSON(ctx, s, u, Strong, Request{User: "q"}, validPositive)
		if err != nil || v.N != 5 || !strings.Contains(s.reqs[1].User, "n must be positive") {
			t.Fatalf("v=%+v err=%v", v, err)
		}
	})
	t.Run("two bad answers are invalid output", func(t *testing.T) {
		s := &scripted{replies: []any{`{"n": 0}`, `{"n": -1}`, `{"n": 9}`}}
		_, err := CompleteJSON(ctx, s, u, Strong, Request{User: "q"}, validPositive)
		var inv *InvalidOutputError
		if !errors.As(err, &inv) || len(s.reqs) != 2 {
			t.Fatalf("err=%v calls=%d", err, len(s.reqs))
		}
	})
	t.Run("provider errors are not repaired", func(t *testing.T) {
		for _, e := range []error{ErrQuotaExceeded, ErrNotConfigured, &Failure{Kind: FailInvalidKey}} {
			s := &scripted{replies: []any{e}}
			if _, err := CompleteJSON(ctx, s, u, Strong, Request{User: "q"}, validPositive); !errors.Is(err, e) || len(s.reqs) != 1 {
				t.Errorf("%v: err=%v calls=%d", e, err, len(s.reqs))
			}
		}
	})
	t.Run("error in the repair call", func(t *testing.T) {
		s := &scripted{replies: []any{"nope", ErrQuotaExceeded}}
		if _, err := CompleteJSON(ctx, s, u, Strong, Request{User: "q"}, validPositive); !errors.Is(err, ErrQuotaExceeded) {
			t.Fatalf("err=%v", err)
		}
	})
}
