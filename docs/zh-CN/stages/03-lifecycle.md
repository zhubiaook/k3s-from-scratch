# 03-lifecycle · 取消并发任务并优雅退出

上一阶段 · [`stage-02-architecture`](02-architecture.md) · 观察模拟控制平面与节点组件的启动过程

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-03-lifecycle`。

## 为什么引入这一步

服务端现在持续运行直到收到中断。如果 main 启动工作协程后立即返回，它们就来不及清理资源。

```mermaid
flowchart LR
    SIGTERM --> NotifyContext
    NotifyContext --> workers
    workers --> Wait
```

## 源码导读

[pkg/daemons/executor/lifecycle.go](../../../pkg/daemons/executor/lifecycle.go) · signal.NotifyContext 取消根上下文。各协程等待 Done，记录退出事件后返回。Wait 等待所有协程结束。互斥锁保护并发写入和首个错误。

## 动手实验

```sh
make build
make demo
```

演示观察到 kubelet 后发送 TERM。服务端应有七条退出事件，节点代理有三条，顺序可能不同。也可运行 make run 并按 Ctrl+C。

## 故障实验

```sh
go test -v ./pkg/daemons/executor -run TestLogFailure
```

测试提供一个关闭的输出目标。日志写入失败后其他协程也应收到取消通知，测试必须在两秒内结束。

## 上游对照

[pkg/signals/signals.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/signals/signals.go) · 上游在 pkg/signals 集中处理信号。这里由入口函数通过标准库负责取消。

## 动手练习

### 基础

统计独立节点的退出数。

提示 · 查看 role=agent 之后的部分。

### 进阶

一秒后自动停止。

提示 · 派生带截止时间的上下文。

### 挑战

检查每个组件的顺序且不限定全局顺序。

提示 · 比较字符串位置。

[参考答案](../exercises/03-lifecycle.md)

下一阶段 · [`stage-04-configuration`](04-configuration.md) · 验证参数、环境变量和文件的配置优先级
