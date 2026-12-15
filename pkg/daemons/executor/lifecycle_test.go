package executor

import (
	"errors"
	"io"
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
