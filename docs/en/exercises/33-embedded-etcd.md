# Verify quorum and failover with embedded etcd

## Warm-up

2380 carries peer traffic. 2379 accepts clients.

## Experiment

The first member needs another vote. Waiting synchronously after launching just one would block bootstrap.

## Challenge

Three require two votes and four require three. Both tolerate one failure.

[← 33-embedded-etcd](../stages/33-embedded-etcd.md)
