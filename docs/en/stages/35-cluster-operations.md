# 35-cluster-operations · Rotate certificates and tokens and verify Secrets encryption

Previous · [`stage-34-snapshot`](34-snapshot.md) · Restore cluster state from a snapshot

Use Go 1.26.12+ and Make. Check out `stage-35-cluster-operations`.

## Why this change matters

Changing a key affects future writes. Existing data must remain readable while being rewritten. Separately, a leaked join token must stop authenticating after rotation.

```mermaid
flowchart LR
    OfflineRotation --> Restart
    Restart --> API
    API --> Rewrite --> Ciphertext
    Check --> Etcd
```

## Follow the code

[pkg/cli/operations/operations.go](../../../pkg/cli/operations/operations.go) · With the control plane stopped, operations certificate renews serving credentials under the same CA, token replaces the join secret and rotate-key prepends a fresh AES key. Restart loads the configuration. Online rewrite updates Secret annotations to force writes.

## Run and observe

```sh
make lab-setup
make test-operations
```

The isolated test checks HTTP 401 for the old token, 200 for the new one and credentials-rotated=ok. It checks the raw etcd envelope twice and reads the original value after a second rotation. Look for encryption-rotated=ok.

## Failure experiment

```sh
go test -v ./pkg/cli/operations -run TestRotateKeys
```

The first raw check intentionally fails on an unencrypted Secret. TestRotateKeys checks key order and file permissions. Back up keys securely before any migration.

## Compare with upstream

[pkg/cli/secretsencrypt/secrets_encrypt.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cli/secretsencrypt/secrets_encrypt.go) · This lab uses offline rotation, retains old encryption keys and an identity read fallback, and verifies a single-server migration. It omits CA replacement and upstream distributed rotation coordination. Protect the data directory and snapshots.

## Exercises

### Warm-up

Which credential remains stable?

Hint · Inspect the comparison commands.

### Experiment

Why retain earlier keys?

Hint · Inspect the provider list.

### Challenge

Plan a multi-server migration.

Hint · Consider concurrent writers.

[Reference answers](../exercises/35-cluster-operations.md)

Next · [`stage-36-distribution`](36-distribution.md) · Package, install, run under systemd, verify and uninstall
