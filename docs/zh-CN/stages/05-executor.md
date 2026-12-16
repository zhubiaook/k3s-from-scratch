# 05-executor · 按组件就绪状态控制启动顺序

上一阶段 · [`stage-04-configuration`](04-configuration.md) · 验证参数、环境变量和文件的配置优先级

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-05-executor`。

## 为什么引入这一步

存储必须在 API 启动前接受请求。组件发出就绪信号后仍需继续运行。

```mermaid
flowchart LR
    store --> API
    API --> controllers
    controllers --> scheduler
    scheduler --> node
```

## 源码导读

[pkg/daemons/executor/lifecycle.go](../../../pkg/daemons/executor/lifecycle.go) · Supervise 等待工作协程调用 ready 关闭通道。提前失败时 cancel 记录原因并解除等待。Wait 回收已启动的协程。

## 动手实验

```sh
make build
make demo
go test -v ./pkg/daemons/executor -run TestReadinessGate
```

启动记录遵循清单顺序，退出仍是并发的。模拟组件在写入启动记录后立即声明就绪。

## 故障实验

```sh
go test ./pkg/daemons/executor -run TestReadinessGate -count=10
```

测试先阻止存储就绪，再让 API 失败。通过意味着调度器从未启动，存储已收到取消通知。

## 上游对照

[pkg/daemons/executor/executor.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/executor/executor.go) · 上游为不同组件定义专门方法。这里使用小接口和有序列表，在接入真实组件前展示就绪机制。

## 动手练习

### 基础

找出调度器之后的首个组件。

提示 · 比较拼接的清单。

### 进阶

让存储立即失败。

提示 · 在 ready 前返回。

### 挑战

限制等待就绪的时间。

提示 · 扩展 select。

[参考答案](../exercises/05-executor.md)

下一阶段 · [`stage-06-supervisor`](06-supervisor.md) · 请求集群管理服务的 HTTP 接口
