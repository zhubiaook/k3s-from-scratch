# 16-containerd · 通过 CRI 检查运行中的 containerd

上一阶段 · [`stage-15-scheduler`](15-scheduler.md) · 用测试节点观察调度决策

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-16-containerd`。

## 为什么引入这一步

真实运行时依赖 Linux 命名空间和控制组。准备独立的 Ubuntu 24.04 AMD64 主机，具备 SSH、apt、systemd 和 root 权限。替换下方地址，并在开发机安装 Skopeo。

```mermaid
flowchart LR
    K3s --> containerd
    containerd --> CRI
    archives --> ctr
    ctr --> containerd
```

## 源码导读

[pkg/agent/containerd/containerd.go](../../../pkg/agent/containerd/containerd.go) · Command 在数据目录生成 containerd v3 配置。Version 通过 Unix 套接字调用 CRI，再由 ctr 将归档导入 k8s.io。远端无需访问 Docker Hub。lab-setup 在开发机编译并在远端 /opt/k3s-from-scratch 解压 Ubuntu 软件包。

## 动手实验

```sh
export LAB_HOST=root@your-lab
make lab-setup
sh scripts/cache-image.sh registry.k8s.io/pause:3.10.1
sh scripts/cache-image.sh docker.io/library/nginx:1.27-alpine
make verify
```

预期出现 ready node=containerd 和两个镜像名。常驻实验停止后可用 make test-e2e 重复远程验证。make lab-up 启动常驻实例，make lab-status 检查状态，make lab-down 停止。

## 故障实验

```sh
go test -v ./pkg/agent/containerd -run TestPaths
```

检查 TestPaths 生成的套接字路径，临时修改期望名称以观察不匹配。本阶段只有运行时就绪，缺少 CNI 配置符合预期。

## 上游对照

[pkg/agent/containerd/containerd.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/containerd/containerd.go) · 上游维护运行时模板和镜像监视器。实验使用启动时导入和 Ubuntu containerd 2.x。

## 动手练习

### 基础

找到 CRI 命名空间。

提示 · 查看 demo.sh。

### 进阶

检查运行时。

提示 · 使用常驻实验。

### 挑战

测试不存在的套接字。

提示 · 用临时路径调用 Version。

[参考答案](../exercises/16-containerd.md)

下一阶段 · [`stage-17-kubelet`](17-kubelet.md) · 注册节点并启动使用宿主机网络的 Pod
