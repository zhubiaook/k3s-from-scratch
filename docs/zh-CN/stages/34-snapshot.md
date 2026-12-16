# 34-snapshot · 从快照恢复集群状态

上一阶段 · [`stage-33-embedded-etcd`](33-embedded-etcd.md) · 验证嵌入式 etcd 的多数派和故障切换

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-34-snapshot`。

## 为什么引入这一步

副本也会复制误操作。恢复被删除的对象需要保留早期修订，并在运行中的集群之外还原。

```mermaid
flowchart LR
    Member --> Snapshot
    Snapshot --> Restore
    Bootstrap --> Restore
    Restore --> IsolatedAPI
```

## 源码导读

[pkg/etcd/snapshot.go](../../../pkg/etcd/snapshot.go) · Save 从一个认证端点把快照写入临时目录，发布新文件时拒绝覆盖。Restore 校验哈希、提升修订号并引导新单成员。配套引导密钥需另行保留。

## 动手实验

```sh
make lab-setup
sh scripts/cache-all.sh
make test-ha
```

高可用测试创建 ConfigMap，保存快照，删除对象，再启动隔离恢复 API。只有恢复端读到原值且原集群不存在该对象时，才输出 snapshot-restored=ok。

## 故障实验

```sh
go test -v ./pkg/etcd -run TestRestorePreservesExistingDirectory
```

测试预先创建 db/etcd。Restore 应在打开快照前拒绝该目标。不要使用正在运行的目录作为恢复目的地。

## 上游对照

[pkg/etcd/snapshot.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/etcd/snapshot.go) · 仅实现本地按需快照和还原至新单成员。上游另有定时、保留和对象存储。

## 动手练习

### 基础

查找命令参数。

提示 · 阅读 tests/snapshot.sh。

### 进阶

为什么将修订标为已压缩？

提示 · 考虑旧监听。

### 挑战

哪些内容需要另行备份？

提示 · 比较存储和宿主机文件。

[参考答案](../exercises/34-snapshot.md)

下一阶段 · [`stage-35-cluster-operations`](35-cluster-operations.md) · 轮换证书和令牌并验证 Secret 加密
