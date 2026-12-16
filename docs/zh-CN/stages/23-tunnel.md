# 23-tunnel · 验证服务端与节点代理之间的反向隧道

上一阶段 · [`stage-22-load-balancer`](22-load-balancer.md) · 观察节点代理切换服务端地址

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-23-tunnel`。

## 为什么引入这一步

节点可以主动连接服务端，而服务端有时无法主动访问节点。通过节点建立的 WebSocket 可以反向发送请求。

```mermaid
flowchart LR
    Agent --> WebSocket
    WebSocket --> Supervisor
    Supervisor --> Hub
    Hub --> Identity
```

## 源码导读

[pkg/agent/tunnel/tunnel.go](../../../pkg/agent/tunnel/tunnel.go) · Join 记录选中地址。Run 使用已注册身份建立 TLS WebSocket。reverseRoutes 检查两种凭据后才允许转发。唯一目标是本地身份处理函数。

## 动手实验

```sh
make lab-setup
make verify
```

检查 reverse=blue。服务端经反向连接从节点进程内的处理函数取得 blue。

## 故障实验

```sh
go test -v ./pkg/nodepassword -run TestTunnelCannotCreateIdentity
```

测试验证建立隧道无法注册新名称或替换已有凭据。

## 上游对照

[pkg/agent/tunnel/tunnel.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/tunnel/tunnel.go) · 上游支持转发选定的 kubelet 和工作负载流量。实验反向通道目前只提供身份探针。

## 动手练习

### 基础

找到 WebSocket 路径。

提示 · 阅读 target.Scheme。

### 进阶

尝试离线节点。

提示 · 修改请求名称。

### 挑战

检查错误节点密码。

提示 · 复用注册表测试。

[参考答案](../exercises/23-tunnel.md)

下一阶段 · [`stage-24-multi-node`](24-multi-node.md) · 加入第二个节点并验证 Pod 跨节点通信
