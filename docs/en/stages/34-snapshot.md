# 34-snapshot · Restore cluster state from a snapshot

Previous · [`stage-33-embedded-etcd`](33-embedded-etcd.md) · Verify quorum and failover with embedded etcd

Use Go 1.26.12+ and Make. Check out `stage-34-snapshot`.

## Why this change matters

Replicas also replicate mistakes. To recover a deleted object, preserve an earlier revision and restore it outside the running cluster.

```mermaid
flowchart LR
    Member --> Snapshot
    Snapshot --> Restore
    Bootstrap --> Restore
    Restore --> IsolatedAPI
```

## Follow the code

[pkg/etcd/snapshot.go](../../../pkg/etcd/snapshot.go) · Save streams one authenticated endpoint into a temporary directory and publishes a new file without overwriting. Restore verifies the hash, bumps revisions and bootstraps a fresh single member. Keep the matching bootstrap keys separately.

## Run and observe

```sh
make lab-setup
sh scripts/cache-all.sh
make test-ha
```

The HA test creates a ConfigMap, snapshots, deletes it and brings up an isolated recovery API. snapshot-restored=ok requires the old value there and absence from the original API.

## Failure experiment

```sh
go test -v ./pkg/etcd -run TestRestorePreservesExistingDirectory
```

The test precreates db/etcd. Restore must refuse that target before opening the snapshot. Never use a live directory as the recovery destination.

## Compare with upstream

[pkg/etcd/snapshot.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/etcd/snapshot.go) · Only local on-demand snapshots and restore into a new single member are covered. Upstream adds scheduling, retention and object storage.

## Exercises

### Warm-up

Find the command options.

Hint · Read tests/snapshot.sh.

### Experiment

Why mark revisions compacted?

Hint · Think about stale watches.

### Challenge

What needs a separate backup?

Hint · Compare the store and host files.

[Reference answers](../exercises/34-snapshot.md)

Next · [`stage-35-cluster-operations`](35-cluster-operations.md) · Rotate certificates and tokens and verify Secrets encryption
