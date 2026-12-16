# 20-kube-proxy · 通过 Service 访问工作负载

上一阶段 · [`stage-19-flannel`](19-flannel.md) · 检查 Flannel 子网分配和路由

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-20-kube-proxy`。

## 为什么引入这一步

Pod 沙箱被替换时地址可能变化。Service 提供固定入口，由 kube-proxy 更新转发规则。

```mermaid
flowchart LR
    client --> ClusterIP
    ClusterIP --> iptables
    iptables --> Pod
    EndpointSlice --> proxy
    proxy --> iptables
```

## 源码导读

[pkg/daemons/agent/agent.go](../../../pkg/daemons/agent/agent.go) · Proxy 创建 system:kube-proxy 客户端，选择 iptables 并等待本地健康检查。演示暴露带标签的 Pod。EndpointSlice 与内核规则异步更新，curl 会短暂重试。

## 动手实验

```sh
make lab-setup
make verify
```

对比 10.42.0.0/16 的 pod-ip 和 10.43.0.0/16 的 service-ip。两者均返回 nginx 页面，service-http=ok 表示第二个请求成功。请使用没有其他 kube-proxy 的独立实验主机。

## 故障实验

```sh
go test -v ./pkg/agent/flannel
```

CNI 测试单独检查地址分配。要触发转发故障，可在 curl 前把 Service 选择器改成不存在的标签。此时 Pod HTTP 可用而 Service HTTP 失败。

## 上游对照

[pkg/daemons/agent/agent.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/agent/agent.go) · 上游支持自定义代理参数。这里固定使用 iptables 并禁用自动调整连接跟踪参数。

## 动手练习

### 基础

找到 Service 目标。

提示 · 检查 kubectl expose。

### 进阶

查看端点。

提示 · 在删除 Service 前暂停。

### 挑战

改用另一个客户端端口。

提示 · 显式设置 targetPort。

[参考答案](../exercises/20-kube-proxy.md)

下一阶段 · [`stage-21-single-node`](21-single-node.md) · 以子进程运行 Kubernetes 组件，在单节点集群部署并访问应用
