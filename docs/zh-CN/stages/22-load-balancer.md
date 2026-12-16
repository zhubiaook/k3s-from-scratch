# 22-load-balancer · 观察节点代理切换服务端地址

上一阶段 · [`stage-21a-embedded-executor`](21a-embedded-executor.md) · 用进程内嵌入的 Kubernetes 命令运行相同工作负载，与第 21 阶段对比结果

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-22-load-balancer`。

## 为什么引入这一步

首个管理地址不可用时节点仍需要加入。提供多个 HTTPS 地址，逐一探测后再发送注册请求。

```mermaid
flowchart LR
    agent --> Pool
    Pool --> A
    Pool --> B
    B --> register
```

## 源码导读

[pkg/agent/loadbalancer/servers.go](../../../pkg/agent/loadbalancer/servers.go) · Pool.Select 原子轮换起始下标并检查 /ping。Join 使用选中的 URL 和原信任根。注册被拒绝时直接返回错误，不重放请求。

## 动手实验

```sh
go test -race -v ./pkg/agent/loadbalancer
make lab-setup
make verify
```

演示把不可用的回环端口排在首位，检查 registered=blue。单元测试还会在两个健康的 TLS 服务之间轮换并依次关闭它们。

## 故障实验

```sh
go test -v ./pkg/agent/loadbalancer -run TestFailover
```

关闭两个服务后应返回合并错误。取消调用者后应停止新探测。

## 上游对照

[pkg/agent/loadbalancer/servers.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/loadbalancer/servers.go) · 上游维护后端健康和连接权重。实验按请求选择，权重相同。

## 动手练习

### 基础

找到地址列表。

提示 · 检查 demo.sh。

### 进阶

拒绝明文输入。

提示 · 修改协议。

### 挑战

测试应用层故障。

提示 · 返回 HTTP 503。

[参考答案](../exercises/22-load-balancer.md)

下一阶段 · [`stage-23-tunnel`](23-tunnel.md) · 验证服务端与节点代理之间的反向隧道
