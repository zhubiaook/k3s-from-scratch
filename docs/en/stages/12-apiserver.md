# 12-apiserver · Start a real Kubernetes API server and check readiness

Previous · [`stage-11-datastore`](11-datastore.md) · Persist data with Kine and SQLite across restarts

Use Go 1.26.12+ and Make. Check out `stage-12-apiserver`.

## Why this change matters

A running child process may still be installing resources. We wait for /readyz before starting anything that needs Kubernetes.

```mermaid
flowchart LR
    Supervisor --> Process
    Process --> API
    API --> Kine
    Kine --> SQLite
    Probe --> API
```

## Follow the code

[pkg/daemons/control/apiserver.go](../../../pkg/daemons/control/apiserver.go) · APIServer builds flags and a CA-backed probe. Process launches the sibling binary, polls over TLS and propagates early exits. Storage remains open until the child has exited. The tools module pins the fork and gives its command one signal setup path.

## Run and observe

```sh
make build
make demo
go test ./pkg/cluster -count=1
```

Allow time for the first Kubernetes build. Expect ready control=kube-apiserver and an independent ok from curl. Local port 6444 serves the API. The supervisor uses a different port. Endpoint reconciliation is disabled for this loopback lab.

## Failure experiment

```sh
./bin/k3s server --listen 127.0.0.1:6444
```

This deliberately places the supervisor on the API port. Binding fails and dependents must stay stopped. Retry with the default supervisor address.

## Compare with upstream

[pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go) · Upstream builds component flags and invokes an embedded executor. This branch isolates Kubernetes in a child process to make its lifetime observable.

## Exercises

### Warm-up

Check the component version.

Hint · Run the sibling executable.

### Experiment

Inspect each readiness check.

Hint · Use verbose output.

### Challenge

Test a missing component.

Hint · Use a copy of the launcher.

[Reference answers](../exercises/12-apiserver.md)

Next · [`stage-13-kubeconfig`](13-kubeconfig.md) · Query the API with kubectl and generated credentials
