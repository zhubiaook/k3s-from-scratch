# 14-controller-manager · Observe a controller reconcile replicas

Previous · [`stage-13-kubeconfig`](13-kubeconfig.md) · Query the API with kubectl and generated credentials

Use Go 1.26.12+ and Make. Check out `stage-14-controller-manager`.

## Why this change matters

An API write stores intent. A controller compares that intent with the objects it watches and creates missing resources.

```mermaid
flowchart LR
    Deployment --> controller
    controller --> ReplicaSet
    ReplicaSet --> PodA
    ReplicaSet --> PodB
```

## Follow the code

[pkg/daemons/control/controller.go](../../../pkg/daemons/control/controller.go) · Component creates a system:kube-controller-manager identity and enables individual service accounts. Process waits for its health endpoint. The demo waits for the default service account before creating the deployment.

## Run and observe

```sh
make build
make demo
```

Expect two different pod/lesson names. The Deployment controller manages a ReplicaSet, whose controller creates Pods. No image is pulled at this stage.

## Failure experiment

```sh
./bin/k3s kubectl --kubeconfig=.local/k3s/admin.kubeconfig wait --for=condition=Available deployment/lesson --timeout=3s
```

Run the failure command while make run is active and after creating the deployment as in scripts/demo.sh. It times out because no node can start either replica.

## Compare with upstream

[pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go) · Upstream supports multiple servers and leader election. This single-controller lab disables election and uses an independent proxy CA for aggregated API identity.

## Exercises

### Warm-up

List the intermediate owner.

Hint · Query ReplicaSets.

### Experiment

Scale to three replicas.

Hint · Change desired state.

### Challenge

Observe automatic replacement.

Hint · Delete one Pod.

[Reference answers](../exercises/14-controller-manager.md)

Next · [`stage-15-scheduler`](15-scheduler.md) · Trace a scheduling decision with a test node
