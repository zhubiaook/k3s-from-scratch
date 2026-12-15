package executor

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"
)

type broken struct{}

func (broken) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestLogFailureCancelsSiblings(t *testing.T) {
	result := make(chan error, 1)
	go func() { result <- Run(t.Context(), broken{}, []string{"one", "two"}) }()
	select {
	case err := <-result:
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("workers did not stop")
	}
}

type gated struct {
	started chan string
	release chan struct{}
}

func (g gated) Run(ctx context.Context, name string, ready func()) error {
	g.started <- name
	if name == "store" {
		select {
		case <-g.release:
		case <-ctx.Done():
			return nil
		}
		ready()
		<-ctx.Done()
		return nil
	}
	return io.ErrUnexpectedEOF
}

func TestReadinessGate(t *testing.T) {
	g := gated{make(chan string, 3), make(chan struct{})}
	done := make(chan error, 1)
	go func() { done <- Supervise(t.Context(), g, []string{"store", "api", "scheduler"}) }()
	if got := <-g.started; got != "store" {
		t.Fatal(got)
	}
	select {
	case name := <-g.started:
		t.Fatal("premature start", name)
	case <-time.After(20 * time.Millisecond):
	}
	close(g.release)
	select {
	case err := <-done:
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("failure did not cancel workers")
	}
	if len(g.started) != 1 || <-g.started != "api" {
		t.Fatal("scheduler must not start after API failure")
	}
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
