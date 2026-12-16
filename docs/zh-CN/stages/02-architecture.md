# 02-architecture · 观察模拟控制平面与节点组件的启动过程

上一阶段 · [`stage-01-cli`](01-cli.md) · 运行 server 和 agent 命令

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-02-architecture`。

## 为什么引入这一步

一台机器既能调度又能运行工作负载。比较两份组件清单，判断两种角色能否共存。

```mermaid
flowchart LR
    server --> control.Server
    server --> agent.Run
    worker --> agent.Run
```

## 源码导读

[pkg/server/server.go](../../../pkg/server/server.go) · StartServer 依次调用 control.Server 和 agent.Run。工作节点命令跳过 control.Server。两条路径都传递同一个输出目标，测试可以直接检查轨迹。

## 动手实验

```sh
make build
./bin/k3s server
./bin/k3s agent
```

只有 server 打印 mock control=kube-apiserver。两者均打印 mock node=kubelet。七个组件目前均为模拟。

## 故障实验

```sh
./bin/k3s agent > .local-worker.log
grep control= .local-worker.log
rm .local-worker.log
```

grep 返回 1，独立节点代理自身没有 API 服务。后续会用加入地址连接服务端。

## 上游对照

[pkg/cli/server/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cli/server/server.go) · 上游服务端命令允许关闭本地节点代理。这里的协调函数始终包含它，并同步输出轨迹。

## 动手练习

### 基础

分别统计两个角色的节点组件。

提示 · 筛选 mock node。

### 进阶

两条路径各增加一个模拟网络组件。

提示 · 寻找共享清单。

### 挑战

让服务端可选关闭本地节点代理，独立节点行为保持原样。

提示 · 在 StartServer 分支。

[参考答案](../exercises/02-architecture.md)

下一阶段 · [`stage-03-lifecycle`](03-lifecycle.md) · 取消并发任务并优雅退出
