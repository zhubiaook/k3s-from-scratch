# Register a node and start a host-network Pod

## Warm-up

The subject is system:node:local in group system:nodes. The hostname override must match.

## Experiment

Change sleep 300 to sleep 15 and observe the restart count if deletion is delayed. The default restart policy is Always.

## Challenge

Remove nodeName and observe events. Without a Ready node the scheduler cannot place this ordinary Pod yet.

[← 17-kubelet](../stages/17-kubelet.md)
