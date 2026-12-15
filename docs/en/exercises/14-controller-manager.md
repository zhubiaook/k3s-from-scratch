# Observe a controller reconcile replicas

## Warm-up

With the lab kubeconfig run `kubectl get rs`. The hash appears in both the ReplicaSet and Pod names.

## Experiment

Use `kubectl scale deployment lesson --replicas=3` then watch `kubectl get pod -w` for one new name.

## Challenge

Run `kubectl delete pod NAME --wait=false` for one lesson Pod. List Pods until a new name appears. Check that replicas remains two.

[← 14-controller-manager](../stages/14-controller-manager.md)
