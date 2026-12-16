# 33-embedded-etcd · 验证嵌入式 etcd 的多数派和故障切换

上一阶段 · [`stage-32-external-db`](32-external-db.md) · 多个服务端共享外部数据库

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-33-embedded-etcd`。

## 为什么引入这一步

单个外部成员仍是故障点。三个投票成员在一个不可用时仍能提交写入。

```mermaid
flowchart LR
    API1 --> A
    API2 --> B
    API3 --> C
    A <--> B
    B <--> C
    C <--> A
```

## 源码导读

[pkg/etcd/etcd.go](../../../pkg/etcd/etcd.go) · 每个服务端启动嵌入式成员，等待就绪后将 API 指向本地成员。成员间通信和客户端端口都要求双向 TLS。Kubernetes 命令停止后服务端关闭 etcd。

## 动手实验

```sh
make lab-setup
sh scripts/cache-all.sh
make test-ha
```

测试暂停 server2，通过 server3 提交并从 local 读取。暂停两个时写入超时。恢复后再次写入成功。检查 failover=ok、minority-blocked=ok 和 recovered=ok。

## 故障实验

```sh
go test -v ./pkg/etcd -run TestMemberConfig
```

单元测试拒绝无效地址并检查客户端认证。真实测试仅对实验单元使用 SIGSTOP 和 SIGCONT。仅凭超时无法确定写入最终是否提交，重试前应先读回。

## 上游对照

[pkg/etcd/etcd.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/etcd/etcd.go) · 用静态成员代替上游发现和学习者晋升。实验显式切换 API 客户端。所有成员共用一台物理机，因此不能证明能容忍主机故障。

## 动手练习

### 基础

成员与客户端各使用哪个端口？

提示 · 查看 configuration。

### 进阶

为什么先启动三个再等待？

提示 · 跟踪 embedded_up。

### 挑战

比较三个与四个成员。

提示 · 使用半数向下取整再加一。

[参考答案](../exercises/33-embedded-etcd.md)

下一阶段 · [`stage-34-snapshot`](34-snapshot.md) · 从快照恢复集群状态
