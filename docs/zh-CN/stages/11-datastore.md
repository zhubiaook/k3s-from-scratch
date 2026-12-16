# 11-datastore · 用 Kine 和 SQLite 验证重启后数据仍在

上一阶段 · [`stage-10-registration`](10-registration.md) · 注册节点代理并验证节点身份

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-11-datastore`。

## 为什么引入这一步

Kubernetes 使用 etcd API。Kine 将操作翻译为 SQL，让单机无需部署 etcd 集群就能持久化对象。

```mermaid
flowchart LR
    client --> gRPC
    gRPC --> Kine
    Kine --> SQLite
```

## 源码导读

[pkg/cluster/storage.go](../../../pkg/cluster/storage.go) · Open 绑定本地随机端口、启动 SQLite 后端并注册 Kine gRPC 桥。Close 先停止 RPC 再等待后端协程。TestRestart 使用真实 etcd 客户端。

## 动手实验

```sh
make build
make demo
go test -v ./pkg/cluster -run TestRestart -count=1
```

查找 datastore=http。测试写入 blue，关闭存储，以新监听器打开同一数据库并读回原值。Linux AMD64 也通过了双进程演示。

## 故障实验

```sh
./bin/k3s server --data-dir /dev/null/db
```

设备文件下无法创建数据目录。检查错误路径，改用可写临时目录重试。

## 上游对照

[pkg/cluster/storage.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cluster/storage.go) · 上游还通过存储层加密保存引导文件。本阶段聚焦可信单用户实验机上的本地 gRPC 服务。

## 动手练习

### 基础

找到数据库。

提示 · 检查 Open 调用。

### 进阶

验证不同键隔离。

提示 · 修改读取键。

### 挑战

测试覆盖。

提示 · 写两次。

[参考答案](../exercises/11-datastore.md)

下一阶段 · [`stage-12-apiserver`](12-apiserver.md) · 启动真实 Kubernetes API 服务并检查就绪状态
