# 18-cni · Connect a Pod to a local network

Previous · [`stage-17-kubelet`](17-kubelet.md) · Register a node and start a host-network Pod

Use Go 1.26.12+ and Make. Check out `stage-18-cni`.

## Why this change matters

Stage 17 shared the host network. To give a Pod its own address we need a virtual link, a gateway and an allocator. Use the dedicated Ubuntu host and cached images from the README.

```mermaid
flowchart LR
    kubelet --> CRI
    CRI --> bridge
    bridge --> IPAM
    IPAM --> Pod
```

## Follow the code

[pkg/agent/flannel/setup.go](../../../pkg/agent/flannel/setup.go) · WriteBridge creates a CNI list before containerd starts. The bridge plugin attaches a veth pair to course0 and host-local stores leases under the lab directory. The demo waits for a Ready node and lets the scheduler bind nginx.

## Run and observe

```sh
make lab-setup
make verify
```

Expect pod-ip=10.42.0.2 on a fresh lab and an nginx welcome page fetched directly from that address. The demo removes its bridge and restores the initial IPv4 forwarding setting.

## Failure experiment

```sh
go test -v ./pkg/agent/flannel
```

Change the expected subnet in the test. A mismatch fails before runtime startup. For a live comparison inspect the containerd logs without a CNI file on stage 17.

## Compare with upstream

[pkg/agent/flannel/setup_linux.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/flannel/setup_linux.go) · K3s derives network settings from Flannel. Here one fixed subnet makes the local CNI path visible before an overlay is introduced.

## Exercises

### Warm-up

Find the gateway.

Hint · Inspect course0 during the demo.

### Experiment

Check network separation.

Hint · Compare addresses.

### Challenge

Run a second nginx Pod.

Hint · Change metadata.name.

[Reference answers](../exercises/18-cni.md)

Next · [`stage-19-flannel`](19-flannel.md) · Inspect Flannel subnet allocation and routes
