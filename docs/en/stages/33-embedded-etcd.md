# 33-embedded-etcd · Verify quorum and failover with embedded etcd

Previous · [`stage-32-external-db`](32-external-db.md) · Share an external datastore across servers

Use Go 1.26.12+ and Make. Check out `stage-33-embedded-etcd`.

## Why this change matters

An external single member remains a failure point. Three voting members can continue committing writes after one becomes unavailable.

```mermaid
flowchart LR
    API1 --> A
    API2 --> B
    API3 --> C
    A <--> B
    B <--> C
    C <--> A
```

## Follow the code

[pkg/etcd/etcd.go](../../../pkg/etcd/etcd.go) · Each supervisor starts an embedded member, waits for readiness, then points its API at that member. Peer and client ports require mutual TLS. The supervisor closes etcd after its Kubernetes commands stop.

## Run and observe

```sh
make lab-setup
sh scripts/cache-all.sh
make test-ha
```

The test pauses server2, commits via server3 and reads via local. With two paused, a write times out. After resuming both, another write succeeds. Check failover=ok, minority-blocked=ok and recovered=ok.

## Failure experiment

```sh
go test -v ./pkg/etcd -run TestMemberConfig
```

The unit test rejects an invalid address and checks client authentication. The live test uses SIGSTOP and SIGCONT on lab units only. A timeout alone cannot tell you whether a write eventually committed. Read back before replaying.

## Compare with upstream

[pkg/etcd/etcd.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/etcd/etcd.go) · Static membership replaces upstream discovery and learner promotion. The experiment switches API clients explicitly. All members share a physical host, so this cannot establish host failure tolerance.

## Exercises

### Warm-up

Which ports serve peers and clients?

Hint · Inspect configuration.

### Experiment

Why start all three before waiting?

Hint · Trace embedded_up.

### Challenge

Compare three and four members.

Hint · Compute floor of half plus one.

[Reference answers](../exercises/33-embedded-etcd.md)

Next · [`stage-34-snapshot`](34-snapshot.md) · Restore cluster state from a snapshot
