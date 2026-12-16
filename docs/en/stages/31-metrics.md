# 31-metrics · Read resource usage from Metrics Server

Previous · [`stage-30-servicelb`](30-servicelb.md) · Expose a LoadBalancer Service with the cloud controller

Use Go 1.26.12+ and Make. Check out `stage-31-metrics`.

## Why this change matters

Resource usage is time-dependent. The aggregated API exposes recent samples without persisting a time series in the Kubernetes store.

```mermaid
flowchart LR
    Kubectl --> Aggregator --> MetricsServer
    MetricsServer --> Kubelet --> Runtime
```

## Follow the code

[manifests/metrics-server-deployment.yaml](../../../manifests/metrics-server-deployment.yaml) · Metrics Server authenticates to the kubelet, verifies its certificate with the mounted CA and samples every 15 seconds. APIService delegates metrics.k8s.io requests to its Service.

## Run and observe

```sh
make lab-setup
sh scripts/cache-all.sh
make verify
```

The script waits for rollout and APIService availability. Observe CPU and memory for nodes and system Pods, followed by metrics=ok. Values vary between runs.

## Failure experiment

```sh
sh tests/addons.sh metrics
```

Run the focused test as root in the Linux lab directory with bin on PATH. Before two samples arrive, the readiness probe may report no metrics to serve. Persistent errors require checking kubelet addresses and certificates.

## Compare with upstream

[manifests/metrics-server/metrics-server-deployment.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/metrics-server/metrics-server-deployment.yaml) · Upstream manifests are adapted for cached images, internal IPs and the lab CA. No historical monitoring backend is installed.

## Exercises

### Warm-up

Which API is queried?

Hint · Inspect metrics.sh.

### Experiment

Explain the startup delay.

Hint · Consider CPU counters.

### Challenge

Separate the two TLS connections.

Hint · Read APIService and deployment flags.

[Reference answers](../exercises/31-metrics.md)

Next · [`stage-32-external-db`](32-external-db.md) · Share an external datastore across servers
