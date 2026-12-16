# 源码阅读指南

## 01-cli · 运行 server 和 agent 命令

[pkg/cli/cmds/app.go](../../pkg/cli/cmds/app.go) → [main.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/main.go)

从 main.go 开始。NewApp 将注入的两个函数绑定到 urfave 命令，RunContext 解析参数并选择一个处理函数。通过应用的 Writer 输出，测试就能捕获结果而无需替换标准输出。

上游用 initExecutor 包装处理函数。等到需要监管组件时再引入该步骤。

## 02-architecture · 观察模拟控制平面与节点组件的启动过程

[pkg/server/server.go](../../pkg/server/server.go) → [pkg/cli/server/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cli/server/server.go)

StartServer 依次调用 control.Server 和 agent.Run。工作节点命令跳过 control.Server。两条路径都传递同一个输出目标，测试可以直接检查轨迹。

上游服务端命令允许关闭本地节点代理。这里的协调函数始终包含它，并同步输出轨迹。

## 03-lifecycle · 取消并发任务并优雅退出

[pkg/daemons/executor/lifecycle.go](../../pkg/daemons/executor/lifecycle.go) → [pkg/signals/signals.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/signals/signals.go)

signal.NotifyContext 取消根上下文。各协程等待 Done，记录退出事件后返回。Wait 等待所有协程结束。互斥锁保护并发写入和首个错误。

上游在 pkg/signals 集中处理信号。这里由入口函数通过标准库负责取消。

## 04-configuration · 验证参数、环境变量和文件的配置优先级

[pkg/configfilearg/parser.go](../../pkg/configfilearg/parser.go) → [pkg/configfilearg/parser.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/configfilearg/parser.go)

Load 先设置默认值并严格解析 YAML。urfave 已处理命令行覆盖环境变量的规则。IsSet 防止缺失的参数抹掉文件值。Print 仅输出指定字段。

上游将配置转换成参数并支持增量配置目录。这里仅将一个显式指定的文件解析到结构体。

## 05-executor · 按组件就绪状态控制启动顺序

[pkg/daemons/executor/lifecycle.go](../../pkg/daemons/executor/lifecycle.go) → [pkg/daemons/executor/executor.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/executor/executor.go)

Supervise 等待工作协程调用 ready 关闭通道。提前失败时 cancel 记录原因并解除等待。Wait 回收已启动的协程。

上游为不同组件定义专门方法。这里使用小接口和有序列表，在接入真实组件前展示就绪机制。

## 06-supervisor · 请求集群管理服务的 HTTP 接口

[pkg/server/server.go](../../pkg/server/server.go) → [pkg/server/handlers/router.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/server/handlers/router.go)

StartServer 在启动工作协程前绑定端口。Serve 在协程中通过 done 报告结果。组件退出后 Shutdown 等待请求完成。

上游通过更长的处理链分发引导和 Kubernetes 流量。这里默认只在回环地址提供 HTTP 探针。

## 07-pki · 签发并验证 TLS 证书

[pkg/daemons/control/deps/cert.go](../../pkg/daemons/control/deps/cert.go) → [pkg/daemons/control/deps/deps.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/deps/deps.go)

LoadCA 在数据目录中创建或重载 ECDSA 密钥对。Server 填写 DNS 与 IP 备用名称。StartServer 用 tls.NewListener 包装套接字。演示只将 CA 公共证书交给 curl。

上游维护多个 CA 与组件身份。本阶段用一个实验 CA，每次启动重新签发服务证书。

## 08-token · 接受有效令牌并拒绝无效令牌

[pkg/clientaccess/token.go](../../pkg/clientaccess/token.go) → [pkg/clientaccess/token.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/clientaccess/token.go)

Secret 加载持久化令牌或生成新令牌。Require 在分发前检查 Authorization 头。演示显式信任公共 CA。

上游支持安全令牌解析和 CA 哈希。实验单独分发 CA 并使用简化的 Bearer 密钥。

## 09-bootstrap · 初始化并重新加载集群引导数据

