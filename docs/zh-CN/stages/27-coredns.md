# 27-coredns · 在 Pod 内解析 Service 名称

上一阶段 · [`stage-26-manifests`](26-manifests.md) · 自动部署清单并安装 Helm Chart

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-27-coredns`。

## 为什么引入这一步

Service IP 动态分配。客户端通过集群解析器使用稳定名称找到当前地址。

```mermaid
flowchart LR
    Pod --> DNSService
    DNSService --> CoreDNS
    CoreDNS --> APIServer
    APIServer --> EndpointSlices
```

## 源码导读

[manifests/coredns.yaml](../../../manifests/coredns.yaml) · kubelet 将 10.43.0.10 写入 Pod 的 DNS 配置。kube-dns 服务转发到 CoreDNS，后者使用服务账号监听 Service 和 EndpointSlice。脚本比较解析结果与 API 的记录。

## 动手实验

```sh
make lab-setup
sh scripts/cache-all.sh
make verify
```

先在开发机缓存所有镜像。检查 resolver Pod 返回 Address: 10.43.0.1 和 dns=ok。

## 故障实验

```sh
make lab-up
make lab-status
```

全新实验机缺少 CoreDNS 镜像时，状态会显示镜像错误。执行 make lab-down，缓存镜像后重启。Pod 采用 Never 拉取策略以保证可复现。

## 上游对照

[manifests/coredns.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/coredns.yaml) · 上游清单适配为单 IPv4 域，NodeHosts 使用静态空文件。外部解析取决于能否路由到主机上游解析器。

## 动手练习

### 基础

哪个端口接收查询？

提示 · 检查 Service。

### 进阶

解析另一个名称。

提示 · 查询 kube-dns.kube-system.svc.cluster.local。

### 挑战

解释为何不能使用主机的回环解析器。

提示 · 查阅 kubelet 配置代码中的 resolver。

[参考答案](../exercises/27-coredns.md)

下一阶段 · [`stage-28-local-storage`](28-local-storage.md) · 替换 Pod 后验证 PVC 数据
