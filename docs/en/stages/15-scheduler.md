# 15-scheduler · Trace a scheduling decision with a test node

Previous · [`stage-14-controller-manager`](14-controller-manager.md) · Observe a controller reconcile replicas

Use Go 1.26.12+ and Make. Check out `stage-15-scheduler`.

## Why this change matters

Controllers create Pods without a target. The scheduler selects a feasible Node and records the binding in the API. We can observe this decision before installing a runtime.

```mermaid
flowchart LR
    Pods --> Scheduler
    Node --> Scheduler
    Scheduler --> Binding
    Binding --> API
```

## Follow the code

[pkg/daemons/control/controller.go](../../../pkg/daemons/control/controller.go) · StartServer adds kube-scheduler after the manager. Its dedicated system identity watches unbound Pods. The demo creates a synthetic classroom Node, patches status with capacity and Ready, then removes the startup taint.

## Run and observe

```sh
make build
make demo
```

Expect classroom twice. Check spec.nodeName on both Pods. No kubelet is reporting container status, so a binding does not imply a running container.

## Failure experiment

```sh
go test -v ./pkg/daemons/executor -run TestReadinessGate
```

The gate test shows why an unavailable API prevents the scheduler from starting. For a scheduling failure remove the status patch in a copy of the demo. The binding wait should expire.

## Compare with upstream

[pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go) · The upstream scheduler is embedded. This command runs separately with leader election disabled. A synthetic Node replaces kubelet status only for this experiment.

## Exercises

### Warm-up

Locate the binding.

Hint · Inspect the output expression.

### Experiment

Make the node infeasible.

Hint · Set an impossible resource request.

### Challenge

Prove that Ready and Running differ.

Hint · Inspect Pod status.

[Reference answers](../exercises/15-scheduler.md)

Next · [`stage-16-containerd`](16-containerd.md) · Inspect the running container runtime through CRI