[pkg/bootstrap/bootstrap.go](../../pkg/bootstrap/bootstrap.go) → [pkg/bootstrap/bootstrap.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/bootstrap/bootstrap.go)

Load 只在缺少 bootstrap.json 时初始化。返回已有状态前，将记录的指纹与 CA PEM 的 SHA-256 比较。受保护的接口用 JSON 返回可分发的字段。

上游还传输受保护的服务端引导文件。实验保留本地私钥，仅返回集群元数据。

## 10-registration · 注册节点代理并验证节点身份

[pkg/clientaccess/join.go](../../pkg/clientaccess/join.go) → [pkg/nodepassword/nodepassword.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/nodepassword/nodepassword.go)

Join 读取 CA、保存密码并提交节点请求头。Require 检查令牌，Registry.Ensure 在锁内比对密码摘要。注册成功返回集群标识。

上游可将节点凭据持久化为 Kubernetes Secret。这里注册使用本地文件，尚未创建 Kubernetes Node。

## 11-datastore · 用 Kine 和 SQLite 验证重启后数据仍在

[pkg/cluster/storage.go](../../pkg/cluster/storage.go) → [pkg/cluster/storage.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cluster/storage.go)

Open 绑定本地随机端口、启动 SQLite 后端并注册 Kine gRPC 桥。Close 先停止 RPC 再等待后端协程。TestRestart 使用真实 etcd 客户端。

上游还通过存储层加密保存引导文件。本阶段聚焦可信单用户实验机上的本地 gRPC 服务。

## 12-apiserver · 启动真实 Kubernetes API 服务并检查就绪状态

[pkg/daemons/control/apiserver.go](../../pkg/daemons/control/apiserver.go) → [pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go)

APIServer 构造参数和信任 CA 的探针。Process 启动同目录程序，通过 TLS 轮询并传播提前退出错误。子进程退出后再关闭存储。tools 模块固定 fork 版本并避免重复初始化信号处理。

上游构造组件参数后调用嵌入式执行器。这里单独启动 Kubernetes 子进程以观察生命周期。

## 13-kubeconfig · 使用生成的凭据通过 kubectl 查询 API

[pkg/clientaccess/kubeconfig.go](../../pkg/clientaccess/kubeconfig.go) → [pkg/clientaccess/kubeconfig.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/clientaccess/kubeconfig.go)

WriteConfig 把 CA、客户端证书和私钥嵌入权限为 0600 的文件。kubectl 子命令转发参数，尊重 KUBECONFIG，默认使用 .local/k3s/admin.kubeconfig。

上游为多个客户端提供辅助函数。这里使用专门的管理员身份。该文件拥有完整权限，请妥善保管。

## 14-controller-manager · 观察控制器协调副本数

[pkg/daemons/control/controller.go](../../pkg/daemons/control/controller.go) → [pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go)

Component 创建 system:kube-controller-manager 身份并启用独立服务账户。Process 等待健康端点。演示等待默认服务账户就绪后再创建部署。

上游支持多服务端和选主。单控制器实验关闭选主，使用独立代理 CA 管理聚合 API 身份。

## 15-scheduler · 用测试节点观察调度决策

[pkg/daemons/control/controller.go](../../pkg/daemons/control/controller.go) → [pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go)

StartServer 在控制器管理器后加入 kube-scheduler。专用系统身份观察未绑定 Pod。演示创建合成节点 classroom，更新 status 中的容量和 Ready，并移除启动污点。

上游内嵌调度器。这里独立运行并关闭选主，仅在本实验用合成节点代替 kubelet 状态。

## 16-containerd · 通过 CRI 检查运行中的 containerd

[pkg/agent/containerd/containerd.go](../../pkg/agent/containerd/containerd.go) → [pkg/agent/containerd/containerd.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/containerd/containerd.go)

Command 在数据目录生成 containerd v3 配置。Version 通过 Unix 套接字调用 CRI，再由 ctr 将归档导入 k8s.io。远端无需访问 Docker Hub。lab-setup 在开发机编译并在远端 /opt/k3s-from-scratch 解压 Ubuntu 软件包。

