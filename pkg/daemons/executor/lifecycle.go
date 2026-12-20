package executor

import (
	"context"
	"fmt"
	"io"
	"sync"
)

func Run(ctx context.Context, w io.Writer, names []string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var mu sync.Mutex
	var first error
	log := func(state, name string) {
		mu.Lock()
		defer mu.Unlock()
		if _, err := fmt.Fprintln(w, state, name); err != nil && first == nil {
			first = err
			cancel()
		}
	}

	var wg sync.WaitGroup
	for _, name := range names {
		wg.Go(func() {
			log("start", name)
			<-ctx.Done()
			log("end", name)
		})
	}
	wg.Wait()
	return first
}
