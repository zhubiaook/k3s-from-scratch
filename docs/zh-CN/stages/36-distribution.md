# 36-distribution · 打包、安装、通过 systemd 运行、端到端验证并卸载

上一阶段 · [`stage-35-cluster-operations`](35-cluster-operations.md) · 轮换证书和令牌并验证 Secret 加密

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-36-distribution`。

## 为什么引入这一步

可运行的发行包需要让工具、缓存镜像、状态和服务生命周期在重启前后保持一致。

```mermaid
flowchart LR
    Build --> Archive
    Images --> Archive
    Archive --> Install
    Install --> Systemd --> Cluster
    Cluster --> Verify --> Uninstall
```

## 源码导读

[scripts/install.sh](../../../scripts/install.sh) · package.sh 包含选定的可执行文件、运行时依赖、缓存镜像及脚本。systemd 单元将启停交给 cluster.sh。tests/distribution.sh 在 /opt/k3s-course 创建一次性安装。

## 动手实验

```sh
make lab-setup
sh scripts/cache-all.sh
make package
make test-distribution
```

在干净的专用 Ubuntu 实验机上检查 SHA-256 结果、CoreDNS 发布和 distribution=ok。ConfigMap 在重启后仍可读取。测试只清除其临时安装，构建产物保留在实验机的 dist 目录。

## 故障实验

```sh
make test-distribution
```

已存在 /opt/k3s-course 或服务单元时，测试在安装前停止。手工安装时 uninstall.sh 默认保留状态，--purge 会删除整个安装目录。请将备份保存在其他位置。

## 上游对照

[install.sh](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/install.sh) · 上游分发自解压二进制并提供适配平台的安装程序。课程使用 Linux 归档、固定安装目录与 systemd，省略自动升级、回滚及跨主机安装程序。

## 动手练习

### 基础

为什么归档可跨实验使用？

提示 · 查看 cp -L。

### 进阶

哪条命令启动集群？

提示 · 阅读单元文件。

### 挑战

升级应保留什么？

提示 · 跟踪 restart-proof。

[参考答案](../exercises/36-distribution.md)

下一阶段 · —
