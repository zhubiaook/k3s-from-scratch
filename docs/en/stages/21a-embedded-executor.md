# 21a-embedded-executor · Run the same workload with embedded Kubernetes commands and compare the result with stage 21

Previous · [`stage-21-single-node`](21-single-node.md) · Run Kubernetes as child processes and reach an application on one node

Use Go 1.26.12+ and Make. Check out `stage-21a-embedded-executor`.

## Why this change matters

Repeat the stage 21 workload with the same API arguments and readiness probes. The execution boundary changes. Five Kubernetes commands now share one process and one logging configuration.

```mermaid
flowchart LR
    K3s --> Embedded
    Embedded --> API
    Embedded --> controllers
    Embedded --> scheduler
    Embedded --> kubelet
    Embedded --> proxy
    K3s --> containerd
    K3s --> Flannel
```

## Follow the code

[pkg/executor/embed/embedded_linux.go](../../../pkg/executor/embed/embedded_linux.go) · Embedded selects a Cobra command, supplies the original flags and calls ExecuteContext. Each ready signal follows a real HTTP probe. Flannel and containerd still run as children. Cancellation gives embedded commands a bounded grace period because some workers live until process exit.

## Run and observe

```sh
make lab-setup
make verify
```

The demo rejects Kubernetes child processes, checks five embedded components, reads the Pod and Service responses and verifies replacement-http=ok. Compare the process tree with the preceding branch.

## Failure experiment

```sh
go test -run TestReadinessGate -v ./pkg/daemons/executor
```

The executor failure test still applies. To exercise startup failure, occupy 6444 on the isolated host and observe that readiness never advances to the controller manager.

## Compare with upstream

[pkg/executor/embed/embed.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/executor/embed/embed.go) · Upstream exposes typed methods for each embedded component. This lab reuses one command specification across execution modes.

## Exercises

### Warm-up

Count embedded commands.

Hint · Inspect the switch.

### Experiment

Find the external processes.

Hint · Inspect children on the lab.

### Challenge

Compare failure isolation.

Hint · Trace the cancellation boundary.

[Reference answers](../exercises/21a-embedded-executor.md)

Next · [`stage-22-load-balancer`](22-load-balancer.md) · Observe agent endpoint failover
