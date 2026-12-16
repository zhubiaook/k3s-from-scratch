# Reconcile manifests and install a Helm chart

## Warm-up

The lesson value becomes data.lesson in the rendered ConfigMap.

## Experiment

Apply updates the ConfigMap on the next tick. Restart restores packaged defaults.

## Challenge

Apply has no ownership inventory. Safe pruning would require tracking resource identities and checking ownership before deletion.

[← 26-manifests](../stages/26-manifests.md)
