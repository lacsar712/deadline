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
	t := time.NewTimer(time.Until(d))
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return ctx.Err()
	}
}
