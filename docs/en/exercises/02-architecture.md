# Trace simulated control plane and node startup

## Warm-up

Run `./bin/k3s server > /tmp/trace; grep -c node= /tmp/trace` and repeat with agent. Expect three each.

## Experiment

Append `"flannel"` in pkg/agent/run.go. Both routes invoke Run.

## Challenge

Pass a disableAgent bool and add `if disableAgent { return nil }` after control.Server. Assert kubelet is absent only in this case.

[← 02-architecture](../stages/02-architecture.md)
