# 02-architecture · Trace simulated control plane and node startup

Previous · [`stage-01-cli`](01-cli.md) · Run server and agent commands

Use Go 1.26.12+ and Make. Check out `stage-02-architecture`.

## Why this change matters

A single machine can both schedule and run a workload. Compare the component lists before deciding whether the two roles are mutually exclusive.

```mermaid
flowchart LR
    server --> control.Server
    server --> agent.Run
    worker --> agent.Run
```

## Follow the code

[pkg/server/server.go](../../../pkg/server/server.go) · StartServer sequences control.Server and agent.Run. The worker command skips control.Server. Both routes pass the writer through unchanged, so the trace is also testable.

## Run and observe

```sh
make build
./bin/k3s server
./bin/k3s agent
```

Only server prints mock control=kube-apiserver. Both print mock node=kubelet. All seven component names stand for future work.

## Failure experiment

```sh
./bin/k3s agent > .local-worker.log
grep control= .local-worker.log
rm .local-worker.log
```

The grep exits 1 because a standalone agent cannot supply its own API. A join address will eventually connect it to a server.

## Compare with upstream

[pkg/cli/server/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cli/server/server.go) · The upstream server CLI can disable the local agent. Our coordinator always includes it and runs a synchronous trace.

## Exercises

### Warm-up

Count node components for each role.

Hint · Filter mock node.

### Experiment

Add a mock network component to both paths.

Hint · Find the shared list.

### Challenge

Make the local worker optional without changing standalone behavior.

Hint · Branch in StartServer.

[Reference answers](../exercises/02-architecture.md)

Next · [`stage-03-lifecycle`](03-lifecycle.md) · Cancel concurrent tasks and shut down cleanly
