# Restore cluster state from a snapshot

## Warm-up

Use bin/k3s etcd-snapshot --node-ip IP --data-dir DIR save FILE. Flags precede the verb.

## Experiment

After a revision bump, clients watching old revisions must relist to rebuild their caches.

## Challenge

Retain trust roots, token, signing keys and any encryption configuration securely. A local volume directory is also outside etcd.

[← 34-snapshot](../stages/34-snapshot.md)
