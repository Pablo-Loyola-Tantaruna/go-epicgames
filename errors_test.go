package epicgames

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRateLimitErrorWithoutAnswer(t *testing.T) {
	for _, tt := range []struct {
		name  string
		cause error
	}{{"no cause", nil}, {"with cause", context.DeadlineExceeded}} {
		t.Run(tt.name, func(t *testing.T) {
			err := &RateLimitError{
				Call: "read library", Waited: 2 * time.Second,
				RetryAfter: 5 * time.Second, Cause: tt.cause,
			}
			if !errors.Is(err, ErrRateLimited) {
				t.Fatal("rate limit sentinel not matched")
			}
			if errors.Is(err, ErrSignInAgain) || errors.Is(err, ErrUnexpectedAnswer) {
				t.Fatal("missing answer matched an unrelated sentinel")
			}
			var answer *Error
			if errors.As(err, &answer) {
				t.Fatalf("missing answer matched %T: %v", answer, answer)
			}
			if tt.cause != nil && !errors.Is(err, tt.cause) {
				t.Fatal("context error not matched")
			}
			for _, child := range err.Unwrap() {
				if child == nil {
					t.Fatal("Unwrap returned nil child")
				}
			}
			got := err.Error()
			if !strings.Contains(got, "rate limited") || !strings.Contains(got, "2s") || !strings.Contains(got, "5s") || strings.Contains(got, "(status ") {
				t.Fatalf("unexpected error message: %s", got)
			}
		})
	}
}

func TestRateLimitErrorWithAnswerAndCause(t *testing.T) {
	answer := &Error{Status: 429}
	err := &RateLimitError{Answer: answer, Cause: context.Canceled}
	var found *Error
	if !errors.As(err, &found) || found != answer {
		t.Fatal("original answer not available in error chain")
	}
	if !errors.Is(err, ErrRateLimited) || !errors.Is(err, context.Canceled) {
		t.Fatal("rate limit or context error not matched")
	}
	if !strings.Contains(err.Error(), "(status 429)") {
		t.Fatalf("answer's status missing: %s", err)
	}
}

func TestZeroRateLimitErrorMessage(t *testing.T) {
	err := &RateLimitError{}
	if got := err.Error(); !strings.Contains(got, "rate limited") || strings.Contains(got, "(status ") {
		t.Fatalf("unexpected message: %s", got)
	}
}
