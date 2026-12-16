# 11-datastore · Persist data with Kine and SQLite across restarts

Previous · [`stage-10-registration`](10-registration.md) · Register an agent and verify node identity

Use Go 1.26.12+ and Make. Check out `stage-11-datastore`.

## Why this change matters

Kubernetes speaks the etcd API. Kine translates its operations into SQL, so a single host can persist objects without an etcd cluster.

```mermaid
flowchart LR
    client --> gRPC
    gRPC --> Kine
    Kine --> SQLite
```

## Follow the code

[pkg/cluster/storage.go](../../../pkg/cluster/storage.go) · Open binds a random loopback port, starts the SQLite backend and registers the Kine gRPC bridge. Close stops RPCs before joining backend workers. TestRestart uses a real etcd client.

## Run and observe

```sh
make build
make demo
go test -v ./pkg/cluster -run TestRestart -count=1
```

Look for datastore=http. The test writes blue, closes the store, reopens the same database on a new listener and reads the value. Linux AMD64 also passed the two-process demo.

## Failure experiment

```sh
./bin/k3s server --data-dir /dev/null/db
```

The data directory cannot be created under a device file. Check the path in the error and retry with a writable temporary directory.

## Compare with upstream

[pkg/cluster/storage.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cluster/storage.go) · Upstream also encrypts and stores bootstrap files through its datastore layer. Here we focus on a local gRPC endpoint for a trusted single-user lab.

## Exercises

### Warm-up

Locate the database.

Hint · Inspect the Open call.

### Experiment

Confirm key isolation.

Hint · Change the key on read.

### Challenge

Test an overwrite.

Hint · Write twice.

[Reference answers](../exercises/11-datastore.md)

Next · [`stage-12-apiserver`](12-apiserver.md) · Start a real Kubernetes API server and check readiness
