# 验收记录与实现范围

[English](../en/verification.md) · [实验命令](lab.md) · [分支索引](../../README.zh-CN.md)

状态描述每一课可观察的目标。PLANNED 表示已定义目标，IMPLEMENTED 表示已有实现，VERIFIED 表示课程检查在指定环境通过，BLOCKED 表示检查受阻。已验证的模拟组件仅证明其建模行为。

## 复现矩阵

| 阶段 | 实现与证据 | 环境 |
| --- | --- | --- |
| 01–05 | 命令分派、启动顺序、取消、配置优先级与就绪门控。工作组件为模拟实现。 | 本机 Go |
| 06–10 | 真实管理请求、TLS、令牌校验、持久引导与注册。Kubernetes 组件仍为模拟实现。 | 本机 Go |
| 11 | Kine 与 SQLite。关闭并重新打开数据库后读回原键值。 | 本机 Go 和 Linux |
| 12–15 | API 就绪、kubectl、控制器和调度器子进程。第 15 阶段使用合成 Node。 | 本机 Go |
| 16–21 | 真实 CRI 和 kubelet、本地网桥、Flannel、kube-proxy 与单节点 HTTP。第 21 阶段以子进程运行 Kubernetes。 | Ubuntu amd64 |
| 21a–25 | 嵌入式命令、管理端点选择、反向身份请求、两个 kubelet 与数据包策略。 | Ubuntu amd64 |
| 26–31 | Helm 发布、清单修复、DNS、替换 Pod 后读取卷、Ingress、ServiceLB 和资源指标。 | Ubuntu amd64 |
| 32 | 两个 API 服务端通过外部 etcd 读写同一个 ConfigMap。 | Ubuntu amd64 |
| 33–34 | 三投票成员、失去及恢复多数派、在独立 API 进程中验证快照恢复。 | Ubuntu amd64 |
| 35 | 在临时控制平面中离线轮换凭据、检查 HTTP 认证并重写加密 Secret。 | Ubuntu amd64 |
| 36 | SHA-256 校验、systemd 安装、发布、重启持久性及卸载。 | Ubuntu amd64 |

课程开发环境为 macOS arm64 与 Go 1.27.5。Linux 实验环境使用 Ubuntu 24.04.5、Kubernetes v1.37.4-k3s1 和 containerd 2.2.1。下列检查覆盖不同范围。

- `make check-stages` 读取有序大纲，验证继承关系，在各分支独立归档中检查双语教程和答案、格式、静态分析、单元测试、Go 可执行文件编译与 CLI 帮助。需要所有本地分支。该命令不逐个启动历史集群。
- `make test-docker` 在具有独立临时文件系统的 Linux 容器中测试存储。主机网络另行验证。
- 开发机 Mac 上的 `make verify` 包括竞态检查，随后在准备好的 Linux 主机运行完整双节点演示。证据包括 `replacement-http=ok`、`reverse=blue`、`cross-node-http=ok`、`policy-denied=ok`、`policy-allowed=ok`、`manifest-recreated=ok`、`dns=ok`、`storage=ok`、`ingress=ok`、`servicelb=ok`、`metrics=ok` 和 15 条组件停止记录。
- `make test-ha` 检查 `shared-datastore=ok`、`failover=ok`、`minority-blocked=ok`、`recovered=ok` 和 `snapshot-restored=ok`。仅凭超时无法证明操作最终一定没有提交。
- `make test-topology` 启动三个服务端和两个节点代理，等待四个内置 Deployment、三个就绪节点和三个不同节点的 CPU 采样后，才输出 `topology=ok`。
- `make test-operations` 检查 `credentials-rotated=ok`、两次 `encrypted=aescbc` 加密前缀以及 `encryption-rotated=ok`。初始未加密检查预期失败。
- `make package` 和 `make test-distribution` 验证分发包，要求输出 `distribution=ok`。

## 边界

最终服务端运行真实工作负载。教学项目实现 K3s 的部分行为。管理端点在加入时选择，反向隧道承载身份探测，Kubernetes 客户端直连选定的 API 端点。策略控制器通过轮询处理数字端口和 IPv4 转发流量。Chart 在启动时安装。云控制器覆盖 ServiceLB。附加控制平面使用本地共享引导文件、静态成员关系及显式 API 选择。未测试独立物理主机故障，也未验证所有组件的自动故障切换。竞态检测覆盖本机可运行的包，Linux 专用代码另行通过交叉编译、静态检查和实机实验检查。生产加固、升级、其他架构以及[可选扩展](extensions.md)尚未验证。
