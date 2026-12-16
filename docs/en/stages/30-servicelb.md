# 30-servicelb · Expose a LoadBalancer Service with the cloud controller

Previous · [`stage-29-ingress`](29-ingress.md) · Route an HTTP request through Traefik

Use Go 1.26.12+ and Make. Check out `stage-30-servicelb`.

## Why this change matters

A bare Linux lab has no cloud load balancer API. A node port mapping and a per-node forwarding Pod can expose the requested Service port.

```mermaid
flowchart LR
    LoadBalancer --> Controller --> DaemonSet
    DaemonSet --> HostPort
    HostPort --> ClusterIP --> Backend
    Controller --> Status
```

## Follow the code

[pkg/cloudprovider/servicelb.go](../../../pkg/cloudprovider/servicelb.go) · The supervised controller lists Services every two seconds. desired assigns the Service UID as owner and creates a container per port. Ready Pod host addresses populate status. Context cancellation stops polling.

## Run and observe

```sh
make lab-setup
sh scripts/cache-all.sh
make verify
```

On a dedicated lab with TCP 18088 free, the script obtains the published IP, requests its port and waits for the DaemonSet to disappear. Look for servicelb=ok.

## Failure experiment

```sh
go test -v ./pkg/cloudprovider -run TestServicePorts
```

A mismatched protocol or missing owner makes the test fail. A busy host port can leave the forwarding Pod pending. Check its scheduling events.

## Compare with upstream

[pkg/cloudprovider/servicelb.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cloudprovider/servicelb.go) · This compact cloud controller implements the load balancer role for default-class IPv4 Services using Cluster traffic policy. It omits node pools and cloud instance discovery. The lab allows namespaced IPv4 forwarding and gives the helper NET_ADMIN.

## Exercises

### Warm-up

Which IP is published?

Hint · Read syncService.

### Experiment

Map two different protocols.

Hint · Inspect TestServicePorts.

### Challenge

Why include a UID?

Hint · Recreate the Service with the same name.

[Reference answers](../exercises/30-servicelb.md)

Next · [`stage-31-metrics`](31-metrics.md) · Read resource usage from Metrics Server
