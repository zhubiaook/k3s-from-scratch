# 06-supervisor · Reach the supervisor over HTTP

Previous · [`stage-05-executor`](05-executor.md) · Gate startup on component readiness

Use Go 1.26.12+ and Make. Check out `stage-06-supervisor`.

## Why this change matters

A worker needs an address it can actually contact. A small HTTP route lets us check reachability before handling credentials.

```mermaid
flowchart LR
    client --> listener
    listener --> ServeMux
    ServeMux --> ping
```

## Follow the code

[pkg/server/server.go](../../../pkg/server/server.go) · StartServer binds the socket before launching workers. Serve runs in a goroutine and reports its result through done. Shutdown drains pending requests when workers stop.

## Run and observe

```sh
make build
make demo
go test ./pkg/server -run TestRoutes -v
```

Expect pong. The demo requests a free port with :0 and reads the selected address from the server log. GET /ping proves supervisor reachability only.

## Failure experiment

```sh
./bin/k3s server --listen 127.0.0.1:99999
```

Port 99999 cannot be bound. No simulated component should start after this failure.

## Compare with upstream

[pkg/server/handlers/router.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/server/handlers/router.go) · Upstream routes bootstrap and Kubernetes traffic through a larger handler chain. This listener serves a plain HTTP probe on loopback by default.

## Exercises

### Warm-up

Find the default port.

Hint · Check Load.

### Experiment

Verify a method mismatch.

Hint · Change GET to POST.

### Challenge

Prove two listeners cannot share the same address.

Hint · Run two servers.

[Reference answers](../exercises/06-supervisor.md)

Next · [`stage-07-pki`](07-pki.md) · Issue and verify TLS certificates
