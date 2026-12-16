# 13-kubeconfig · Query the API with kubectl and generated credentials

Previous · [`stage-12-apiserver`](12-apiserver.md) · Start a real Kubernetes API server and check readiness

Use Go 1.26.12+ and Make. Check out `stage-13-kubeconfig`.

## Why this change matters

The join token authorizes registration. Kubernetes has a separate identity system. We issue an administrator certificate for a disposable lab.

```mermaid
flowchart LR
    CA --> admin
    admin --> kubeconfig
    kubeconfig --> kubectl
    kubectl --> API
    API --> Kine
```

## Follow the code

[pkg/clientaccess/kubeconfig.go](../../../pkg/clientaccess/kubeconfig.go) · WriteConfig embeds the CA, client certificate and private key in a mode 0600 file. The kubectl command forwards arguments and respects KUBECONFIG. Its fallback is .local/k3s/admin.kubeconfig.

## Run and observe

```sh
make build
make demo
go test -v ./pkg/clientaccess
```

Expect configmap/lesson created and blue. The demo sets KUBECONFIG to a fresh directory, writes a real object and reads its data through JSONPath.

## Failure experiment

```sh
KUBECONFIG=/dev/null ./bin/k3s kubectl --server=https://127.0.0.1:1 get namespaces
```

The explicit server overrides the cluster endpoint. A connection failure precedes authentication. Do not use an unrelated personal kubeconfig for the lab.

## Compare with upstream

[pkg/clientaccess/kubeconfig.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/clientaccess/kubeconfig.go) · Upstream has helpers for multiple clients. This stage uses a dedicated admin identity. Keep the file private because it grants full lab access.

## Exercises

### Warm-up

List namespaces in a running lab.

Hint · Specify the file.

### Experiment

Change the example color.

Hint · Edit both assertions.

### Challenge

Verify API persistence.

Hint · Reuse the data directory.

[Reference answers](../exercises/13-kubeconfig.md)

Next · [`stage-14-controller-manager`](14-controller-manager.md) · Observe a controller reconcile replicas
