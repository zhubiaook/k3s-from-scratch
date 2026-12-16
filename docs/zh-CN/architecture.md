# 架构演进

## 01-cli · 运行 server 和 agent 命令


```mermaid
flowchart LR
    main --> NewApp
    NewApp --> server.Run
    NewApp --> agent.Run
```

同一个程序需要在读取集群状态前分辨控制平面主机和工作节点。试着跟踪命令名如何决定执行路径。

## 02-architecture · 观察模拟控制平面与节点组件的启动过程


```mermaid
flowchart LR
    server --> control.Server
    server --> agent.Run
    worker --> agent.Run
```

一台机器既能调度又能运行工作负载。比较两份组件清单，判断两种角色能否共存。

## 03-lifecycle · 取消并发任务并优雅退出


```mermaid
flowchart LR
    SIGTERM --> NotifyContext
    NotifyContext --> workers
    workers --> Wait
```

服务端现在持续运行直到收到中断。如果 main 启动工作协程后立即返回，它们就来不及清理资源。

## 04-configuration · 验证参数、环境变量和文件的配置优先级


```mermaid
flowchart LR
    defaults --> YAML
    YAML --> environment
    environment --> flags
    flags --> validation
```

多台实验节点可共享一个 YAML 文件，并分别设置自己的身份。无需启动工作协程即可检查解析结果。

## 05-executor · 按组件就绪状态控制启动顺序


```mermaid
flowchart LR
    store --> API
    API --> controllers
    controllers --> scheduler
    scheduler --> node
```

存储必须在 API 启动前接受请求。组件发出就绪信号后仍需继续运行。

## 06-supervisor · 请求集群管理服务的 HTTP 接口


```mermaid
flowchart LR
    client --> listener
    listener --> ServeMux
    ServeMux --> ping
```

节点需要一个可实际访问的地址。用简单的 HTTP 路由先检查连通性，再处理凭据。

## 07-pki · 签发并验证 TLS 证书


```mermaid
flowchart LR
    CA --> certificate
    certificate --> supervisor
    CA --> curl
    curl --> supervisor
```

仅靠管理服务地址无法确定身份。客户端需要信任签发者，证书还必须覆盖所访问的主机。

## 08-token · 接受有效令牌并拒绝无效令牌


```mermaid
flowchart LR
    agent --> TLS
    TLS --> Require
    Require --> config
```

TLS 识别服务端，服务端也需要判断客户端是否有权请求集群配置。

## 09-bootstrap · 初始化并重新加载集群引导数据


```mermaid
flowchart LR
    CA --> Load
    Load --> disk
    Load --> config
    config --> agent
```

每次重启重新生成集群标识会让节点悄然加入其他集群。将网络范围、CA 指纹与标识共同持久化。

## 10-registration · 注册节点代理并验证节点身份


```mermaid
flowchart LR
    agent --> Join
    Join --> HTTPS
    HTTPS --> Registry
    Registry --> bootstrap
```

集群令牌允许新成员加入。独立随机密码将返回的节点绑定到原名称，避免其他令牌持有者直接冒用。

## 11-datastore · 用 Kine 和 SQLite 验证重启后数据仍在


```mermaid
flowchart LR
    client --> gRPC
    gRPC --> Kine
    Kine --> SQLite
```

Kubernetes 使用 etcd API。Kine 将操作翻译为 SQL，让单机无需部署 etcd 集群就能持久化对象。

## 12-apiserver · 启动真实 Kubernetes API 服务并检查就绪状态


```mermaid
flowchart LR
    Supervisor --> Process
    Process --> API
    API --> Kine
    Kine --> SQLite
    Probe --> API
```

子进程存在时可能还在安装资源。只有 /readyz 成功后才启动依赖 Kubernetes 的组件。

## 13-kubeconfig · 使用生成的凭据通过 kubectl 查询 API


```mermaid
flowchart LR
    CA --> admin
    admin --> kubeconfig
    kubeconfig --> kubectl
    kubectl --> API
    API --> Kine
```

加入令牌负责注册，Kubernetes 有独立的身份体系。这里为临时实验签发管理员证书。

## 14-controller-manager · 观察控制器协调副本数


```mermaid
flowchart LR
    Deployment --> controller
    controller --> ReplicaSet
    ReplicaSet --> PodA
    ReplicaSet --> PodB
```

写入 API 只保存期望状态。控制器比较期望和观察到的对象，创建缺失资源。

## 15-scheduler · 用测试节点观察调度决策


```mermaid
flowchart LR
    Pods --> Scheduler
    Node --> Scheduler
    Scheduler --> Binding
    Binding --> API
```

控制器创建尚无目标节点的 Pod。调度器选择可行节点并通过 API 记录绑定。安装运行时前就可以观察此决策。

## 16-containerd · 通过 CRI 检查运行中的 containerd


```mermaid
flowchart LR
    K3s --> containerd
    containerd --> CRI
    archives --> ctr
    ctr --> containerd
```

