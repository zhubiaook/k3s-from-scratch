# 19-flannel · Inspect Flannel subnet allocation and routes

Previous · [`stage-18-cni`](18-cni.md) · Connect a Pod to a local network

Use Go 1.26.12+ and Make. Check out `stage-19-flannel`.

## Why this change matters

A fixed subnet would give multiple nodes overlapping addresses. Let the node controller allocate a PodCIDR and ask Flannel to manage the overlay.

```mermaid
flowchart LR
    Node --> PodCIDR
    PodCIDR --> Flannel
    Flannel --> VXLAN
    Flannel --> lease
    lease --> CNI
```

## Follow the code

[pkg/agent/flannel/flannel.go](../../../pkg/agent/flannel/flannel.go) · The tools/flanneld program registers the real VXLAN backend using the Kubernetes subnet manager. Command waits for subnet.env. parseLease masks the gateway address to derive the subnet and passes the advertised MTU to the bridge plugin.

## Run and observe

```sh
make lab-setup
make verify
```

Check FLANNEL_SUBNET, FLANNEL_MTU and the flannel.1 interface. On our Ubuntu host the gateway was 10.42.0.1/24 and the Pod received 10.42.0.2. A single node has no remote VXLAN peer to route to.

## Failure experiment

```sh
go test -run TestFlannelLease -v ./pkg/agent/flannel
```

The lease test checks an empty file and a valid gateway. An incomplete lease must not publish an invalid CNI config.

## Compare with upstream

[pkg/agent/flannel/flannel.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/flannel/flannel.go) · Upstream embeds several backends. This helper imports only VXLAN and uses a lab admin config. It omits outbound masquerading.

## Exercises

### Warm-up

Identify the network prefix.

Hint · Mask the gateway.

### Experiment

Inspect the tunnel.

Hint · Use iproute2.

### Challenge

Test lease parsing on another network.

Hint · Use a different third octet.

[Reference answers](../exercises/19-flannel.md)

Next · [`stage-20-kube-proxy`](20-kube-proxy.md) · Reach a workload through a Service
