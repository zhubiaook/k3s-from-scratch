# 24-multi-node · 加入第二个节点并验证 Pod 跨节点通信

上一阶段 · [`stage-23-tunnel`](23-tunnel.md) · 验证服务端与节点代理之间的反向隧道

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-24-multi-node`。

## 为什么引入这一步

仅有注册名无法运行 Pod。两端启动相同的节点组件，每个 kubelet 使用独立地址和客户端身份。

```mermaid
flowchart LR
    Server --> CA
    CA --> Agent
    Agent --> Kubelet
    Kubelet --> CRI
    LocalPod --> VXLAN --> RemotePod
```

## 源码导读

[pkg/agent/run.go](../../../pkg/agent/run.go) · Configure 组装四个命令。Join 写入签发的凭据。errgroup 管理节点和反向连接，退出时同时取消。实验用 nsenter 切换网络，用独立 systemd slice 避免 kubelet 清理另一节点的控制组。

## 动手实验

```sh
make lab-setup
make verify
make lab-up SERVERS=1 AGENTS=2
make lab-status
make lab-down
```

在已缓存两个镜像的专用 Ubuntu 实验机上检查两个不同的 10.42 子网和 cross-node-http=ok。持久实验应有三个 Ready 节点。再次验证前先停机，down 保留数据。

## 故障实验

```sh
go test -v ./pkg/clientaccess -run TestWorkerIdentity
```

无效 IP 应在签发凭据前被拒绝。确认节点没有 tls/ca.key。

## 上游对照

[pkg/agent/run.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/run.go) · 课程通过认证的 TLS 传输签名凭据。上游还有更多引导与续期流程。同一物理机共享内核和故障域。

## 动手练习

### 基础

定位远端 Pod。

提示 · 阅读 cross-node.sh。

### 进阶

追踪第一跳。

提示 · 查看 ip route get 输出。

### 挑战

反转流量。

提示 · 交换两个 nodeName。

[参考答案](../exercises/24-multi-node.md)

下一阶段 · [`stage-25-network-policy`](25-network-policy.md) · 验证网络策略放行和阻断流量