上游维护运行时模板和镜像监视器。实验使用启动时导入和 Ubuntu containerd 2.x。

## 17-kubelet · 注册节点并启动使用宿主机网络的 Pod

[pkg/daemons/agent/agent.go](../../pkg/daemons/agent/agent.go) → [pkg/daemons/agent/agent.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/agent/agent.go)

Kubelet 写入 system:node 身份和指向本地 CRI 套接字的配置。运行时与 kubelet 都使用 systemd 控制组。Pod 直接指定 local，跳过令牌挂载，用 Never 拉取策略运行 sleep。

上游组合更多 kubelet 参数。实验显式提供运行时套接字、身份、服务地址和实验目录。

## 18-cni · 将 Pod 接入本地网络

[pkg/agent/flannel/setup.go](../../pkg/agent/flannel/setup.go) → [pkg/agent/flannel/setup_linux.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/flannel/setup_linux.go)

WriteBridge 在启动 containerd 前生成 CNI 清单。bridge 插件通过 veth 对接入 course0，host-local 在实验目录保存租约。演示等待节点就绪后由调度器绑定 nginx。

K3s 从 Flannel 获取网络设置。这里先使用固定子网观察本地 CNI 路径，再引入覆盖网络。

## 19-flannel · 检查 Flannel 子网分配和路由

[pkg/agent/flannel/flannel.go](../../pkg/agent/flannel/flannel.go) → [pkg/agent/flannel/flannel.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/flannel/flannel.go)

tools/flanneld 通过 Kubernetes 子网管理器注册真实 VXLAN 后端。Command 等待 subnet.env。parseLease 将网关地址转换为子网，并将通告的 MTU 传给网桥插件。

上游内嵌多个后端。实验进程仅导入 VXLAN，使用实验管理员配置，省略出口地址伪装。

## 20-kube-proxy · 通过 Service 访问工作负载

[pkg/daemons/agent/agent.go](../../pkg/daemons/agent/agent.go) → [pkg/daemons/agent/agent.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/agent/agent.go)

Proxy 创建 system:kube-proxy 客户端，选择 iptables 并等待本地健康检查。演示暴露带标签的 Pod。EndpointSlice 与内核规则异步更新，curl 会短暂重试。

上游支持自定义代理参数。这里固定使用 iptables 并禁用自动调整连接跟踪参数。

## 21-single-node · 以子进程运行 Kubernetes 组件，在单节点集群部署并访问应用

[pkg/server/server.go](../../pkg/server/server.go) → [pkg/server/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/server/server.go)

StartServer 构造完整命令表，执行器现在拒绝缺失组件。scripts/demo.sh 验证 Pod 和 Service 后创建两个副本，删除一个 Pod，等待恢复两个就绪副本，再缩容到一个。

上游通常在进程内运行 Kubernetes 命令。本分支保留独立子进程以供观察和后续对比。

## 21a-embedded-executor · 用进程内嵌入的 Kubernetes 命令运行相同工作负载，与第 21 阶段对比结果

[pkg/executor/embed/embedded_linux.go](../../pkg/executor/embed/embedded_linux.go) → [pkg/executor/embed/embed.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/executor/embed/embed.go)

Embedded 选择 Cobra 命令，传递原参数并调用 ExecuteContext。每次就绪均需真实 HTTP 探针通过。Flannel 和 containerd 仍为子进程。部分工作协程存活至进程退出，取消后为内嵌命令设置有限等待时间。

上游为各内嵌组件提供专用方法。实验在不同执行方式间复用同一个命令描述。

## 22-load-balancer · 观察节点代理切换服务端地址

[pkg/agent/loadbalancer/servers.go](../../pkg/agent/loadbalancer/servers.go) → [pkg/agent/loadbalancer/servers.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/loadbalancer/servers.go)

Pool.Select 原子轮换起始下标并检查 /ping。Join 使用选中的 URL 和原信任根。注册被拒绝时直接返回错误，不重放请求。

