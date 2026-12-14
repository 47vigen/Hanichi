package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// JSONMaxTokens is the default output budget of a structured call: strong models write long, Persian
	// answers, and reasoning models spend much of the budget thinking before they answer.
	JSONMaxTokens = 16384
	// JSONMaxTokensCap bounds the larger budget of a repair attempt after a cut-off answer.
	JSONMaxTokensCap = 65536
	// JSONCallTimeout bounds one model call of CompleteJSON; strong models are slow.
	JSONCallTimeout = 3 * time.Minute

	// repairEchoLimit caps how much of the rejected answer is sent back for repair.
	repairEchoLimit = 24_000
)

// Completer is the part of *Service that structured calls need.
type Completer interface {
	Complete(ctx context.Context, userID uuid.UUID, t Tier, req Request) (Response, error)
}

// InvalidOutputError means the model answered, twice, with something that is not usable.
// Reason is for logs only; it never contains the model's text.
type InvalidOutputError struct{ Reason string }

func (e *InvalidOutputError) Error() string { return "ai: invalid model output: " + e.Reason }

// ExtractJSON returns the first complete JSON object in text, tolerating prose and
// Markdown code fences around it. ok is false when there is none.
func ExtractJSON(text string) (string, bool) {
	start := strings.IndexByte(text, '{')
	for start >= 0 {
		if end, ok := objectEnd(text, start); ok {
			return text[start : end+1], true
		}
		next := strings.IndexByte(text[start+1:], '{')
		if next < 0 {
			break
		}
		start += 1 + next
	}
	return "", false
}

// objectEnd finds the brace that closes the object opened at text[start], skipping strings.
func objectEnd(text string, start int) (int, bool) {
	depth := 0
	inStr, esc := false, false
	for i := start; i < len(text); i++ {
		c := text[i]
		switch {
		case inStr:
			switch {
			case esc:
				esc = false
			case c == '\\':
				esc = true
			case c == '"':
				inStr = false
			}
		case c == '"':
			inStr = true
		case c == '{':
			depth++
		case c == '}':
			depth--
			if depth == 0 {
				return i, true
			}
		}
	}
	return 0, false
}

// parseJSON extracts, unmarshals and validates one model answer.
func parseJSON[T any](text string, validate func(*T) error) (T, error) {
	var v T
	raw, ok := ExtractJSON(text)
	if !ok {
		return v, errors.New("the reply contains no complete JSON object")
	}
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return v, fmt.Errorf("the JSON does not have the expected shape: %w", err)
	}
	if validate != nil {
		if err := validate(&v); err != nil {
			return v, err
		}
	}
	return v, nil
}

// CompleteJSON asks for a JSON object (req.JSON should be set), unmarshals it into T and
// runs validate. When the answer is unusable it makes ONE repair attempt that sends the
// problem back to the model. Both attempts go through c.Complete, so each counts against
// the quota. Provider errors (not configured, quota, *Failure) are returned as they are,
// without a repair attempt; an answer that stays unusable is an *InvalidOutputError.
//
// validate may normalise the value in place; its error text goes to the model, so it
// should be a short English description of what is wrong.
func CompleteJSON[T any](ctx context.Context, c Completer, userID uuid.UUID, tier Tier, req Request, validate func(*T) error) (T, error) {
	var zero T
	if req.MaxTokens <= 0 {
		req.MaxTokens = JSONMaxTokens
	}
	call := func(r Request) (Response, error) {
		cctx, cancel := context.WithTimeout(ctx, JSONCallTimeout)
		defer cancel()
		return c.Complete(cctx, userID, tier, r)
	}

	res, err := call(req)
	if err != nil {
		return zero, err
	}
	v, perr := parseJSON(res.Text, validate)
	if perr == nil {
		return v, nil
	}

	if res.Truncated {
		// Cut off at the token limit: echoing half an answer does not help; ask again with a bigger budget.
		retry := req
		retry.MaxTokens = min(req.MaxTokens*2, JSONMaxTokensCap)
		res, err = call(retry)
		if err != nil {
			return zero, err
		}
		v, perr = parseJSON(res.Text, validate)
		if perr != nil {
			if res.Truncated {
				return zero, &InvalidOutputError{Reason: "the reply was cut off at the token limit"}
			}
			return zero, &InvalidOutputError{Reason: perr.Error()}
		}
		return v, nil
	}

	prev := res.Text
	if len(prev) > repairEchoLimit {
		prev = prev[:repairEchoLimit] + "\n…(truncated)"
	}
	repair := req
	repair.User = req.User + "\n\n---\nYour previous reply was rejected: " + perr.Error() +
		"\n\nYour previous reply:\n" + prev +
		"\n\nReply again with the complete, corrected JSON object only — no commentary and no code fences."
	res, err = call(repair)
	if err != nil {
		return zero, err
	}
	v, perr2 := parseJSON(res.Text, validate)
	if perr2 != nil {
		return zero, &InvalidOutputError{Reason: perr2.Error()}
	}
	return v, nil
}
