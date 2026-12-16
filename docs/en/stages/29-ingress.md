# 29-ingress · Route an HTTP request through Traefik

Previous · [`stage-28-local-storage`](28-local-storage.md) · Retain PVC data across Pod replacement

Use Go 1.26.12+ and Make. Check out `stage-29-ingress`.

## Why this change matters

Several HTTP applications can share one entry point. A controller translates the requested host and path into a backend selection.

```mermaid
flowchart LR
    Ingress --> Traefik
    Client --> ClusterIP --> Traefik
    Traefik --> EndpointSlice --> Origin
```

## Follow the code

[manifests/traefik.yaml](../../../manifests/traefik.yaml) · The deployment starts Traefik on port 8000. Its Service exposes port 80. The IngressClass selects the controller, which reads Ingress objects and EndpointSlices with its own service account.

## Run and observe

```sh
make lab-setup
sh scripts/cache-all.sh
make verify
```

The script sends Host lesson.test through the Service IP and reads the nginx welcome page. ingress=ok also requires an HTTP 404 for unknown.test.

## Failure experiment

```sh
sh tests/addons.sh ingress
```

Run this focused test as root in the Linux lab directory with bin on PATH. Change only the first Host header in scripts/ingress.sh and the route check should fail.

## Compare with upstream

[manifests/traefik.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/traefik.yaml) · Upstream installs two Helm charts. Here a compact manifest enables the Kubernetes Ingress provider only. TLS automation and custom routing resources are omitted.

## Exercises

### Warm-up

Locate the listening port.

Hint · See entrypoints.web.

### Experiment

Why use a Host header?

Hint · Look for a public DNS record.

### Challenge

Add a second backend.

Hint · Create another Service and host rule.

[Reference answers](../exercises/29-ingress.md)

Next · [`stage-30-servicelb`](30-servicelb.md) · Expose a LoadBalancer Service with the cloud controller
