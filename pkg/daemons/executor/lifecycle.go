package executor

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
)

// Executor signals readiness exactly once and runs until cancellation or failure.
type Executor interface {
	Run(context.Context, string, func()) error
}

type Mock struct {
	Writer io.Writer
	mu     sync.Mutex
}

func (m *Mock) log(state, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, err := fmt.Fprintln(m.Writer, state, name)
	return err
}

func (m *Mock) Run(ctx context.Context, name string, ready func()) error {
	if err := m.log("mock", name); err != nil {
		return err
	}
	ready()
	<-ctx.Done()
	return m.log("stopped", name)
}

func Run(ctx context.Context, w io.Writer, names []string) error {
	return Supervise(ctx, &Mock{Writer: w}, names)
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
