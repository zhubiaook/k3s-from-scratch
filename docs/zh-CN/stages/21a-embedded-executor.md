# 21a-embedded-executor · 用进程内嵌入的 Kubernetes 命令运行相同工作负载，与第 21 阶段对比结果

上一阶段 · [`stage-21-single-node`](21-single-node.md) · 以子进程运行 Kubernetes 组件，在单节点集群部署并访问应用

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-21a-embedded-executor`。

## 为什么引入这一步

保留第 21 阶段的 API 参数和就绪探针，重复相同工作负载。本阶段改变执行边界，五个 Kubernetes 命令共享一个进程和一套日志配置。

```mermaid
flowchart LR
    K3s --> Embedded
    Embedded --> API
    Embedded --> controllers
    Embedded --> scheduler
    Embedded --> kubelet
    Embedded --> proxy
    K3s --> containerd
    K3s --> Flannel
```

## 源码导读

[pkg/executor/embed/embedded_linux.go](../../../pkg/executor/embed/embedded_linux.go) · Embedded 选择 Cobra 命令，传递原参数并调用 ExecuteContext。每次就绪均需真实 HTTP 探针通过。Flannel 和 containerd 仍为子进程。部分工作协程存活至进程退出，取消后为内嵌命令设置有限等待时间。

## 动手实验

```sh
make lab-setup
make verify
```

演示检查不存在独立 Kubernetes 子进程、五个内嵌组件就绪、Pod 与 Service 均能响应，最后验证 replacement-http=ok。可与上一分支的进程树对比。

## 故障实验

```sh
go test -run TestReadinessGate -v ./pkg/daemons/executor
```

执行器故障测试依然适用。在隔离实验机占用 6444，可观察启动失败且控制器管理器未就绪。

## 上游对照

[pkg/executor/embed/embed.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/executor/embed/embed.go) · 上游为各内嵌组件提供专用方法。实验在不同执行方式间复用同一个命令描述。

## 动手练习

### 基础

统计内嵌命令。

提示 · 查看 switch。

### 进阶

找出外部进程。

提示 · 在实验机查看子进程。

### 挑战

比较故障隔离。

提示 · 追踪取消边界。

[参考答案](../exercises/21a-embedded-executor.md)

下一阶段 · [`stage-22-load-balancer`](22-load-balancer.md) · 观察节点代理切换服务端地址
