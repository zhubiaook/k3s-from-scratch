# Run Kubernetes as child processes and reach an application on one node

## Warm-up

The final `--replicas=1` changes spec.replicas. rollout status waits for convergence.

## Experiment

In a persistent lab run `kubectl get pods -w` with the lab kubeconfig while repeating the rollout commands. A new name appears.

## Challenge

Read `.spec.clusterIP` before and after the scale. Require equality while the ready endpoint count decreases.

[← 21-single-node](../stages/21-single-node.md)
