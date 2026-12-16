# 26-manifests · Reconcile manifests and install a Helm chart

Previous · [`stage-25-network-policy`](25-network-policy.md) · Verify allowed and denied traffic

Use Go 1.26.12+ and Make. Check out `stage-26-manifests`.

## Why this change matters

Once the API is ready, ship cluster services as declarative resources. Compare a periodic apply loop with Helm release ownership.

```mermaid
flowchart LR
    Embed --> Stage
    Stage --> YAML --> Apply
    Stage --> Chart --> Helm
    Apply --> API
    Helm --> API
```

## Follow the code

[pkg/deploy/controller.go](../../../pkg/deploy/controller.go) · Stage writes defaults to the data directory under manifests. Run installs the chart at startup and reapplies top-level YAML files every five seconds. Cancellation stops the ticker and any active tool.

## Run and observe

```sh
go test ./pkg/deploy
make lab-setup
make verify
```

The Linux setup downloads and checks Helm 3.19.0. The demo checks course-chart in kube-system, deletes course-manifest and waits for manifest-recreated=ok.

## Failure experiment

```sh
go test -v ./pkg/deploy -run TestStage
```

The test writes custom.yaml between two staging passes. A blanket directory replacement would lose it. A malformed YAML file produces a reconcile error until corrected.

## Compare with upstream

[pkg/deploy/controller.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/deploy/controller.go) · Upstream tracks AddOn objects and HelmChart resources. Here Helm runs once per server start. Only plain manifests receive periodic drift repair. No automatic pruning.

## Exercises

### Warm-up

Locate the Helm value.

Hint · Open chart/values.yaml.

### Experiment

Change the managed value.

Hint · Edit course.yaml on the running lab host.

### Challenge

Why does removing YAML leave resources behind?

Hint · Inspect reconcile.

[Reference answers](../exercises/26-manifests.md)

Next · [`stage-27-coredns`](27-coredns.md) · Resolve a Service name from a Pod
