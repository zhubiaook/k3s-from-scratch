# 27-coredns · Resolve a Service name from a Pod

Previous · [`stage-26-manifests`](26-manifests.md) · Reconcile manifests and install a Helm chart

Use Go 1.26.12+ and Make. Check out `stage-27-coredns`.

## Why this change matters

Service IPs are allocated dynamically. A stable name lets clients discover the current address through a cluster resolver.

```mermaid
flowchart LR
    Pod --> DNSService
    DNSService --> CoreDNS
    CoreDNS --> APIServer
    APIServer --> EndpointSlices
```

## Follow the code

[manifests/coredns.yaml](../../../manifests/coredns.yaml) · The kubelet writes 10.43.0.10 into Pod DNS configuration. The kube-dns Service forwards queries to CoreDNS, whose service account watches Services and EndpointSlices. The resolver script compares the answer with the API.

## Run and observe

```sh
make lab-setup
sh scripts/cache-all.sh
make verify
```

Cache all images from the development host first. Look for Address: 10.43.0.1 and dns=ok from the resolver Pod.

## Failure experiment

```sh
make lab-up
make lab-status
```

On a fresh lab without the CoreDNS archive, status shows an image error. Run make lab-down, cache the image and restart. Pods use Never for reproducibility.

## Compare with upstream

[manifests/coredns.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/coredns.yaml) · The upstream manifest is adapted for one IPv4 domain with a static empty NodeHosts file. External DNS depends on routing to the host resolvers.

## Exercises

### Warm-up

Which port accepts queries?

Hint · Inspect the Service.

### Experiment

Resolve a second name.

Hint · Query kube-dns.kube-system.svc.cluster.local.

### Challenge

Explain why a host loopback resolver is unsuitable.

Hint · Find resolver in the kubelet configuration code.

[Reference answers](../exercises/27-coredns.md)

Next · [`stage-28-local-storage`](28-local-storage.md) · Retain PVC data across Pod replacement
