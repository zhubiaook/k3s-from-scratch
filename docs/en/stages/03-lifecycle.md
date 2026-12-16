# 03-lifecycle · Cancel concurrent tasks and shut down cleanly

Previous · [`stage-02-architecture`](02-architecture.md) · Trace simulated control plane and node startup

Use Go 1.26.12+ and Make. Check out `stage-03-lifecycle`.

## Why this change matters

A server command now remains active until interrupted. If main returned as soon as it launched workers, they would never finish their cleanup.

```mermaid
flowchart LR
    SIGTERM --> NotifyContext
    NotifyContext --> workers
    workers --> Wait
```

## Follow the code

[pkg/daemons/executor/lifecycle.go](../../../pkg/daemons/executor/lifecycle.go) · signal.NotifyContext cancels the root context. Each worker waits on Done and writes its stop event before returning. Wait joins all goroutines. A mutex serializes concurrent writes and protects the first error.

## Run and observe

```sh
make build
make demo
```

The demo sends TERM after seeing kubelet. Expect seven stop events for server and three for agent. Order can vary. Try Ctrl+C with make run.

## Failure experiment

```sh
go test -v ./pkg/daemons/executor -run TestLogFailure
```

The test supplies a closed writer. Logging fails, siblings receive cancellation and the test must finish within two seconds.

## Compare with upstream

[pkg/signals/signals.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/signals/signals.go) · Upstream centralizes signal handling in pkg/signals. Our entry point uses the standard library and owns the cancellation boundary.

## Exercises

### Warm-up

Count stops for a worker.

Hint · Look after role=agent.

### Experiment

Automatically stop after one second.

Hint · Derive a deadline.

### Challenge

Check per-component ordering without assuming global order.

Hint · Use string offsets.

[Reference answers](../exercises/03-lifecycle.md)

Next · [`stage-04-configuration`](04-configuration.md) · Verify flag, environment and file precedence
