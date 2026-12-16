# 实验指南

[English](../en/lab.md) · [课程索引](../../README.zh-CN.md) · [源码导读](source-guide.md)

## 从第一课开始

准备 Go 1.26.12 或更高版本、Make、Git 和 POSIX shell。请在干净的工作区操作，切换分支前保存自己的修改。每个分支包含对应教程中的代码。本地源码链接指向当前工作区，阅读早期实现前请先切换分支。

```sh
git switch stage-01-cli
make verify
./bin/k3s server
./bin/k3s agent
git diff stage-01-cli..stage-02-architecture -- pkg
git switch stage-02-architecture
make verify
git switch main
```

首组命令会打印各自的角色。第二阶段重点观察各组件的输出顺序。按照[课程大纲](course.md)逐个分支学习。第 21a 阶段将第 21 阶段的实验改为进程内嵌入 Kubernetes 命令。希望保留课程索引时，可以在独立工作区做实验。

```sh
git worktree add ../k3s-lesson stage-01-cli
```

## 准备完整实验环境

请使用**可重置的专用 Ubuntu 主机，启用 systemd 和 cgroup v2**。课程以 root 身份操作转发、iptables、nftables、CNI、控制组和网络命名空间。不要使用已有 Kubernetes 的主机，避免与 10.42.0.0/16、10.43.0.0/16 或 172.27.222.0/24 网段冲突。请勿对公网开放。目标主机需要 SSH 密钥登录、curl、iproute2、iptables、nftables、util-linux 和可用的 Ubuntu 软件源。实际验证环境为 Ubuntu 24.04.5 amd64。开发机需要 Skopeo、SSH 和 SCP。首次编译 Kubernetes 可能耗时数分钟。

```sh
export LAB_HOST=root@your-lab
export LAB_ARCH=amd64
make lab-setup
sh scripts/cache-all.sh
make verify
```

初始化写入目标机的 `/opt/k3s-from-scratch`，在此目录解压 Ubuntu 软件包，缺少 Helm 时下载。开发机按目标架构拉取 Linux [镜像清单](../../scripts/images.txt)中的镜像，传输归档，节点启动时由 containerd 导入。切换分支后重新初始化，镜像列表变化后更新缓存。构建和运行均不依赖本地上游源码。

macOS 上的 `make verify` 在本地进行单元测试、静态检查和竞态检查，在准备好的主机上运行完整工作负载。Linux 上该目标在本机执行，需要已准备好运行时工具的 Linux 实验目录。从另一台 Linux 开发机发起远程测试请用 `make test-e2e`。要在本地 Docker 中检查存储，先缓存 Linux BusyBox 镜像，再执行 `make test-docker`。可用 `TEST_IMAGE` 指定其他带 shell 的本地镜像。

## 检查运行中的集群

```sh
make lab-up SERVERS=1 AGENTS=2
make lab-status
ssh "$LAB_HOST" 'cd /opt/k3s-from-scratch && bin/kubectl --kubeconfig=.local/k3s/admin.kubeconfig get pods -A -o wide'
make lab-down
```

| SERVERS | 拓扑 | 数据目录 |
| --- | --- | --- |
| 1 | 完整服务端，通过 Kine 使用 SQLite | .local/k3s |
| 2 | 完整服务端与一个仅控制平面的服务端共享独立 etcd | .local/ha2 |
| 3 | 完整服务端和两个仅控制平面的服务端，运行三个嵌入式 etcd 成员 | .local/ha3 |

AGENTS 指定 0–9 个额外工作节点。每个节点拥有独立的网络命名空间与 systemd slice。同机进程共享内核、物理资源和故障域。完整服务端负责附加组件。仅控制平面的服务端没有 kubelet，因此不显示为工作节点。使用表中目录下的 admin.kubeconfig 访问集群，请妥善保护凭据。

切换拓扑或运行其他测试前，先停止持久实验。停止时移除实验网络并停止内置 Deployment，保留集群数据。停机前请删除自行创建的工作负载。停止脚本假设使用专用集群。演示使用临时数据。排查问题可在目标机查看 `journalctl -u k3s-course-local`、使用实验 kubeconfig 执行 `bin/kubectl describe pod`，以及执行 `ip netns list`。启动过程中就绪前可能短暂连接失败，应检查最终退出状态和[验收记录](verification.md)中的标记。

## 运维实验

```sh
make test-ha
make test-topology
make test-operations
make package
make test-distribution
```

请依次执行。这些测试会暂停及恢复实验进程、将快照还原到独立集群、轮换临时凭据、安装并卸载 systemd 单元。双服务端方案可单独用 `make lab-up SERVERS=2` 测试，也可在目标机实验目录将 bin 加入 PATH 后执行 `sh tests/ha.sh 2`。

## 手工安装分发包

在实验主机的 `/opt/k3s-from-scratch/dist` 中查找归档。请用可信副本核对摘要。归档包含运行时工具和镜像，排除实验数据目录。安装路径不能已被占用。

```sh
cd /opt/k3s-from-scratch/dist
sha256sum -c k3s-course-linux-x86_64.tar.gz.sha256
tar xzf k3s-course-linux-x86_64.tar.gz
cd k3s-course
sh scripts/install.sh
systemctl status k3s-course
systemctl restart k3s-course
systemctl stop k3s-course
systemctl start k3s-course
sh scripts/uninstall.sh
```

默认卸载保留 `/opt/k3s-course/.local` 下的状态。重装前请备份并移走保留数据。仅当安装实例可丢弃时，卸载时可选用 `sh scripts/uninstall.sh --purge` 删除整个安装目录。请另行备份 `/var/lib/k3s-course/storage` 下的本地卷。systemd 单元负责启动各临时组件单元。如果顶层单元活动但 API 不可用，请分别检查子单元。
