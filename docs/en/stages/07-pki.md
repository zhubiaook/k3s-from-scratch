# 07-pki · Issue and verify TLS certificates

Previous · [`stage-06-supervisor`](06-supervisor.md) · Reach the supervisor over HTTP

Use Go 1.26.12+ and Make. Check out `stage-07-pki`.

## Why this change matters

A supervisor address alone cannot establish identity. The client needs a trusted issuer and the certificate must name the host it contacted.

```mermaid
flowchart LR
    CA --> certificate
    certificate --> supervisor
    CA --> curl
    curl --> supervisor
```

## Follow the code

[pkg/daemons/control/deps/cert.go](../../../pkg/daemons/control/deps/cert.go) · LoadCA creates or reloads an ECDSA key pair in the data directory. Server fills DNS and IP subject alternative names. StartServer wraps its socket with tls.NewListener. The demo passes only the public CA certificate to curl.

## Run and observe

```sh
make build
make demo
go test -v ./pkg/daemons/control/deps
```

Expect pong over HTTPS. The test checks that a certificate signed before reloading the authority still verifies.

## Failure experiment

```sh
go test -run TestTrustAndRestart -v ./pkg/daemons/control/deps
```

The test uses a mismatched name, then removes a temporary CA key. Both operations must cause errors. Never delete a live key for this experiment.

## Compare with upstream

[pkg/daemons/control/deps/deps.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/deps/deps.go) · Upstream provisions multiple authorities and component identities. This lesson uses a single lab authority and issues a fresh serving certificate at startup.

## Exercises

### Warm-up

Find the trust anchor.

Hint · Read scripts/demo.sh.

### Experiment

Accept another name in the unit test.

Hint · Change the SAN list.

### Challenge

Reject an expired leaf deterministically.

Hint · Override the verifier clock.

[Reference answers](../exercises/07-pki.md)

Next · [`stage-08-token`](08-token.md) · Accept valid tokens and reject invalid ones
