# 替换 Pod 后验证 PVC 数据

## 基础

reclaimPolicy 为 Delete。

## 进阶

选定的节点决定目录和 PV 亲和性。提前分配可能与 Pod 调度冲突。

## 挑战

数据留在原节点。没有复制或备份时，其他节点无法恢复它。

[← 28-local-storage](../stages/28-local-storage.md)
