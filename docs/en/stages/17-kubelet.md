# 17-kubelet · Register a node and start a host-network Pod

Previous · [`stage-16-containerd`](16-containerd.md) · Inspect the running container runtime through CRI

Use Go 1.26.12+ and Make. Check out `stage-17-kubelet`.

## Why this change matters

Complete the image cache steps in the README first. We need to distinguish a real container from a scheduler binding. A host-network Pod can run before a CNI network is configured.

```mermaid
flowchart LR
    API --> kubelet
    kubelet --> CRI
    CRI --> containerd
    containerd --> witness
```

## Follow the code

[pkg/daemons/agent/agent.go](../../../pkg/daemons/agent/agent.go) · Kubelet writes a system:node identity and a configuration pointing to the local CRI socket. Both runtime and kubelet use systemd cgroups. The Pod directly names local, skips token mounts and runs sleep with imagePullPolicy Never.

## Run and observe

```sh
make lab-setup
make verify
```

Expect a containerd:// ID after Ready, followed by Pod deletion. The Node itself may be NotReady because there is no Pod network yet. The experiment also works with swap enabled.

## Failure experiment

```sh
make test-integration
```

Integration tests include a busy listener. To observe a runtime failure in the lab, replace the image tag in a demo copy with an uncached tag. Expect ErrImageNeverPull.

## Compare with upstream

[pkg/daemons/agent/agent.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/agent/agent.go) · Upstream assembles a larger kubelet configuration. Here we keep the runtime socket, identity, serving address and lab directories explicit.

## Exercises

### Warm-up

Find the node identity.

Hint · Inspect the generated client.

### Experiment

Shorten the container lifetime.

Hint · Edit the command.

### Challenge

Prove the scheduler is bypassed.

Hint · Check nodeName.

[Reference answers](../exercises/17-kubelet.md)

Next · [`stage-18-cni`](18-cni.md) · Connect a Pod to a local network
