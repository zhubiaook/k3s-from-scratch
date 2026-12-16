# 23-tunnel · Verify a reverse tunnel between server and agent

Previous · [`stage-22-load-balancer`](22-load-balancer.md) · Observe agent endpoint failover

Use Go 1.26.12+ and Make. Check out `stage-23-tunnel`.

## Why this change matters

An agent may reach a server even when the server cannot initiate a new connection back to it. An outbound WebSocket carries a request in the opposite direction.

```mermaid
flowchart LR
    Agent --> WebSocket
    WebSocket --> Supervisor
    Supervisor --> Hub
    Hub --> Identity
```

## Follow the code

[pkg/agent/tunnel/tunnel.go](../../../pkg/agent/tunnel/tunnel.go) · Join records the selected endpoint. Run opens a TLS WebSocket with the registered identity. reverseRoutes checks both credentials before the hub accepts requests. The only destination is the local identity handler.

## Run and observe

```sh
make lab-setup
make verify
```

Look for reverse=blue. The supervisor received blue from a handler running inside the agent process through the reverse connection.

## Failure experiment

```sh
go test -v ./pkg/nodepassword -run TestTunnelCannotCreateIdentity
```

The test checks that opening a tunnel cannot register a name or replace an existing credential.

## Compare with upstream

[pkg/agent/tunnel/tunnel.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/tunnel/tunnel.go) · Upstream routes selected kubelet and workload traffic. The lab exposes only an identity probe on the reverse channel.

## Exercises

### Warm-up

Find the WebSocket path.

Hint · Read target.Scheme.

### Experiment

Try an offline node.

Hint · Change the requested name.

### Challenge

Check a wrong node password.

Hint · Reuse the registry test.

[Reference answers](../exercises/23-tunnel.md)

Next · [`stage-24-multi-node`](24-multi-node.md) · Join a second node and test cross-node Pod traffic
