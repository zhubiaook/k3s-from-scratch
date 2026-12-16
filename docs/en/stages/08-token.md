# 08-token · Accept valid tokens and reject invalid ones

Previous · [`stage-07-pki`](07-pki.md) · Issue and verify TLS certificates

Use Go 1.26.12+ and Make. Check out `stage-08-token`.

## Why this change matters

TLS identifies the server. The server also needs evidence that the client may request cluster configuration.

```mermaid
flowchart LR
    agent --> TLS
    TLS --> Require
    Require --> config
```

## Follow the code

[pkg/clientaccess/token.go](../../../pkg/clientaccess/token.go) · Secret loads the persisted token or generates one. Require checks the Authorization header before dispatch. The demo trusts the public CA explicitly.

## Run and observe

```sh
make build
make demo
./bin/k3s server --token example --print-config
```

Look for authorized after pong. The config preview omits the token.

## Failure experiment

```sh
go test -v ./pkg/server -run TestAuthentication
```

Missing and wrong tokens must both yield 401. Only the correct token reaches the handler.

## Compare with upstream

[pkg/clientaccess/token.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/clientaccess/token.go) · K3s has secure token parsing and CA hashes. The lab distributes the CA separately and uses a simple bearer secret.

## Exercises

### Warm-up

Find the token file.

Hint · Trace Secret.

### Experiment

Test a wrong scheme.

Hint · Keep the value.

### Challenge

Test persistence.

Hint · Use t.TempDir.

[Reference answers](../exercises/08-token.md)

Next · [`stage-09-bootstrap`](09-bootstrap.md) · Initialize and reload cluster bootstrap data
