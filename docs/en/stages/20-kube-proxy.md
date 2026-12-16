# 20-kube-proxy · Reach a workload through a Service

Previous · [`stage-19-flannel`](19-flannel.md) · Inspect Flannel subnet allocation and routes

Use Go 1.26.12+ and Make. Check out `stage-20-kube-proxy`.

## Why this change matters

A Pod address changes when its sandbox is replaced. A Service gives the client one destination while kube-proxy updates forwarding rules.

```mermaid
flowchart LR
    client --> ClusterIP
    ClusterIP --> iptables
    iptables --> Pod
    EndpointSlice --> proxy
    proxy --> iptables
```

## Follow the code

[pkg/daemons/agent/agent.go](../../../pkg/daemons/agent/agent.go) · Proxy creates a system:kube-proxy client, selects iptables and waits for local health. The demo exposes a labeled Pod. EndpointSlice updates and kernel rule updates are asynchronous, so curl retries briefly.

## Run and observe

```sh
make lab-setup
make verify
```

Compare pod-ip in 10.42.0.0/16 and service-ip in 10.43.0.0/16. Both return nginx content. service-http=ok records the second request. Use a disposable host without another kube-proxy.

## Failure experiment

```sh
go test -v ./pkg/agent/flannel
```

The CNI test isolates address allocation. For a forwarding failure change the Service selector to a nonexistent label before curl. Pod HTTP still works while Service HTTP fails.

## Compare with upstream

[pkg/daemons/agent/agent.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/agent/agent.go) · Upstream supports configurable proxy flags. This lab fixes the iptables mode and disables automatic conntrack tuning.

## Exercises

### Warm-up

Find the Service target.

Hint · Read kubectl expose.

### Experiment

Inspect endpoints.

Hint · Pause before deleting the Service.

### Challenge

Expose a different client port.

Hint · Set targetPort explicitly.

[Reference answers](../exercises/20-kube-proxy.md)

Next · [`stage-21-single-node`](21-single-node.md) · Run Kubernetes as child processes and reach an application on one node
