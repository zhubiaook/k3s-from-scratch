# 30-servicelb · 通过云控制器和 ServiceLB 暴露服务

上一阶段 · [`stage-29-ingress`](29-ingress.md) · 通过 Traefik 转发 HTTP 请求

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-30-servicelb`。

## 为什么引入这一步

普通 Linux 实验机没有云负载均衡 API。通过节点端口映射与每节点转发 Pod，可以暴露 Service 指定的端口。

```mermaid
flowchart LR
    LoadBalancer --> Controller --> DaemonSet
    DaemonSet --> HostPort
    HostPort --> ClusterIP --> Backend
    Controller --> Status
```

## 源码导读

[pkg/cloudprovider/servicelb.go](../../../pkg/cloudprovider/servicelb.go) · 受监督的控制器每两秒列出 Service。desired 将对应 Service 设为属主，每个端口生成一个容器。就绪 Pod 的主机地址写入状态。上下文取消后停止轮询。

## 动手实验

```sh
make lab-setup
sh scripts/cache-all.sh
make verify
```

在 TCP 18088 空闲的专用主机上，脚本获取发布地址，请求对应端口，再等待 DaemonSet 删除。检查 servicelb=ok。

## 故障实验

```sh
go test -v ./pkg/cloudprovider -run TestServicePorts
```

协议不符或缺少属主会使测试失败。主机端口冲突可能导致转发 Pod 等待，检查其调度事件。

## 上游对照

[pkg/cloudprovider/servicelb.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cloudprovider/servicelb.go) · 精简云控制器为默认类 IPv4 Service 实现负载均衡职责，使用 Cluster 流量策略，省略节点池和云实例发现。实验允许命名空间内的 IPv4 转发，并授予辅助容器 NET_ADMIN。

## 动手练习

### 基础

发布哪个地址？

提示 · 查看 syncService。

### 进阶

映射两种不同协议。

提示 · 查看 TestServicePorts。

### 挑战

为什么加入 UID？

提示 · 以相同名称重建 Service。

[参考答案](../exercises/30-servicelb.md)

下一阶段 · [`stage-31-metrics`](31-metrics.md) · 通过 Metrics Server 查看资源用量
