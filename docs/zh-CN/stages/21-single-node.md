# 21-single-node · 以子进程运行 Kubernetes 组件，在单节点集群部署并访问应用

上一阶段 · [`stage-20-kube-proxy`](20-kube-proxy.md) · 通过 Service 访问工作负载

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-21-single-node`。

## 为什么引入这一步

首次请求成功尚未验证调谐。实验保持 Service 地址不变，替换一个副本，再调整期望副本数。

```mermaid
flowchart LR
    Kine --> API
    API --> controllers
    controllers --> scheduler
    scheduler --> kubelet
    kubelet --> containerd
    Flannel --> CNI
    Service --> proxy
    proxy --> nginx
```

## 源码导读

[pkg/server/server.go](../../../pkg/server/server.go) · StartServer 构造完整命令表，执行器现在拒绝缺失组件。scripts/demo.sh 验证 Pod 和 Service 后创建两个副本，删除一个 Pod，等待恢复两个就绪副本，再缩容到一个。

## 动手实验

```sh
make lab-setup
make verify
```

将删除的名称与剩余两个名称对比。replacement-http=ok 表示同一 Service 在替换前、恢复后和缩容后均能返回 nginx 页面。独立节点代理目前注册一次后退出。

## 故障实验

```sh
go test -run TestReadinessGate -v ./pkg/daemons/executor
```

注入 API 故障会阻止后续组件启动。实际实验通过移除 Pod 观察控制器补齐副本。

## 上游对照

[pkg/server/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/server/server.go) · 上游通常在进程内运行 Kubernetes 命令。本分支保留独立子进程以供观察和后续对比。

## 动手练习

### 基础

找到目标数量。

提示 · 阅读缩容命令。

### 进阶

观察替换。

提示 · 监视部署。

### 挑战

测试 Service 身份。

提示 · 保存 ClusterIP。

[参考答案](../exercises/21-single-node.md)

下一阶段 · [`stage-21a-embedded-executor`](21a-embedded-executor.md) · 用进程内嵌入的 Kubernetes 命令运行相同工作负载，与第 21 阶段对比结果
