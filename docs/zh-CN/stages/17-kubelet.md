# 17-kubelet · 注册节点并启动使用宿主机网络的 Pod

上一阶段 · [`stage-16-containerd`](16-containerd.md) · 通过 CRI 检查运行中的 containerd

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-17-kubelet`。

## 为什么引入这一步

先完成 README 的镜像缓存步骤。要区分调度绑定与真实容器，可在配置 CNI 前运行一个使用宿主机网络的 Pod。

```mermaid
flowchart LR
    API --> kubelet
    kubelet --> CRI
    CRI --> containerd
    containerd --> witness
```

## 源码导读

[pkg/daemons/agent/agent.go](../../../pkg/daemons/agent/agent.go) · Kubelet 写入 system:node 身份和指向本地 CRI 套接字的配置。运行时与 kubelet 都使用 systemd 控制组。Pod 直接指定 local，跳过令牌挂载，用 Never 拉取策略运行 sleep。

## 动手实验

```sh
make lab-setup
make verify
```

Ready 后应看到 containerd:// 标识及 Pod 删除记录。由于尚无 Pod 网络，节点本身可能为 NotReady。实验允许启用交换分区。

## 故障实验

```sh
make test-integration
```

集成测试包括端口占用。要观察运行时故障，可在演示副本换成未缓存标签，应看到 ErrImageNeverPull。

## 上游对照

[pkg/daemons/agent/agent.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/agent/agent.go) · 上游组合更多 kubelet 参数。实验显式提供运行时套接字、身份、服务地址和实验目录。

## 动手练习

### 基础

找到节点身份。

提示 · 查看生成的客户端。

### 进阶

缩短容器寿命。

提示 · 修改命令。

### 挑战

证明跳过了调度。

提示 · 检查 nodeName。

[参考答案](../exercises/17-kubelet.md)

下一阶段 · [`stage-18-cni`](18-cni.md) · 将 Pod 接入本地网络
