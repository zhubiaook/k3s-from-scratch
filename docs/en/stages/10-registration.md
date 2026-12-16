# 10-registration · Register an agent and verify node identity

Previous · [`stage-09-bootstrap`](09-bootstrap.md) · Initialize and reload cluster bootstrap data

Use Go 1.26.12+ and Make. Check out `stage-10-registration`.

## Why this change matters

A cluster token authorizes new members. A separate random password binds a returning node to its name so another holder of the cluster token cannot silently claim it.

```mermaid
flowchart LR
    agent --> Join
    Join --> HTTPS
    HTTPS --> Registry
    Registry --> bootstrap
```

## Follow the code

[pkg/clientaccess/join.go](../../../pkg/clientaccess/join.go) · Join loads the CA, stores a password and posts the node headers. Require checks the token before Registry.Ensure compares the password digest under a lock. Successful registration returns the cluster ID.

## Run and observe

```sh
make build
make demo
go test -v ./pkg/nodepassword
```

Compare registered=blue cluster= with clusterID. The demo runs separate processes and state directories. Without --server the agent still supports a standalone trace.

## Failure experiment

```sh
./bin/k3s agent --server http://127.0.0.1:6443
```

The client rejects plaintext endpoints before sending credentials. TestRejoin rejects a second credential for blue.

## Compare with upstream

[pkg/nodepassword/nodepassword.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/nodepassword/nodepassword.go) · Upstream can persist node credentials in Kubernetes Secrets. Here registration uses local files and does not create a Kubernetes Node yet.

## Exercises

### Warm-up

Rename the worker.

Hint · Use the demo argument.

### Experiment

Explain why restarting works.

Hint · Locate persistent state.

### Challenge

Test concurrent first registration.

Hint · Use two distinct random passwords.

[Reference answers](../exercises/10-registration.md)

Next · [`stage-11-datastore`](11-datastore.md) · Persist data with Kine and SQLite across restarts
