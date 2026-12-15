package executor

import (
	"context"
	"errors"
	"fmt"

	"sync"
)

// Executor signals readiness exactly once and runs until cancellation or failure.
type Executor interface {
	Run(context.Context, string, func()) error
}

// Supervise starts a dependency-ordered list. A worker's early exit cancels
// waiting dependents and joins all workers before returning its cause.
func Supervise(parent context.Context, ex Executor, names []string) error {
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	var workers sync.WaitGroup
	for _, name := range names {
		if ctx.Err() != nil {
			break
		}
		ready := make(chan struct{})
		workers.Go(func() {
			err := ex.Run(ctx, name, func() { close(ready) })
			if ctx.Err() == nil {
				if err == nil {
					err = errors.New("unexpected exit")
				}
				cancel(fmt.Errorf("%s: %w", name, err))
			}
		})
		select {
		case <-ready:
		case <-ctx.Done():
		}
	}
	workers.Wait()
	if parent.Err() != nil {
		return nil
	}
	return context.Cause(ctx)
}
