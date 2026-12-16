# K3s from Scratch

[English](README.md) · [大纲](docs/zh-CN/course.md) · [架构](docs/zh-CN/architecture.md) · [源码导读](docs/zh-CN/source-guide.md)

**37/37** · [打包、安装、通过 systemd 运行、端到端验证并卸载](docs/zh-CN/stages/36-distribution.md)

可运行的 Go 实现、Linux 集群实验与 systemd 分发包。请使用可重置的 Ubuntu 实验机，安装前阅读实验指南。


```mermaid
flowchart LR
    Build --> Archive
    Images --> Archive
    Archive --> Install
    Install --> Systemd --> Cluster
    Cluster --> Verify --> Uninstall
```


准备 Go 1.26.12 或更高版本、Make 和 POSIX shell。在仓库根目录执行。

```sh
export LAB_HOST=root@your-lab
make lab-setup
sh scripts/cache-all.sh
make verify
```

上一阶段 · `stage-35-cluster-operations` · 轮换证书和令牌并验证 Secret 加密

下一阶段 · —

## 当前分支的进度

- VERIFIED · [stage-01-cli](docs/zh-CN/stages/01-cli.md) · 运行 server 和 agent 命令
- VERIFIED · [stage-02-architecture](docs/zh-CN/stages/02-architecture.md) · 观察模拟控制平面与节点组件的启动过程
- VERIFIED · [stage-03-lifecycle](docs/zh-CN/stages/03-lifecycle.md) · 取消并发任务并优雅退出
- VERIFIED · [stage-04-configuration](docs/zh-CN/stages/04-configuration.md) · 验证参数、环境变量和文件的配置优先级
- VERIFIED · [stage-05-executor](docs/zh-CN/stages/05-executor.md) · 按组件就绪状态控制启动顺序
- VERIFIED · [stage-06-supervisor](docs/zh-CN/stages/06-supervisor.md) · 请求集群管理服务的 HTTP 接口
- VERIFIED · [stage-07-pki](docs/zh-CN/stages/07-pki.md) · 签发并验证 TLS 证书
- VERIFIED · [stage-08-token](docs/zh-CN/stages/08-token.md) · 接受有效令牌并拒绝无效令牌
- VERIFIED · [stage-09-bootstrap](docs/zh-CN/stages/09-bootstrap.md) · 初始化并重新加载集群引导数据
- VERIFIED · [stage-10-registration](docs/zh-CN/stages/10-registration.md) · 注册节点代理并验证节点身份
- VERIFIED · [stage-11-datastore](docs/zh-CN/stages/11-datastore.md) · 用 Kine 和 SQLite 验证重启后数据仍在
- VERIFIED · [stage-12-apiserver](docs/zh-CN/stages/12-apiserver.md) · 启动真实 Kubernetes API 服务并检查就绪状态
- VERIFIED · [stage-13-kubeconfig](docs/zh-CN/stages/13-kubeconfig.md) · 使用生成的凭据通过 kubectl 查询 API
- VERIFIED · [stage-14-controller-manager](docs/zh-CN/stages/14-controller-manager.md) · 观察控制器协调副本数
- VERIFIED · [stage-15-scheduler](docs/zh-CN/stages/15-scheduler.md) · 用测试节点观察调度决策
- VERIFIED · [stage-16-containerd](docs/zh-CN/stages/16-containerd.md) · 通过 CRI 检查运行中的 containerd
- VERIFIED · [stage-17-kubelet](docs/zh-CN/stages/17-kubelet.md) · 注册节点并启动使用宿主机网络的 Pod
- VERIFIED · [stage-18-cni](docs/zh-CN/stages/18-cni.md) · 将 Pod 接入本地网络
- VERIFIED · [stage-19-flannel](docs/zh-CN/stages/19-flannel.md) · 检查 Flannel 子网分配和路由
- VERIFIED · [stage-20-kube-proxy](docs/zh-CN/stages/20-kube-proxy.md) · 通过 Service 访问工作负载
- VERIFIED · [stage-21-single-node](docs/zh-CN/stages/21-single-node.md) · 以子进程运行 Kubernetes 组件，在单节点集群部署并访问应用
- VERIFIED · [stage-21a-embedded-executor](docs/zh-CN/stages/21a-embedded-executor.md) · 用进程内嵌入的 Kubernetes 命令运行相同工作负载，与第 21 阶段对比结果
- VERIFIED · [stage-22-load-balancer](docs/zh-CN/stages/22-load-balancer.md) · 观察节点代理切换服务端地址
- VERIFIED · [stage-23-tunnel](docs/zh-CN/stages/23-tunnel.md) · 验证服务端与节点代理之间的反向隧道
- VERIFIED · [stage-24-multi-node](docs/zh-CN/stages/24-multi-node.md) · 加入第二个节点并验证 Pod 跨节点通信
- VERIFIED · [stage-25-network-policy](docs/zh-CN/stages/25-network-policy.md) · 验证网络策略放行和阻断流量
- VERIFIED · [stage-26-manifests](docs/zh-CN/stages/26-manifests.md) · 自动部署清单并安装 Helm Chart
- VERIFIED · [stage-27-coredns](docs/zh-CN/stages/27-coredns.md) · 在 Pod 内解析 Service 名称
- VERIFIED · [stage-28-local-storage](docs/zh-CN/stages/28-local-storage.md) · 替换 Pod 后验证 PVC 数据
- VERIFIED · [stage-29-ingress](docs/zh-CN/stages/29-ingress.md) · 通过 Traefik 转发 HTTP 请求
- VERIFIED · [stage-30-servicelb](docs/zh-CN/stages/30-servicelb.md) · 通过云控制器和 ServiceLB 暴露服务
- VERIFIED · [stage-31-metrics](docs/zh-CN/stages/31-metrics.md) · 通过 Metrics Server 查看资源用量
- VERIFIED · [stage-32-external-db](docs/zh-CN/stages/32-external-db.md) · 多个服务端共享外部数据库
- VERIFIED · [stage-33-embedded-etcd](docs/zh-CN/stages/33-embedded-etcd.md) · 验证嵌入式 etcd 的多数派和故障切换
- VERIFIED · [stage-34-snapshot](docs/zh-CN/stages/34-snapshot.md) · 从快照恢复集群状态
- VERIFIED · [stage-35-cluster-operations](docs/zh-CN/stages/35-cluster-operations.md) · 轮换证书和令牌并验证 Secret 加密
- VERIFIED · [stage-36-distribution](docs/zh-CN/stages/36-distribution.md) · 打包、安装、通过 systemd 运行、端到端验证并卸载
