# 05-executor · Gate startup on component readiness

Previous · [`stage-04-configuration`](04-configuration.md) · Verify flag, environment and file precedence

Use Go 1.26.12+ and Make. Check out `stage-05-executor`.

## Why this change matters

Storage must accept requests before API startup. A component can signal readiness while continuing to run.

```mermaid
flowchart LR
    store --> API
    API --> controllers
    controllers --> scheduler
    scheduler --> node
```

## Follow the code

[pkg/daemons/executor/lifecycle.go](../../../pkg/daemons/executor/lifecycle.go) · Supervise waits for each worker to close a channel via ready. On early failure cancel records a cause and releases the coordinator. Wait joins workers already started.

## Run and observe

```sh
make build
make demo
go test -v ./pkg/daemons/executor -run TestReadinessGate
```

Startup follows the declared order while shutdown remains concurrent. The mock immediately declares readiness after logging.

## Failure experiment

```sh
go test ./pkg/daemons/executor -run TestReadinessGate -count=10
```

The test withholds storage readiness and then fails the API. A pass means the scheduler never started and storage was canceled.

## Compare with upstream

[pkg/daemons/executor/executor.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/executor/executor.go) · Upstream has typed component methods. We use one narrow interface and an ordered list to expose readiness before adding real adapters.

## Exercises

### Warm-up

Find the first worker after the scheduler.

Hint · Compare the concatenated lists.

### Experiment

Fail storage immediately.

Hint · Return before ready.

### Challenge

Bound a missing readiness signal.

Hint · Extend the select.

[Reference answers](../exercises/05-executor.md)

Next · [`stage-06-supervisor`](06-supervisor.md) · Reach the supervisor over HTTP
