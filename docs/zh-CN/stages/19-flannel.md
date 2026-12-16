# 19-flannel · 检查 Flannel 子网分配和路由

上一阶段 · [`stage-18-cni`](18-cni.md) · 将 Pod 接入本地网络

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-19-flannel`。

## 为什么引入这一步

固定子网在多节点上会造成地址重叠。让节点控制器分配 PodCIDR，再交给 Flannel 管理覆盖网络。

```mermaid
flowchart LR
    Node --> PodCIDR
    PodCIDR --> Flannel
    Flannel --> VXLAN
    Flannel --> lease
    lease --> CNI
```

## 源码导读

[pkg/agent/flannel/flannel.go](../../../pkg/agent/flannel/flannel.go) · tools/flanneld 通过 Kubernetes 子网管理器注册真实 VXLAN 后端。Command 等待 subnet.env。parseLease 将网关地址转换为子网，并将通告的 MTU 传给网桥插件。

## 动手实验

```sh
make lab-setup
make verify
```

检查 FLANNEL_SUBNET、FLANNEL_MTU 和 flannel.1 接口。Ubuntu 实验机网关为 10.42.0.1/24，Pod 得到 10.42.0.2。单节点没有远端 VXLAN 路由。

## 故障实验

```sh
go test -run TestFlannelLease -v ./pkg/agent/flannel
```

租约测试覆盖空文件和有效网关。租约不完整时不得生成错误的 CNI 配置。

## 上游对照

[pkg/agent/flannel/flannel.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/flannel/flannel.go) · 上游内嵌多个后端。实验进程仅导入 VXLAN，使用实验管理员配置，省略出口地址伪装。

## 动手练习

### 基础

识别网络前缀。

提示 · 对网关应用掩码。

### 进阶

检查隧道。

提示 · 使用 iproute2。

### 挑战

测试不同网络的租约。

提示 · 改变第三个字节。

[参考答案](../exercises/19-flannel.md)

下一阶段 · [`stage-20-kube-proxy`](20-kube-proxy.md) · 通过 Service 访问工作负载
