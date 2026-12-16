# 扩展阅读

下列项目是上游架构导读，未纳入必修阶段验收。

## 无根模式

用户命名空间改变 UID 映射及挂载归属，端口转发需要跨越网络边界。课程中的 kubelet 与主机网络实验使用 root。

[pkg/rootless/rootless.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/rootless/rootless.go)

## Windows 节点

Windows 有自己的运行时路径、套接字和网络配置。本项目的 Linux 控制组、CNI 网桥和 systemd 设置无法直接复用。

[pkg/agent/containerd/config_windows.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/containerd/config_windows.go)

## Spegel 镜像共享

对等发现与镜像仓库代理允许节点交换镜像层。本项目在 kubelet 启动前让各节点导入实验缓存归档。

[pkg/spegel/registry.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/spegel/registry.go)

## 虚拟专用网络

VPN 在配置覆盖网络前选取节点可达地址。本实验以私有网桥作为底层网络，以 VXLAN 作为覆盖网络。

[pkg/vpn/vpn.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/vpn/vpn.go)

## S3 快照

对象存储客户端在本地快照创建后处理凭据、上传、取回与保留。恢复所需的密钥需单独安全备份。

[pkg/etcd/s3/s3.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/etcd/s3/s3.go)

## GPU 与其他运行时

运行时发现会配置 containerd 处理程序，RuntimeClass 为 Pod 选择处理程序。设备分配还需要设备插件或等效驱动。课程使用 runc。

[pkg/agent/containerd/runtimes.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/containerd/runtimes.go)

## 离线安装

镜像导入先于 Pod 创建。分发包包含在联网系统准备的二进制与镜像归档。首次初始化仍需 Ubuntu 软件包与 Helm，完全断网安装尚未验证。

[pkg/agent/containerd/containerd.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/containerd/containerd.go)

## 替代 CNI 后端

替换 Flannel 需要根据插件匹配地址分配、路由、MTU、策略和主机端口能力，避免多个组件同时写入 CNI 配置目录。

[pkg/agent/flannel/setup.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/flannel/setup.go)

## Gateway API

CRD 定义 GatewayClass、Gateway 与路由。兼容控制器负责协调监听器和关联路由。课程使用 Traefik 的 Kubernetes Ingress 提供程序。

[manifests/gateway-api-crd.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/gateway-api-crd.yaml)
