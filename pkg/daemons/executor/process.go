package executor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

type Command struct {
	Binary string
	Args   []string
	Probe  func(context.Context) error
}

type Process struct {
	*Mock
	Commands map[string]Command
}

func (p *Process) Run(ctx context.Context, name string, ready func()) error {
	spec, ok := p.Commands[name]
	if !ok {
		return p.Mock.Run(ctx, name, ready)
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	binary := filepath.Join(filepath.Dir(self), spec.Binary)
	run, stop := context.WithCancel(ctx)
	defer stop()
	cmd := exec.CommandContext(run, binary, spec.Args...)
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(self)+":"+os.Getenv("PATH"))
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 8 * time.Second
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	deadline, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	var last error
	for {
		select {
		case err := <-done:
			return fmt.Errorf("exit before readiness: %v", err)
		case <-deadline.Done():
			stop()
			<-done
			return fmt.Errorf("waiting for %s: %w (last probe: %v)", name, deadline.Err(), last)
		case <-ticker.C:
			if last = spec.Probe(deadline); last != nil {
				continue
			}
			if err := p.log("ready", name); err != nil {
				stop()
				<-done
				return err
			}
			ready()
			err := <-done
			p.log("stopped", name)
			return err
		}
	}
}