上游维护后端健康和连接权重。实验按请求选择，权重相同。

## 23-tunnel · 验证服务端与节点代理之间的反向隧道

[pkg/agent/tunnel/tunnel.go](../../pkg/agent/tunnel/tunnel.go) → [pkg/agent/tunnel/tunnel.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/tunnel/tunnel.go)

Join 记录选中地址。Run 使用已注册身份建立 TLS WebSocket。reverseRoutes 检查两种凭据后才允许转发。唯一目标是本地身份处理函数。

上游支持转发选定的 kubelet 和工作负载流量。实验反向通道目前只提供身份探针。

## 24-multi-node · 加入第二个节点并验证 Pod 跨节点通信

[pkg/agent/run.go](../../pkg/agent/run.go) → [pkg/agent/run.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/run.go)

Configure 组装四个命令。Join 写入签发的凭据。errgroup 管理节点和反向连接，退出时同时取消。实验用 nsenter 切换网络，用独立 systemd slice 避免 kubelet 清理另一节点的控制组。

课程通过认证的 TLS 传输签名凭据。上游还有更多引导与续期流程。同一物理机共享内核和故障域。

## 25-network-policy · 验证网络策略放行和阻断流量

[pkg/agent/netpol/netpol.go](../../pkg/agent/netpol/netpol.go) → [pkg/agent/netpol/netpol.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/netpol/netpol.go)

Run 每秒查询 API。Batch 展开选择器，先输出放行规则，再为每个隔离 IP 输出丢弃规则。两个钩子分别检查入站和出站。监督器取消 Run，控制器删除自有规则表。

上游集成 kube-router。教学编译器处理 IPv4 转发流量、选择器、地址块和数字端口，跳过命名端口放行规则。同桥流量依赖网桥过滤。轮询存在收敛窗口，请勿用于生产隔离。

## 26-manifests · 自动部署清单并安装 Helm Chart

[pkg/deploy/controller.go](../../pkg/deploy/controller.go) → [pkg/deploy/controller.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/deploy/controller.go)

Stage 把默认文件写入数据目录的 manifests 下。Run 启动时安装 Chart，每五秒重新应用顶层 YAML。取消上下文会停止定时器和子进程。

上游跟踪 AddOn 和 HelmChart 对象。这里每次服务启动执行一次 Helm，仅普通清单定期修复漂移，不自动清理。

## 27-coredns · 在 Pod 内解析 Service 名称

[manifests/coredns.yaml](../../manifests/coredns.yaml) → [manifests/coredns.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/coredns.yaml)

kubelet 将 10.43.0.10 写入 Pod 的 DNS 配置。kube-dns 服务转发到 CoreDNS，后者使用服务账号监听 Service 和 EndpointSlice。脚本比较解析结果与 API 的记录。

上游清单适配为单 IPv4 域，NodeHosts 使用静态空文件。外部解析取决于能否路由到主机上游解析器。

## 28-local-storage · 替换 Pod 后验证 PVC 数据

[manifests/local-storage.yaml](../../manifests/local-storage.yaml) → [manifests/local-storage.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/local-storage.yaml)

存储类等待首个使用者。辅助 Pod 在 /var/lib/k3s-course/storage 下创建目录。供应器绑定具有节点亲和性的 PV。脚本删除写入 Pod 后才创建读取 Pod。

使用上游供应器，明确指定实验根目录与缓存的辅助镜像。申请容量不会设置磁盘配额。

## 29-ingress · 通过 Traefik 转发 HTTP 请求

[manifests/traefik.yaml](../../manifests/traefik.yaml) → [manifests/traefik.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/traefik.yaml)

Deployment 在 8000 端口启动 Traefik。Service 暴露 80 端口。IngressClass 选定控制器，控制器通过自身服务账号读取 Ingress 和 EndpointSlice。

上游安装两个 Helm Chart。本阶段用精简清单启用 Kubernetes Ingress 提供程序，省略 TLS 自动化和自定义路由资源。

## 30-servicelb · 通过云控制器和 ServiceLB 暴露服务

