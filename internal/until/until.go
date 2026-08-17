package until

import (
	"context"
	"time"
)

// WaitUntil waits until ctx deadline or cancel.
func WaitUntil(ctx context.Context) error {
	d, ok := ctx.Deadline()
	if !ok {
		<-ctx.Done()
		return ctx.Err()
	}
	// Use a timer plus a select on ctx.Done() so an early
	// cancellation returns immediately instead of sleeping
	// until the deadline.
	t := time.NewTimer(time.Until(d))
	defer t.Stop()
	select {
	case <-t.C:
		// The deadline elapsed. ctx.Err() should be
		// DeadlineExceeded, but our timer and the context's
		// internal deadline timer race, so it may not be set
		// yet — fall back to the canonical value.
		if err := ctx.Err(); err != nil {
			return err
		}
		return context.DeadlineExceeded
	case <-ctx.Done():
		return ctx.Err()
	}
}
