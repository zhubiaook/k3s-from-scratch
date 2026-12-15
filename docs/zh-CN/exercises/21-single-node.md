# 以子进程运行 Kubernetes 组件，在单节点集群部署并访问应用

## 基础

最后的 `--replicas=1` 修改 spec.replicas，rollout status 等待收敛。

## 进阶

在常驻实验中用实验配置执行 `kubectl get pods -w` 并重做部署命令，可观察新名称。

## 挑战

缩容前后读取 `.spec.clusterIP`。就绪端点数减少，但地址应不变。

[← 21-single-node](../stages/21-single-node.md)