真实运行时依赖 Linux 命名空间和控制组。准备独立的 Ubuntu 24.04 AMD64 主机，具备 SSH、apt、systemd 和 root 权限。替换下方地址，并在开发机安装 Skopeo。

## 17-kubelet · 注册节点并启动使用宿主机网络的 Pod


```mermaid
flowchart LR
    API --> kubelet
    kubelet --> CRI
    CRI --> containerd
    containerd --> witness
```

先完成 README 的镜像缓存步骤。要区分调度绑定与真实容器，可在配置 CNI 前运行一个使用宿主机网络的 Pod。

## 18-cni · 将 Pod 接入本地网络


```mermaid
flowchart LR
    kubelet --> CRI
    CRI --> bridge
    bridge --> IPAM
    IPAM --> Pod
```

第 17 阶段共享宿主机网络。独立 Pod 地址需要虚拟链路、网关和分配器。使用 README 的专用 Ubuntu 主机和缓存镜像。

## 19-flannel · 检查 Flannel 子网分配和路由


```mermaid
flowchart LR
    Node --> PodCIDR
    PodCIDR --> Flannel
    Flannel --> VXLAN
    Flannel --> lease
    lease --> CNI
```

固定子网在多节点上会造成地址重叠。让节点控制器分配 PodCIDR，再交给 Flannel 管理覆盖网络。

## 20-kube-proxy · 通过 Service 访问工作负载


```mermaid
flowchart LR
    client --> ClusterIP
    ClusterIP --> iptables
    iptables --> Pod
    EndpointSlice --> proxy
    proxy --> iptables
```

Pod 沙箱被替换时地址可能变化。Service 提供固定入口，由 kube-proxy 更新转发规则。

## 21-single-node · 以子进程运行 Kubernetes 组件，在单节点集群部署并访问应用


```mermaid
flowchart LR
    Kine --> API
    API --> controllers
    controllers --> scheduler
    scheduler --> kubelet
    kubelet --> containerd
    Flannel --> CNI
    Service --> proxy
    proxy --> nginx
```

首次请求成功尚未验证调谐。实验保持 Service 地址不变，替换一个副本，再调整期望副本数。

## 21a-embedded-executor · 用进程内嵌入的 Kubernetes 命令运行相同工作负载，与第 21 阶段对比结果


```mermaid
flowchart LR
    K3s --> Embedded
    Embedded --> API
    Embedded --> controllers
    Embedded --> scheduler
    Embedded --> kubelet
    Embedded --> proxy
    K3s --> containerd
    K3s --> Flannel
```

保留第 21 阶段的 API 参数和就绪探针，重复相同工作负载。本阶段改变执行边界，五个 Kubernetes 命令共享一个进程和一套日志配置。

## 22-load-balancer · 观察节点代理切换服务端地址


```mermaid
flowchart LR
    agent --> Pool
    Pool --> A
    Pool --> B
    B --> register
```

首个管理地址不可用时节点仍需要加入。提供多个 HTTPS 地址，逐一探测后再发送注册请求。

## 23-tunnel · 验证服务端与节点代理之间的反向隧道


```mermaid
flowchart LR
    Agent --> WebSocket
    WebSocket --> Supervisor
    Supervisor --> Hub
    Hub --> Identity
```

节点可以主动连接服务端，而服务端有时无法主动访问节点。通过节点建立的 WebSocket 可以反向发送请求。

## 24-multi-node · 加入第二个节点并验证 Pod 跨节点通信


```mermaid
flowchart LR
    Server --> CA
    CA --> Agent
    Agent --> Kubelet
    Kubelet --> CRI
    LocalPod --> VXLAN --> RemotePod
```

仅有注册名无法运行 Pod。两端启动相同的节点组件，每个 kubelet 使用独立地址和客户端身份。

## 25-network-policy · 验证网络策略放行和阻断流量


```mermaid
flowchart LR
    Policy --> Inventory
    Pods --> Inventory
    Inventory --> nftables
    Client --> Forward --> Server
```

路由提供可达性。要实现隔离，还需检查新连接的两端。

## 26-manifests · 自动部署清单并安装 Helm Chart


```mermaid
flowchart LR
    Embed --> Stage
    Stage --> YAML --> Apply
    Stage --> Chart --> Helm
    Apply --> API
    Helm --> API
```

API 就绪后，用声明式资源分发集群服务。比较周期性应用清单和 Helm 管理发布版本的方式。

## 27-coredns · 在 Pod 内解析 Service 名称


```mermaid
flowchart LR
    Pod --> DNSService
    DNSService --> CoreDNS
    CoreDNS --> APIServer
    APIServer --> EndpointSlices
```

Service IP 动态分配。客户端通过集群解析器使用稳定名称找到当前地址。

## 28-local-storage · 替换 Pod 后验证 PVC 数据


```mermaid
flowchart LR
    PVC --> Scheduler
    Scheduler --> Provisioner
    Provisioner --> HelperPod --> Directory
    Writer --> Directory
    Reader --> Directory
```

删除 Pod 会销毁容器可写层。本地持久卷让同一节点上的替代 Pod 可以继续读取笔记。

