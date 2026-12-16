# 22-load-balancer · Observe agent endpoint failover

Previous · [`stage-21a-embedded-executor`](21a-embedded-executor.md) · Run the same workload with embedded Kubernetes commands and compare the result with stage 21

Use Go 1.26.12+ and Make. Check out `stage-22-load-balancer`.

## Why this change matters

An agent must still join when its first supervisor is unavailable. Give it a list of HTTPS endpoints and probe one at a time before sending a registration request.

```mermaid
flowchart LR
    agent --> Pool
    Pool --> A
    Pool --> B
    B --> register
```

## Follow the code

[pkg/agent/loadbalancer/servers.go](../../../pkg/agent/loadbalancer/servers.go) · Pool.Select rotates the start index atomically and checks /ping. Join uses the selected URL with the original trust roots. A rejected registration is returned to the caller without replay.

## Run and observe

```sh
go test -race -v ./pkg/agent/loadbalancer
make lab-setup
make verify
```

The demo puts an unavailable loopback port first. Look for registered=blue. Unit tests also rotate between two healthy TLS servers and close them in sequence.

## Failure experiment

```sh
go test -v ./pkg/agent/loadbalancer -run TestFailover
```

Closing both servers must return a combined error. Canceling the caller must stop new probes.

## Compare with upstream

[pkg/agent/loadbalancer/servers.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/loadbalancer/servers.go) · Upstream tracks backend health and connection weights. This lab uses request-time selection with equal weights.

## Exercises

### Warm-up

Locate the endpoint list.

Hint · Search demo.sh.

### Experiment

Reject plaintext input.

Hint · Change the scheme.

### Challenge

Test application-level failure.

Hint · Return HTTP 503.

[Reference answers](../exercises/22-load-balancer.md)

Next · [`stage-23-tunnel`](23-tunnel.md) · Verify a reverse tunnel between server and agent
