package until_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/deadline/internal/until"
)

// TestCancelBeforeDeadlineRegression guards against the old time.Sleep-based
// implementation, which ignored ctx cancellation and slept until the deadline.
func TestCancelBeforeDeadlineRegression(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	done := make(chan error, 1)
	go func() { done <- until.WaitUntil(ctx) }()

	// Cancel well before the 1h deadline; WaitUntil must return promptly.
	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WaitUntil did not return promptly after cancel")
	}
}

// TestCancelNoDeadline ensures the no-deadline branch also returns on cancel.
func TestCancelNoDeadline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- until.WaitUntil(ctx) }()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WaitUntil did not return after cancel (no deadline)")
	}
}

// TestDeadlineExpires ensures WaitUntil returns DeadlineExceeded when the
// deadline elapses without cancellation.
func TestDeadlineExpires(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	start := time.Now()
	err := until.WaitUntil(ctx)
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("WaitUntil slept too long: %v", elapsed)
	}
}