## 29-ingress · 通过 Traefik 转发 HTTP 请求


```mermaid
flowchart LR
    Ingress --> Traefik
    Client --> ClusterIP --> Traefik
    Traefik --> EndpointSlice --> Origin
```

多个 HTTP 应用可以共享一个入口。控制器将请求的域名和路径转换为后端选择。

## 30-servicelb · 通过云控制器和 ServiceLB 暴露服务


```mermaid
flowchart LR
    LoadBalancer --> Controller --> DaemonSet
    DaemonSet --> HostPort
    HostPort --> ClusterIP --> Backend
    Controller --> Status
```

普通 Linux 实验机没有云负载均衡 API。通过节点端口映射与每节点转发 Pod，可以暴露 Service 指定的端口。

## 31-metrics · 通过 Metrics Server 查看资源用量


```mermaid
flowchart LR
    Kubectl --> Aggregator --> MetricsServer
    MetricsServer --> Kubelet --> Runtime
```

资源用量随时间变化。聚合 API 提供近期采样，不把时间序列存入 Kubernetes 数据库。

## 32-external-db · 多个服务端共享外部数据库


```mermaid
flowchart LR
    API1 --> ExternalEtcd
    API2 --> ExternalEtcd
    RootCA --> API1
    RootCA --> API2
```

两个 API 进程需要共享修订历史和信任根。独立 etcd 负责持久化，其生命周期独立于两台服务端。

## 33-embedded-etcd · 验证嵌入式 etcd 的多数派和故障切换


```mermaid
flowchart LR
    API1 --> A
    API2 --> B
    API3 --> C
    A <--> B
    B <--> C
    C <--> A
```

单个外部成员仍是故障点。三个投票成员在一个不可用时仍能提交写入。

## 34-snapshot · 从快照恢复集群状态


```mermaid
flowchart LR
    Member --> Snapshot
    Snapshot --> Restore
    Bootstrap --> Restore
    Restore --> IsolatedAPI
```

副本也会复制误操作。恢复被删除的对象需要保留早期修订，并在运行中的集群之外还原。

## 35-cluster-operations · 轮换证书和令牌并验证 Secret 加密


```mermaid
flowchart LR
    OfflineRotation --> Restart
    Restart --> API
    API --> Rewrite --> Ciphertext
    Check --> Etcd
```

更换密钥影响后续写入。重写现有数据时必须保持可读性。另一个需求是轮换后旧加入令牌不再能认证。

## 36-distribution · 打包、安装、通过 systemd 运行、端到端验证并卸载


```mermaid
flowchart LR
    Build --> Archive
    Images --> Archive
    Archive --> Install
    Install --> Systemd --> Cluster
    Cluster --> Verify --> Uninstall
```

可运行的发行包需要让工具、缓存镜像、状态和服务生命周期在重启前后保持一致。

## 从节点启动跟踪到 Pod 运行

API 启动期间，服务端可能已经能处理管理请求。实验等待就绪后再接入节点。下图省略调度器绑定与 Flannel 租约交换，重点展示工作节点的调用路径。

```mermaid
sequenceDiagram
    participant CLI
    participant Supervisor
    participant API
    participant Agent
    participant Kubelet
    participant Runtime
    CLI->>Supervisor: StartServer
    Supervisor->>API: APIServer
    API-->>Supervisor: /readyz
    Agent->>Supervisor: /v1-k3s/register
    Supervisor-->>Agent: Registration
    Agent->>Runtime: containerd
    Agent->>Kubelet: kubelet
    Kubelet->>API: Node
    API-->>Kubelet: Pod
    Kubelet->>Runtime: RunPodSandbox
    Runtime-->>Kubelet: PodIP
    Kubelet->>API: PodStatus
```

### 谁负责停止各个 goroutine？

| 负责人 | 生命周期与停止条件 |
| --- | --- |
| main | SIGINT 或 SIGTERM 取消命令上下文。 |
| server.StartServer | 管理 HTTP 服务协程。服务出错时取消监督。停止时最多等待三秒排空 HTTP 请求，再读取完成通道。 |
| executor.Supervise | 每项依赖启动一个工作协程，等待就绪信号，提前退出时取消其他组件，用等待组等待协程结束。 |
| executor.Process | 通过协程等待子进程。取消时发送 SIGTERM 并限制等待时间。 |
| embed.Embedded | 在服务进程内执行 Kubernetes Cobra 命令。取消时给予五秒退出时间。部分协程持续到进程退出。多服务端模式中，上游调度器释放领导权时可能直接退出进程。 |
| agent.Run 与 tunnel.Run | 错误组同时取消节点与反向连接。关闭身份 HTTP 服务后，服务协程退出。 |
| cluster.Open 与 etcd.Start | Kine 存储停止 gRPC，取消后端任务并等待结束。嵌入式成员在控制平面结束后关闭。外部 etcd 由独立单元管理。 |
| deploy.Run、netpol.Run 与 cloudprovider.Run | 监督器管理定时循环。各循环检查取消信号并停止定时器。策略循环正常停止时删除专用 nftables 表。 |
