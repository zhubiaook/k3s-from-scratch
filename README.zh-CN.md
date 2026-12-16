# 从零实现 K3s

[English](README.md) · [大纲](docs/zh-CN/course.md) · [实验指南](docs/zh-CN/lab.md) · [架构](docs/zh-CN/architecture.md) · [源码导读](docs/zh-CN/source-guide.md) · [验收记录](docs/zh-CN/verification.md) · [扩展阅读](docs/zh-CN/extensions.md)

从两个 Go 子命令开始，一步步搭建能运行工作负载的 Linux 集群。**37 个可运行分支**各自引入可以观察的变化。课程独立实现编排层，从第 21a 阶段起在进程内运行真实 Kubernetes 命令。

## 第一课

准备 Go 1.26.12 或更新版本、Make 和 POSIX shell。可以将当前 main 工作区作为索引，在独立工作区运行第一课。

```sh
git worktree add ../k3s-lesson stage-01-cli
cd ../k3s-lesson
make verify
./bin/k3s server
./bin/k3s agent
git switch stage-02-architecture
git diff stage-01-cli..HEAD -- pkg
make verify
```

第一课分别输出 `role=server` 和 `role=agent`。第二课比较两个角色启动了哪些组件。请阅读当前运行分支对应的教程，每课都有故障实验、三级练习和独立参考答案。

## 最终集群

```mermaid
flowchart LR
    CLI --> Supervisor
    Supervisor --> API
    API --> Kine --> SQLite
    API --> Etcd
    Scheduler --> API
    Controllers --> API
    Agent --> Supervisor
    Agent --> Kubelet --> Containerd --> Pod
    Kubelet --> API
    Agent --> Flannel
    Agent --> Proxy
    Agent --> Policy
    API --> Addons
```

回到 **main** 工作区。准备一台可重置的 Ubuntu 主机，启用 systemd、cgroup v2 和 root 密钥登录，不应已有 Kubernetes 集群。实验会修改主机网络。请在开发机安装 Skopeo，开始前阅读[实验指南](docs/zh-CN/lab.md)。

```sh
export LAB_HOST=root@your-lab
export LAB_ARCH=amd64
make lab-setup
sh scripts/cache-all.sh
make verify
make test-ha
make test-topology
make test-operations
make package
make test-distribution
```

实验导入开发机拉取的镜像。多个节点在**同一台物理机**的不同网络命名空间中运行。课程简化了注册、负载均衡、网络策略、附加组件和升级流程，面向教学。详见[实现范围与验证边界](docs/zh-CN/verification.md)。

## 分支索引

### 整体架构

- VERIFIED · [`stage-01-cli`](docs/zh-CN/stages/01-cli.md) · 运行 server 和 agent 命令
- VERIFIED · [`stage-02-architecture`](docs/zh-CN/stages/02-architecture.md) · 观察模拟控制平面与节点组件的启动过程
- VERIFIED · [`stage-03-lifecycle`](docs/zh-CN/stages/03-lifecycle.md) · 取消并发任务并优雅退出
- VERIFIED · [`stage-04-configuration`](docs/zh-CN/stages/04-configuration.md) · 验证参数、环境变量和文件的配置优先级
- VERIFIED · [`stage-05-executor`](docs/zh-CN/stages/05-executor.md) · 按组件就绪状态控制启动顺序

### 集群基础

- VERIFIED · [`stage-06-supervisor`](docs/zh-CN/stages/06-supervisor.md) · 请求集群管理服务的 HTTP 接口
- VERIFIED · [`stage-07-pki`](docs/zh-CN/stages/07-pki.md) · 签发并验证 TLS 证书
- VERIFIED · [`stage-08-token`](docs/zh-CN/stages/08-token.md) · 接受有效令牌并拒绝无效令牌
- VERIFIED · [`stage-09-bootstrap`](docs/zh-CN/stages/09-bootstrap.md) · 初始化并重新加载集群引导数据
- VERIFIED · [`stage-10-registration`](docs/zh-CN/stages/10-registration.md) · 注册节点代理并验证节点身份

### 控制平面