[pkg/cloudprovider/servicelb.go](../../pkg/cloudprovider/servicelb.go) → [pkg/cloudprovider/servicelb.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cloudprovider/servicelb.go)

受监督的控制器每两秒列出 Service。desired 将对应 Service 设为属主，每个端口生成一个容器。就绪 Pod 的主机地址写入状态。上下文取消后停止轮询。

精简云控制器为默认类 IPv4 Service 实现负载均衡职责，使用 Cluster 流量策略，省略节点池和云实例发现。实验允许命名空间内的 IPv4 转发，并授予辅助容器 NET_ADMIN。

## 31-metrics · 通过 Metrics Server 查看资源用量

[manifests/metrics-server-deployment.yaml](../../manifests/metrics-server-deployment.yaml) → [manifests/metrics-server/metrics-server-deployment.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/metrics-server/metrics-server-deployment.yaml)

Metrics Server 向 kubelet 认证，使用挂载的 CA 验证其证书，每 15 秒采样。APIService 将 metrics.k8s.io 请求转发给对应服务。

上游清单适配了缓存镜像、内部 IP 和实验 CA。未安装历史监控后端。

## 32-external-db · 多个服务端共享外部数据库

[pkg/cluster/storage.go](../../pkg/cluster/storage.go) → [pkg/cluster/cluster.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cluster/cluster.go)

未指定端点时 Connect 保留 SQLite 路径。Prepare 创建独立存储凭据。scripts/ha.sh 将引导文件分发到仅控制平面的服务端，两个服务端启用选主。外部进程由实验脚本管理。

课程使用双向 TLS 访问外部 etcd，在本机 root 权限下分发引导文件。上游还通过 Kine 支持外部 SQL 和加密引导分发。

## 33-embedded-etcd · 验证嵌入式 etcd 的多数派和故障切换

[pkg/etcd/etcd.go](../../pkg/etcd/etcd.go) → [pkg/etcd/etcd.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/etcd/etcd.go)

每个服务端启动嵌入式成员，等待就绪后将 API 指向本地成员。成员间通信和客户端端口都要求双向 TLS。Kubernetes 命令停止后服务端关闭 etcd。

用静态成员代替上游发现和学习者晋升。实验显式切换 API 客户端。所有成员共用一台物理机，因此不能证明能容忍主机故障。

## 34-snapshot · 从快照恢复集群状态

[pkg/etcd/snapshot.go](../../pkg/etcd/snapshot.go) → [pkg/etcd/snapshot.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/etcd/snapshot.go)

Save 从一个认证端点把快照写入临时目录，发布新文件时拒绝覆盖。Restore 校验哈希、提升修订号并引导新单成员。配套引导密钥需另行保留。

仅实现本地按需快照和还原至新单成员。上游另有定时、保留和对象存储。

## 35-cluster-operations · 轮换证书和令牌并验证 Secret 加密

[pkg/cli/operations/operations.go](../../pkg/cli/operations/operations.go) → [pkg/cli/secretsencrypt/secrets_encrypt.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cli/secretsencrypt/secrets_encrypt.go)

停机时 operations certificate 在同一 CA 下更新服务凭据，token 替换加入令牌，rotate-key 将新 AES 密钥放到首位。重启加载配置。在线 rewrite 更新 Secret 注解以触发写入。

实验采用离线轮换，保留旧密钥和 identity 读取回退，验证单服务端迁移。省略 CA 替换和上游分布式轮换协调。请保护数据目录和快照。

## 36-distribution · 打包、安装、通过 systemd 运行、端到端验证并卸载

[scripts/install.sh](../../scripts/install.sh) → [install.sh](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/install.sh)

package.sh 包含选定的可执行文件、运行时依赖、缓存镜像及脚本。systemd 单元将启停交给 cluster.sh。tests/distribution.sh 在 /opt/k3s-course 创建一次性安装。

上游分发自解压二进制并提供适配平台的安装程序。课程使用 Linux 归档、固定安装目录与 systemd，省略自动升级、回滚及跨主机安装程序。
