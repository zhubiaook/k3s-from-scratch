# 14-controller-manager · 观察控制器协调副本数

上一阶段 · [`stage-13-kubeconfig`](13-kubeconfig.md) · 使用生成的凭据通过 kubectl 查询 API

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-14-controller-manager`。

## 为什么引入这一步

写入 API 只保存期望状态。控制器比较期望和观察到的对象，创建缺失资源。

```mermaid
flowchart LR
    Deployment --> controller
    controller --> ReplicaSet
    ReplicaSet --> PodA
    ReplicaSet --> PodB
```

## 源码导读

[pkg/daemons/control/controller.go](../../../pkg/daemons/control/controller.go) · Component 创建 system:kube-controller-manager 身份并启用独立服务账户。Process 等待健康端点。演示等待默认服务账户就绪后再创建部署。

## 动手实验

```sh
make build
make demo
```

预期出现两个不同的 pod/lesson 名称。Deployment 控制器管理 ReplicaSet，后者的控制器创建 Pod。本阶段不会拉取镜像。

## 故障实验

```sh
./bin/k3s kubectl --kubeconfig=.local/k3s/admin.kubeconfig wait --for=condition=Available deployment/lesson --timeout=3s
```

保持 make run 运行，按 scripts/demo.sh 创建部署后执行故障命令。没有节点能启动副本，等待会超时。

## 上游对照

[pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go) · 上游支持多服务端和选主。单控制器实验关闭选主，使用独立代理 CA 管理聚合 API 身份。

## 动手练习

### 基础

查看中间所有者。

提示 · 查询 ReplicaSet。

### 进阶

增加到三个副本。

提示 · 修改期望状态。

### 挑战

观察自动补齐。

提示 · 删除一个 Pod。

[参考答案](../exercises/14-controller-manager.md)

下一阶段 · [`stage-15-scheduler`](15-scheduler.md) · 用测试节点观察调度决策
