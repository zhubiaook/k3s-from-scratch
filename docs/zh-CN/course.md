# 从零实现 K3s · 课程大纲

[English](../en/course.md)

以下列出计划中的验收目标，尚未标记实现进度。课程面向掌握 Go 基础并使用过 Kubernetes 的读者。相邻分支依次演进，可用 Git 对比差异。最终 main 分支包含完整课程和实现。

## 整体架构

| 分支 | 可观察的结果 |
| --- | --- |
| `stage-01-cli` | 运行 server 和 agent 命令 |
| `stage-02-architecture` | 观察模拟控制平面与节点组件的启动过程 |
| `stage-03-lifecycle` | 取消并发任务并优雅退出 |
| `stage-04-configuration` | 验证参数、环境变量和文件的配置优先级 |
| `stage-05-executor` | 按组件就绪状态控制启动顺序 |

## 集群基础设施

| 分支 | 可观察的结果 |
| --- | --- |
| `stage-06-supervisor` | 请求集群管理服务的 HTTP 接口 |
| `stage-07-pki` | 签发并验证 TLS 证书 |
| `stage-08-token` | 接受有效令牌并拒绝无效令牌 |
| `stage-09-bootstrap` | 初始化并重新加载集群引导数据 |
| `stage-10-registration` | 注册节点代理并验证节点身份 |

## Kubernetes 控制平面

| 分支 | 可观察的结果 |
| --- | --- |
| `stage-11-datastore` | 用 Kine 和 SQLite 验证重启后数据仍在 |
| `stage-12-apiserver` | 启动真实 Kubernetes API 服务并检查就绪状态 |
| `stage-13-kubeconfig` | 使用生成的凭据通过 kubectl 查询 API |
| `stage-14-controller-manager` | 观察控制器协调副本数 |
| `stage-15-scheduler` | 用测试节点观察调度决策 |

## 工作负载

| 分支 | 可观察的结果 |
| --- | --- |
| `stage-16-containerd` | 通过 CRI 检查运行中的 containerd |
| `stage-17-kubelet` | 注册节点并启动使用宿主机网络的 Pod |
| `stage-18-cni` | 将 Pod 接入本地网络 |
| `stage-19-flannel` | 检查 Flannel 子网分配和路由 |
| `stage-20-kube-proxy` | 通过 Service 访问工作负载 |
| `stage-21-single-node` | 以子进程运行 Kubernetes 组件，在单节点集群部署并访问应用 |
| `stage-21a-embedded-executor` | 用进程内嵌入的 Kubernetes 命令运行相同工作负载，与第 21 阶段对比结果 |

## 多节点集群

| 分支 | 可观察的结果 |
| --- | --- |
| `stage-22-load-balancer` | 观察节点代理切换服务端地址 |
| `stage-23-tunnel` | 验证服务端与节点代理之间的反向隧道 |
| `stage-24-multi-node` | 加入第二个节点并验证 Pod 跨节点通信 |
| `stage-25-network-policy` | 验证网络策略放行和阻断流量 |

## 内置服务

| 分支 | 可观察的结果 |
| --- | --- |
| `stage-26-manifests` | 自动部署清单并安装 Helm Chart |
| `stage-27-coredns` | 在 Pod 内解析 Service 名称 |
| `stage-28-local-storage` | 替换 Pod 后验证 PVC 数据 |
| `stage-29-ingress` | 通过 Traefik 转发 HTTP 请求 |
| `stage-30-servicelb` | 通过云控制器和 ServiceLB 暴露服务 |
| `stage-31-metrics` | 通过 Metrics Server 查看资源用量 |

## 高可用与运维

| 分支 | 可观察的结果 |
| --- | --- |
| `stage-32-external-db` | 多个服务端共享外部数据库 |
| `stage-33-embedded-etcd` | 验证嵌入式 etcd 的多数派和故障切换 |
| `stage-34-snapshot` | 从快照恢复集群状态 |
| `stage-35-cluster-operations` | 轮换证书和令牌并验证 Secret 加密 |

## 发行交付

| 分支 | 可观察的结果 |
| --- | --- |
| `stage-36-distribution` | 打包、安装、通过 systemd 运行、端到端验证并卸载 |

## 阶段要求

每个分支须独立编译运行，包含测试并标明模拟和真实组件。验证通过后再推进下一阶段。统一提供以下 make 目标 `help`, `build`, `run`, `test`, `demo`, `verify`, `clean`. 按需增加 `lab-up`, `lab-down`, `test-integration`, `test-e2e`.

每篇教程包含学习目标、前置知识、设计动机、Mermaid 图、实现步骤、源码导读、运行命令、预期结果、故障实验、上游对照、练习和后续方向。中英文版本同步维护。

## 实现范围

按教学进度引入上游包路径、职责、主要函数名和调用关系。从模拟组件逐步过渡到真实子进程，最终嵌入 Kubernetes 命令。最终集群必须运行真实工作负载。

允许简化参数与配置兼容性、打包与解压、镜像管理、主机检查、日志监控细节和历史版本兼容。

以下扩展功能可选实现，须保留架构说明和上游源码索引。包括无特权运行、Windows 节点代理、Spegel、VPN、S3 快照、GPU 与特殊运行时、离线安装、其他 CNI 后端和 Gateway API。
