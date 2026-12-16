# 32-external-db · 多个服务端共享外部数据库

上一阶段 · [`stage-31-metrics`](31-metrics.md) · 通过 Metrics Server 查看资源用量

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-32-external-db`。

## 为什么引入这一步

两个 API 进程需要共享修订历史和信任根。独立 etcd 负责持久化，其生命周期独立于两台服务端。

```mermaid
flowchart LR
    API1 --> ExternalEtcd
    API2 --> ExternalEtcd
    RootCA --> API1
    RootCA --> API2
```

## 源码导读

[pkg/cluster/storage.go](../../../pkg/cluster/storage.go) · 未指定端点时 Connect 保留 SQLite 路径。Prepare 创建独立存储凭据。scripts/ha.sh 将引导文件分发到仅控制平面的服务端，两个服务端启用选主。外部进程由实验脚本管理。

## 动手实验

```sh
make lab-setup
sh scripts/cache-all.sh
make test-ha
```

首个 API 创建 ConfigMap，第二个读取并修改，第一个读回新值后删除。检查 shared-datastore=ok。交互实验可用 make lab-up SERVERS=2 AGENTS=1。

## 故障实验

```sh
go test -v ./pkg/cluster -run TestExternal
```

TestExternal 检查 Connect 保留指定的端点。实际实验中成员通告地址不一致会阻止外部服务启动。查看 journalctl -u k3s-course-database。

## 上游对照

[pkg/cluster/cluster.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cluster/cluster.go) · 课程使用双向 TLS 访问外部 etcd，在本机 root 权限下分发引导文件。上游还通过 Kine 支持外部 SQL 和加密引导分发。

## 动手练习

### 基础

统计工作节点。

提示 · 比较服务端角色。

### 进阶

定位共享密钥。

提示 · 查看 prepare_server。

### 挑战

存储有冗余吗？

提示 · 统计存储成员。

[参考答案](../exercises/32-external-db.md)

下一阶段 · [`stage-33-embedded-etcd`](33-embedded-etcd.md) · 验证嵌入式 etcd 的多数派和故障切换
