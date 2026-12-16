# 25-network-policy · Verify allowed and denied traffic

Previous · [`stage-24-multi-node`](24-multi-node.md) · Join a second node and test cross-node Pod traffic

Use Go 1.26.12+ and Make. Check out `stage-25-network-policy`.

## Why this change matters

Routing provides reachability. Isolation also requires checking both ends of a new flow.

```mermaid
flowchart LR
    Policy --> Inventory
    Pods --> Inventory
    Inventory --> nftables
    Client --> Forward --> Server
```

## Follow the code

[pkg/agent/netpol/netpol.go](../../../pkg/agent/netpol/netpol.go) · Run polls the API each second. Batch expands selectors and emits allows before a final drop per isolated IP. Separate hooks evaluate ingress and egress. The supervisor cancels Run and the controller deletes its table.

## Run and observe

```sh
go test ./pkg/agent/netpol
make lab-setup
make verify
```

On a dedicated Linux host with nft and no existing course_policy table, check cross-node-http=ok, a nonzero packet counter, policy-denied=ok then policy-allowed=ok.

## Failure experiment

```sh
go test -v ./pkg/agent/netpol -run TestIsolationAndUnion
```

A peer in another namespace must not match a pod-only selector. The test also fails if a deny precedes the union of allowances.

## Compare with upstream

[pkg/agent/netpol/netpol.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/netpol/netpol.go) · Upstream integrates kube-router. This teaching compiler handles IPv4 forwarded traffic, selectors, IP blocks and numeric ports. Named port allowances are skipped. Same-bridge enforcement depends on bridge filtering. Polling leaves convergence gaps. Do not use for production isolation.

## Exercises

### Warm-up

Find the isolation point.

Hint · Inspect the hook.

### Experiment

Change the permit port to 81.

Hint · Edit policy.sh.

### Challenge

Deny egress from the client too.

Hint · Set policyTypes to Egress.

[Reference answers](../exercises/25-network-policy.md)

Next · [`stage-26-manifests`](26-manifests.md) · Reconcile manifests and install a Helm chart
