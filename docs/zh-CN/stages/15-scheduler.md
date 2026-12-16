# 15-scheduler · 用测试节点观察调度决策

上一阶段 · [`stage-14-controller-manager`](14-controller-manager.md) · 观察控制器协调副本数

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-15-scheduler`。

## 为什么引入这一步

控制器创建尚无目标节点的 Pod。调度器选择可行节点并通过 API 记录绑定。安装运行时前就可以观察此决策。

```mermaid
flowchart LR
    Pods --> Scheduler
    Node --> Scheduler
    Scheduler --> Binding
    Binding --> API
```

## 源码导读

[pkg/daemons/control/controller.go](../../../pkg/daemons/control/controller.go) · StartServer 在控制器管理器后加入 kube-scheduler。专用系统身份观察未绑定 Pod。演示创建合成节点 classroom，更新 status 中的容量和 Ready，并移除启动污点。

## 动手实验

```sh
make build
make demo
```

应看到两次 classroom。检查两个 Pod 的 spec.nodeName。没有 kubelet 报告容器状态，绑定成功也不会使容器运行。

## 故障实验

```sh
go test -v ./pkg/daemons/executor -run TestReadinessGate
```

门控测试展示 API 不可用时调度器无法启动的原因。另可在演示副本中移除状态补丁，观察绑定等待超时。

## 上游对照

[pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go) · 上游内嵌调度器。这里独立运行并关闭选主，仅在本实验用合成节点代替 kubelet 状态。

## 动手练习

### 基础

找到绑定位置。

提示 · 检查输出表达式。

### 进阶

让节点不满足要求。

提示 · 设置过大的资源请求。

### 挑战

证明就绪和运行的区别。

提示 · 检查 Pod 状态。

[参考答案](../exercises/15-scheduler.md)

下一阶段 · [`stage-16-containerd`](16-containerd.md) · 通过 CRI 检查运行中的 containerd
