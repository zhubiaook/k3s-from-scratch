# 32-external-db · Share an external datastore across servers

Previous · [`stage-31-metrics`](31-metrics.md) · Read resource usage from Metrics Server

Use Go 1.26.12+ and Make. Check out `stage-32-external-db`.

## Why this change matters

Two API processes need a shared revision history and common trust. An external etcd instance owns persistence independently of either server.

```mermaid
flowchart LR
    API1 --> ExternalEtcd
    API2 --> ExternalEtcd
    RootCA --> API1
    RootCA --> API2
```

## Follow the code

[pkg/cluster/storage.go](../../../pkg/cluster/storage.go) · Connect retains the local SQLite path unless an endpoint is supplied. Prepare creates separate datastore credentials. scripts/ha.sh distributes bootstrap files to a control-only server and starts both with leader election. The lab owns the external process.

## Run and observe

```sh
make lab-setup
sh scripts/cache-all.sh
make test-ha
```

The first API creates a ConfigMap. The second reads and patches it. The first reads the new value and deletes it. Expect shared-datastore=ok. Use make lab-up SERVERS=2 AGENTS=1 for an interactive lab.

## Failure experiment

```sh
go test -v ./pkg/cluster -run TestExternal
```

TestExternal checks that Connect retains a supplied endpoint. In the live lab, a mismatched peer URL prevents the external process from starting. Inspect journalctl -u k3s-course-database.

## Compare with upstream

[pkg/cluster/cluster.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cluster/cluster.go) · The course uses external etcd with mutual TLS. It distributes bootstrap files locally under root permissions. Upstream also supports external SQL through Kine and encrypted bootstrap distribution.

## Exercises

### Warm-up

Count worker Nodes.

Hint · Compare server roles.

### Experiment

Locate the shared key.

Hint · Inspect prepare_server.

### Challenge

Is storage redundant?

Hint · Count datastore members.

[Reference answers](../exercises/32-external-db.md)

Next · [`stage-33-embedded-etcd`](33-embedded-etcd.md) · Verify quorum and failover with embedded etcd
