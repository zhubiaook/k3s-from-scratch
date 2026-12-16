# 09-bootstrap · Initialize and reload cluster bootstrap data

Previous · [`stage-08-token`](08-token.md) · Accept valid tokens and reject invalid ones

Use Go 1.26.12+ and Make. Check out `stage-09-bootstrap`.

## Why this change matters

If each restart generated a new cluster ID, a worker could silently join a different cluster. Persist the network ranges and authority fingerprint with that ID.

```mermaid
flowchart LR
    CA --> Load
    Load --> disk
    Load --> config
    config --> agent
```

## Follow the code

[pkg/bootstrap/bootstrap.go](../../../pkg/bootstrap/bootstrap.go) · Load initializes bootstrap.json only when absent. It compares the stored fingerprint with SHA-256 of the CA PEM before returning existing state. The protected handler encodes this public subset as JSON.

## Run and observe

```sh
make build
make demo
go test -v ./pkg/bootstrap
```

The demo returns clusterID, caHash and two CIDRs. Each demo uses a new directory. TestReload reuses a single directory.

## Failure experiment

```sh
go test -v ./pkg/bootstrap -run TestReload
```

The test swaps the authority after a successful reload. Load must reject the mismatch.

## Compare with upstream

[pkg/bootstrap/bootstrap.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/bootstrap/bootstrap.go) · Upstream also transports protected server bootstrap files. The lab keeps private keys local and returns only cluster metadata.

## Exercises

### Warm-up

Find both address ranges.

Hint · Check State creation.

### Experiment

Observe two cluster IDs.

Hint · Compare fresh directories.

### Challenge

Ensure corrupt JSON survives a failed load.

Hint · Write a truncated object.

[Reference answers](../exercises/09-bootstrap.md)

Next · [`stage-10-registration`](10-registration.md) · Register an agent and verify node identity
