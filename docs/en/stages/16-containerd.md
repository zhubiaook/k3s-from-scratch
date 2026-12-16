# 16-containerd · Inspect the running container runtime through CRI

Previous · [`stage-15-scheduler`](15-scheduler.md) · Trace a scheduling decision with a test node

Use Go 1.26.12+ and Make. Check out `stage-16-containerd`.

## Why this change matters

A real runtime needs Linux namespaces and cgroups. Use a dedicated Ubuntu 24.04 AMD64 host with SSH, apt, systemd and root access. Substitute its address below. Install Skopeo on your development machine.

```mermaid
flowchart LR
    K3s --> containerd
    containerd --> CRI
    archives --> ctr
    ctr --> containerd
```

## Follow the code

[pkg/agent/containerd/containerd.go](../../../pkg/agent/containerd/containerd.go) · Command writes containerd v3 settings under the data directory. Version calls CRI over a Unix socket before ctr imports archives into k8s.io. The remote host needs no Docker Hub connection. lab-setup builds on the development host and extracts Ubuntu packages under /opt/k3s-from-scratch.

## Run and observe

```sh
export LAB_HOST=root@your-lab
make lab-setup
sh scripts/cache-image.sh registry.k8s.io/pause:3.10.1
sh scripts/cache-image.sh docker.io/library/nginx:1.27-alpine
make verify
```

Expect ready node=containerd and both image names. Use make test-e2e to repeat the remote validation while the persistent lab is stopped. make lab-up launches a separate persistent instance, make lab-status inspects it and make lab-down stops it.

## Failure experiment

```sh
go test -v ./pkg/agent/containerd -run TestPaths
```

Inspect the generated socket path in TestPaths. Temporarily change the expected name to observe a mismatch. A missing CNI config is expected at this stage because only the runtime is ready.

## Compare with upstream

[pkg/agent/containerd/containerd.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/containerd/containerd.go) · Upstream manages runtime templates and image watchers. Here a startup import and Ubuntu containerd 2.x provide the same lab boundary.

## Exercises

### Warm-up

Find the CRI namespace.

Hint · Inspect demo.sh.

### Experiment

Inspect the runtime.

Hint · Use a persistent lab.

### Challenge

Test an absent socket.

Hint · Call Version with a temporary path.

[Reference answers](../exercises/16-containerd.md)

Next · [`stage-17-kubelet`](17-kubelet.md) · Register a node and start a host-network Pod
