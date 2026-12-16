# 25-network-policy · 验证网络策略放行和阻断流量

上一阶段 · [`stage-24-multi-node`](24-multi-node.md) · 加入第二个节点并验证 Pod 跨节点通信

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-25-network-policy`。

## 为什么引入这一步

路由提供可达性。要实现隔离，还需检查新连接的两端。

```mermaid
flowchart LR
    Policy --> Inventory
    Pods --> Inventory
    Inventory --> nftables
    Client --> Forward --> Server
```

## 源码导读

[pkg/agent/netpol/netpol.go](../../../pkg/agent/netpol/netpol.go) · Run 每秒查询 API。Batch 展开选择器，先输出放行规则，再为每个隔离 IP 输出丢弃规则。两个钩子分别检查入站和出站。监督器取消 Run，控制器删除自有规则表。

## 动手实验

```sh
go test ./pkg/agent/netpol
make lab-setup
make verify
```

在装有 nft 且没有 course_policy 表的专用 Linux 主机上，依次检查 cross-node-http=ok、非零丢包计数、policy-denied=ok 和 policy-allowed=ok。

## 故障实验

```sh
go test -v ./pkg/agent/netpol -run TestIsolationAndUnion
```

只指定 Pod 选择器时不能匹配其他命名空间的节点。若拒绝规则先于允许规则的并集，测试也会失败。

## 上游对照

[pkg/agent/netpol/netpol.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/netpol/netpol.go) · 上游集成 kube-router。教学编译器处理 IPv4 转发流量、选择器、地址块和数字端口，跳过命名端口放行规则。同桥流量依赖网桥过滤。轮询存在收敛窗口，请勿用于生产隔离。

## 动手练习

### 基础

找到隔离位置。

提示 · 查看钩子。

### 进阶

将放行端口改为 81。

提示 · 编辑 policy.sh。

### 挑战

同时拒绝客户端出站。

提示 · 将 policyTypes 设为 Egress。

[参考答案](../exercises/25-network-policy.md)

下一阶段 · [`stage-26-manifests`](26-manifests.md) · 自动部署清单并安装 Helm Chart
