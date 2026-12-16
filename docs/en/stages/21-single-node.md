# 21-single-node · Run Kubernetes as child processes and reach an application on one node

Previous · [`stage-20-kube-proxy`](20-kube-proxy.md) · Reach a workload through a Service

Use Go 1.26.12+ and Make. Check out `stage-21-single-node`.

## Why this change matters

A successful first response does not demonstrate reconciliation. This lab replaces a replica while keeping the same Service, then changes the desired replica count.

```mermaid
flowchart LR
    Kine --> API
    API --> controllers
    controllers --> scheduler
    scheduler --> kubelet
    kubelet --> containerd
    Flannel --> CNI
    Service --> proxy
    proxy --> nginx
```

## Follow the code

[pkg/server/server.go](../../../pkg/server/server.go) · StartServer constructs the complete command map. The executor now rejects missing components. scripts/demo.sh verifies Pod and Service access, creates a two-replica Deployment, deletes one Pod, waits for two ready replicas, then scales to one.

## Run and observe

```sh
make lab-setup
make verify
```

Compare the deleted name with the two remaining names. replacement-http=ok means nginx responded on the same Service before replacement, after recovery and after scaling. The standalone agent registers once and exits.

## Failure experiment

```sh
go test -run TestReadinessGate -v ./pkg/daemons/executor
```

The injected API failure blocks its dependents. The live experiment instead removes a Pod and relies on the controller to replace it.

## Compare with upstream

[pkg/server/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/server/server.go) · The upstream server normally runs Kubernetes commands in process. This branch intentionally keeps distinct child processes for inspection and later comparison.

## Exercises

### Warm-up

Find the desired count.

Hint · Read the scale command.

### Experiment

Observe the replacement.

Hint · Watch a Deployment.

### Challenge

Test Service identity.

Hint · Save the ClusterIP.

[Reference answers](../exercises/21-single-node.md)

Next · [`stage-21a-embedded-executor`](21a-embedded-executor.md) · Run the same workload with embedded Kubernetes commands and compare the result with stage 21
