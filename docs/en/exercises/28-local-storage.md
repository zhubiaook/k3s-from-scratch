# Retain PVC data across Pod replacement

## Warm-up

reclaimPolicy is Delete.

## Experiment

The selected node determines the directory and PV affinity. Earlier allocation could conflict with Pod scheduling.

## Challenge

The data stays on that node. Another node cannot recover it without replication or a backup.

[← 28-local-storage](../stages/28-local-storage.md)
