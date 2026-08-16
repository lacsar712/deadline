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
	time.Sleep(time.Until(d))
	return ctx.Err()
}
