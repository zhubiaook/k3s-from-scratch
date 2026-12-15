# 观察控制器协调副本数

## 基础

用实验配置执行 `kubectl get rs`，ReplicaSet 与 Pod 名包含同一哈希。

## 进阶

执行 `kubectl scale deployment lesson --replicas=3`，再用 `kubectl get pod -w` 观察新增名称。

## 挑战

对某个实验 Pod 执行 `kubectl delete pod NAME --wait=false`，观察新名称并确认期望副本仍为两个。

[← 14-controller-manager](../stages/14-controller-manager.md)
