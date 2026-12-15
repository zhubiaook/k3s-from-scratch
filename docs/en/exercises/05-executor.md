# Gate startup on component readiness

## Warm-up

Read `append(control.Components(), agent.Components()...)`. The next item is containerd.

## Experiment

Use `return io.ErrUnexpectedEOF` in the store branch. Assert only store started.

## Challenge

Add `case <-time.After(time.Second): cancel(fmt.Errorf("%s readiness timeout", name))`. A test executor should wait for cancellation without calling ready.

[← 05-executor](../stages/05-executor.md)
