# 18-cni · 将 Pod 接入本地网络

上一阶段 · [`stage-17-kubelet`](17-kubelet.md) · 注册节点并启动使用宿主机网络的 Pod

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-18-cni`。

## 为什么引入这一步

第 17 阶段共享宿主机网络。独立 Pod 地址需要虚拟链路、网关和分配器。使用 README 的专用 Ubuntu 主机和缓存镜像。

```mermaid
flowchart LR
    kubelet --> CRI
    CRI --> bridge
    bridge --> IPAM
    IPAM --> Pod
```

## 源码导读

[pkg/agent/flannel/setup.go](../../../pkg/agent/flannel/setup.go) · WriteBridge 在启动 containerd 前生成 CNI 清单。bridge 插件通过 veth 对接入 course0，host-local 在实验目录保存租约。演示等待节点就绪后由调度器绑定 nginx。

## 动手实验

```sh
make lab-setup
make verify
```

新实验通常得到 pod-ip=10.42.0.2，可直接从该地址读取 nginx 欢迎页。演示结束会移除网桥并恢复原 IPv4 转发设置。

## 故障实验

```sh
go test -v ./pkg/agent/flannel
```

修改测试期望网段即可在启动前发现差异。也可对比第 17 阶段缺少 CNI 文件时的 containerd 日志。

## 上游对照

[pkg/agent/flannel/setup_linux.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/flannel/setup_linux.go) · K3s 从 Flannel 获取网络设置。这里先使用固定子网观察本地 CNI 路径，再引入覆盖网络。

## 动手练习

### 基础

找到网关。

提示 · 演示中检查 course0。

### 进阶

检查网络隔离。

提示 · 比较地址。

### 挑战

再运行一个 nginx Pod。

提示 · 修改 metadata.name。

[参考答案](../exercises/18-cni.md)

下一阶段 · [`stage-19-flannel`](19-flannel.md) · 检查 Flannel 子网分配和路由
