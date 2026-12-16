# 26-manifests · 自动部署清单并安装 Helm Chart

上一阶段 · [`stage-25-network-policy`](25-network-policy.md) · 验证网络策略放行和阻断流量

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-26-manifests`。

## 为什么引入这一步

API 就绪后，用声明式资源分发集群服务。比较周期性应用清单和 Helm 管理发布版本的方式。

```mermaid
flowchart LR
    Embed --> Stage
    Stage --> YAML --> Apply
    Stage --> Chart --> Helm
    Apply --> API
    Helm --> API
```

## 源码导读

[pkg/deploy/controller.go](../../../pkg/deploy/controller.go) · Stage 把默认文件写入数据目录的 manifests 下。Run 启动时安装 Chart，每五秒重新应用顶层 YAML。取消上下文会停止定时器和子进程。

## 动手实验

```sh
go test ./pkg/deploy
make lab-setup
make verify
```

Linux 初始化会下载并校验 Helm 3.19.0。演示检查 kube-system 中的 course-chart，删除 course-manifest，再等待 manifest-recreated=ok。

## 故障实验

```sh
go test -v ./pkg/deploy -run TestStage
```

测试在两次写入默认文件之间创建 custom.yaml。替换整个目录会丢失该文件。格式错误的 YAML 会持续触发协调错误，直到修正。

## 上游对照

[pkg/deploy/controller.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/deploy/controller.go) · 上游跟踪 AddOn 和 HelmChart 对象。这里每次服务启动执行一次 Helm，仅普通清单定期修复漂移，不自动清理。

## 动手练习

### 基础

定位 Helm 值。

提示 · 打开 chart/values.yaml。

### 进阶

修改托管值。

提示 · 在运行中的实验主机上编辑 course.yaml。

### 挑战

为什么删除 YAML 后对象仍存在？

提示 · 查看 reconcile。

[参考答案](../exercises/26-manifests.md)

下一阶段 · [`stage-27-coredns`](27-coredns.md) · 在 Pod 内解析 Service 名称
