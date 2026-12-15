# 用测试节点观察调度决策

## 基础

JSONPath 读取 `.spec.nodeName`。调度器通过绑定请求设置此字段。

## 进阶

创建节点前运行 `./bin/k3s kubectl set resources deployment lesson --requests=cpu=8`，四核节点无法满足单个八核请求。

## 挑战

同时输出 `{.status.phase}` 和 `{.spec.nodeName}`。绑定指向 classroom，Pod 在 kubelet 运行前仍为 Pending。

[← 15-scheduler](../stages/15-scheduler.md)
