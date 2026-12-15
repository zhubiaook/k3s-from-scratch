package executor

import (
	"context"
	"fmt"
	"io"
	"sync"
)

// Run owns every component goroutine until its final log has been written.
func Run(ctx context.Context, w io.Writer, names []string) error {
	var workers sync.WaitGroup
	var lock sync.Mutex
	var first error
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	log := func(state, name string) {
		lock.Lock()
		defer lock.Unlock()
		if _, err := fmt.Fprintln(w, state, name); err != nil && first == nil {
			first = fmt.Errorf("log %s: %w", name, err)
			cancel()
		}
	}
	for _, name := range names {
		workers.Go(func() {
			log("mock", name)
			<-ctx.Done()
			log("stopped", name)
		})
	}
	workers.Wait()
	return first
}
