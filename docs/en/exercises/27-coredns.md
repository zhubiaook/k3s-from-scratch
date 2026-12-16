# Resolve a Service name from a Pod

## Warm-up

Both UDP and TCP use port 53.

## Experiment

The answer should be 10.43.0.10, the DNS Service itself.

## Challenge

127.0.0.53 inside a Pod refers to that Pod. Prefer the real systemd-resolved upstream list when present.

[← 27-coredns](../stages/27-coredns.md)
