# 24-multi-node · Join a second node and test cross-node Pod traffic

Previous · [`stage-23-tunnel`](23-tunnel.md) · Verify a reverse tunnel between server and agent

Use Go 1.26.12+ and Make. Check out `stage-24-multi-node`.

## Why this change matters

A registered name alone cannot run a Pod. Build the same node stack on each side and give each kubelet its own address and client identity.

```mermaid
flowchart LR
    Server --> CA
    CA --> Agent
    Agent --> Kubelet
    Kubelet --> CRI
    LocalPod --> VXLAN --> RemotePod
```

## Follow the code

[pkg/agent/run.go](../../../pkg/agent/run.go) · Configure wires the four commands. Join saves signed credentials. An errgroup owns the worker and reverse connection and cancels both on exit. The lab uses nsenter for networking and separate systemd slices so kubelets cannot reap sibling cgroups.

## Run and observe

```sh
make lab-setup
make verify
make lab-up SERVERS=1 AGENTS=2
make lab-status
make lab-down
```

On a dedicated Ubuntu lab host with the two cached images, look for two different 10.42 subnets and cross-node-http=ok. The persistent lab shows three Ready nodes. Stop it before running verify. Down preserves data.

## Failure experiment

```sh
go test -v ./pkg/clientaccess -run TestWorkerIdentity
```

An invalid IP must fail before credentials are issued. Confirm the worker has no tls/ca.key.

## Compare with upstream

[pkg/agent/run.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/run.go) · The course sends signed client bundles over authenticated TLS. Upstream has additional bootstrap and renewal paths. A single physical host shares the kernel and failure domain.

## Exercises

### Warm-up

Find the remote Pod.

Hint · Read cross-node.sh.

### Experiment

Trace the first hop.

Hint · Read ip route get output.

### Challenge

Reverse the traffic.

Hint · Swap the two nodeName values.

[Reference answers](../exercises/24-multi-node.md)

Next · [`stage-25-network-policy`](25-network-policy.md) · Verify allowed and denied traffic
