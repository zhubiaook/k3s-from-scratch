# 31-metrics · 通过 Metrics Server 查看资源用量

上一阶段 · [`stage-30-servicelb`](30-servicelb.md) · 通过云控制器和 ServiceLB 暴露服务

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-31-metrics`。

## 为什么引入这一步

资源用量随时间变化。聚合 API 提供近期采样，不把时间序列存入 Kubernetes 数据库。

```mermaid
flowchart LR
    Kubectl --> Aggregator --> MetricsServer
    MetricsServer --> Kubelet --> Runtime
```

## 源码导读

[manifests/metrics-server-deployment.yaml](../../../manifests/metrics-server-deployment.yaml) · Metrics Server 向 kubelet 认证，使用挂载的 CA 验证其证书，每 15 秒采样。APIService 将 metrics.k8s.io 请求转发给对应服务。

## 动手实验

```sh
make lab-setup
sh scripts/cache-all.sh
make verify
```

脚本等待部署完成和 APIService 可用。查看节点及系统 Pod 的 CPU 和内存数据，再检查 metrics=ok。每次采样值会变化。

## 故障实验

```sh
sh tests/addons.sh metrics
```

在 Linux 实验目录中以 root 执行专项测试，确保 PATH 包含 bin。采集两个样本前，就绪探针可能提示没有数据。若持续失败，检查 kubelet 地址和证书。

## 上游对照

[manifests/metrics-server/metrics-server-deployment.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/metrics-server/metrics-server-deployment.yaml) · 上游清单适配了缓存镜像、内部 IP 和实验 CA。未安装历史监控后端。

## 动手练习

### 基础

查询哪个 API？

提示 · 查看 metrics.sh。

### 进阶

解释启动延迟。

提示 · 思考 CPU 计数器。

### 挑战

区分两段 TLS 连接。

提示 · 查看 APIService 和部署参数。

[参考答案](../exercises/31-metrics.md)

下一阶段 · [`stage-32-external-db`](32-external-db.md) · 多个服务端共享外部数据库
