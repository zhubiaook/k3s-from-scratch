# 观察模拟控制平面与节点组件的启动过程

## 基础

执行 `./bin/k3s server > /tmp/trace; grep -c node= /tmp/trace` 并换成 agent 重试，两次都是三个。

## 进阶

在 pkg/agent/run.go 的列表追加 `"flannel"`，两个入口都会调用 Run。

## 挑战

传入 disableAgent，在 control.Server 后添加 `if disableAgent { return nil }`。仅在这种情况下断言没有 kubelet。

[← 02-architecture](../stages/02-architecture.md)
