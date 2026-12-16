# 28-local-storage · 替换 Pod 后验证 PVC 数据

上一阶段 · [`stage-27-coredns`](27-coredns.md) · 在 Pod 内解析 Service 名称

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-28-local-storage`。

## 为什么引入这一步

删除 Pod 会销毁容器可写层。本地持久卷让同一节点上的替代 Pod 可以继续读取笔记。

```mermaid
flowchart LR
    PVC --> Scheduler
    Scheduler --> Provisioner
    Provisioner --> HelperPod --> Directory
    Writer --> Directory
    Reader --> Directory
```

## 源码导读

[manifests/local-storage.yaml](../../../manifests/local-storage.yaml) · 存储类等待首个使用者。辅助 Pod 在 /var/lib/k3s-course/storage 下创建目录。供应器绑定具有节点亲和性的 PV。脚本删除写入 Pod 后才创建读取 Pod。

## 动手实验

```sh
make lab-setup
sh scripts/cache-all.sh
make verify
```

storage=ok 表示读取者从 /data/note 读到了 persisted，且删除 PVC 后对应 PV 已消失。

## 故障实验

```sh
make lab-up
make lab-status
```

在全新环境中省去辅助镜像，实验过程中用 kubectl describe pvc notebook 观察 PVC 事件。重试前恢复缓存。

## 上游对照

[manifests/local-storage.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/local-storage.yaml) · 使用上游供应器，明确指定实验根目录与缓存的辅助镜像。申请容量不会设置磁盘配额。

## 动手练习

### 基础

哪个策略删除数据？

提示 · 查看存储类。

### 进阶

为什么等待使用者？

提示 · 查看 volumeBindingMode。

### 挑战

选定节点故障后会怎样？

提示 · 比较替换和复制。

[参考答案](../exercises/28-local-storage.md)

下一阶段 · [`stage-29-ingress`](29-ingress.md) · 通过 Traefik 转发 HTTP 请求