- VERIFIED · [`stage-11-datastore`](docs/zh-CN/stages/11-datastore.md) · 用 Kine 和 SQLite 验证重启后数据仍在
- VERIFIED · [`stage-12-apiserver`](docs/zh-CN/stages/12-apiserver.md) · 启动真实 Kubernetes API 服务并检查就绪状态
- VERIFIED · [`stage-13-kubeconfig`](docs/zh-CN/stages/13-kubeconfig.md) · 使用生成的凭据通过 kubectl 查询 API
- VERIFIED · [`stage-14-controller-manager`](docs/zh-CN/stages/14-controller-manager.md) · 观察控制器协调副本数
- VERIFIED · [`stage-15-scheduler`](docs/zh-CN/stages/15-scheduler.md) · 用测试节点观察调度决策

### 工作负载

- VERIFIED · [`stage-16-containerd`](docs/zh-CN/stages/16-containerd.md) · 通过 CRI 检查运行中的 containerd
- VERIFIED · [`stage-17-kubelet`](docs/zh-CN/stages/17-kubelet.md) · 注册节点并启动使用宿主机网络的 Pod
- VERIFIED · [`stage-18-cni`](docs/zh-CN/stages/18-cni.md) · 将 Pod 接入本地网络
- VERIFIED · [`stage-19-flannel`](docs/zh-CN/stages/19-flannel.md) · 检查 Flannel 子网分配和路由
- VERIFIED · [`stage-20-kube-proxy`](docs/zh-CN/stages/20-kube-proxy.md) · 通过 Service 访问工作负载
- VERIFIED · [`stage-21-single-node`](docs/zh-CN/stages/21-single-node.md) · 以子进程运行 Kubernetes 组件，在单节点集群部署并访问应用
- VERIFIED · [`stage-21a-embedded-executor`](docs/zh-CN/stages/21a-embedded-executor.md) · 用进程内嵌入的 Kubernetes 命令运行相同工作负载，与第 21 阶段对比结果

### 多节点

- VERIFIED · [`stage-22-load-balancer`](docs/zh-CN/stages/22-load-balancer.md) · 观察节点代理切换服务端地址
- VERIFIED · [`stage-23-tunnel`](docs/zh-CN/stages/23-tunnel.md) · 验证服务端与节点代理之间的反向隧道
- VERIFIED · [`stage-24-multi-node`](docs/zh-CN/stages/24-multi-node.md) · 加入第二个节点并验证 Pod 跨节点通信
- VERIFIED · [`stage-25-network-policy`](docs/zh-CN/stages/25-network-policy.md) · 验证网络策略放行和阻断流量

### 内置服务

- VERIFIED · [`stage-26-manifests`](docs/zh-CN/stages/26-manifests.md) · 自动部署清单并安装 Helm Chart
- VERIFIED · [`stage-27-coredns`](docs/zh-CN/stages/27-coredns.md) · 在 Pod 内解析 Service 名称
- VERIFIED · [`stage-28-local-storage`](docs/zh-CN/stages/28-local-storage.md) · 替换 Pod 后验证 PVC 数据
- VERIFIED · [`stage-29-ingress`](docs/zh-CN/stages/29-ingress.md) · 通过 Traefik 转发 HTTP 请求
- VERIFIED · [`stage-30-servicelb`](docs/zh-CN/stages/30-servicelb.md) · 通过云控制器和 ServiceLB 暴露服务
- VERIFIED · [`stage-31-metrics`](docs/zh-CN/stages/31-metrics.md) · 通过 Metrics Server 查看资源用量

### 高可用与运维

- VERIFIED · [`stage-32-external-db`](docs/zh-CN/stages/32-external-db.md) · 多个服务端共享外部数据库
- VERIFIED · [`stage-33-embedded-etcd`](docs/zh-CN/stages/33-embedded-etcd.md) · 验证嵌入式 etcd 的多数派和故障切换
- VERIFIED · [`stage-34-snapshot`](docs/zh-CN/stages/34-snapshot.md) · 从快照恢复集群状态
- VERIFIED · [`stage-35-cluster-operations`](docs/zh-CN/stages/35-cluster-operations.md) · 轮换证书和令牌并验证 Secret 加密

### 分发

- VERIFIED · [`stage-36-distribution`](docs/zh-CN/stages/36-distribution.md) · 打包、安装、通过 systemd 运行、端到端验证并卸载

Apache-2.0 · 上游对照 [k3s-io/k3s @ e9ea7119](https://github.com/k3s-io/k3s/tree/e9ea7119a4f59ea0f01c66b2952abe376b10dd18)
