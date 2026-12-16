# 10-registration · 注册节点代理并验证节点身份

上一阶段 · [`stage-09-bootstrap`](09-bootstrap.md) · 初始化并重新加载集群引导数据

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-10-registration`。

## 为什么引入这一步

集群令牌允许新成员加入。独立随机密码将返回的节点绑定到原名称，避免其他令牌持有者直接冒用。

```mermaid
flowchart LR
    agent --> Join
    Join --> HTTPS
    HTTPS --> Registry
    Registry --> bootstrap
```

## 源码导读

[pkg/clientaccess/join.go](../../../pkg/clientaccess/join.go) · Join 读取 CA、保存密码并提交节点请求头。Require 检查令牌，Registry.Ensure 在锁内比对密码摘要。注册成功返回集群标识。

## 动手实验

```sh
make build
make demo
go test -v ./pkg/nodepassword
```

对比 registered=blue cluster= 与 clusterID。演示使用独立进程和数据目录。未传 --server 时节点代理仍支持单独演示。

## 故障实验

```sh
./bin/k3s agent --server http://127.0.0.1:6443
```

客户端在发送凭据前拒绝明文地址。TestRejoin 验证 blue 不能换另一份凭据重新加入。

## 上游对照

[pkg/nodepassword/nodepassword.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/nodepassword/nodepassword.go) · 上游可将节点凭据持久化为 Kubernetes Secret。这里注册使用本地文件，尚未创建 Kubernetes Node。

## 动手练习

### 基础

更改工作节点名。

提示 · 查看演示参数。

### 进阶

解释重启后仍能注册的原因。

提示 · 查找持久化状态。

### 挑战

测试两个节点同时首次注册。

提示 · 使用两个不同随机密码。

[参考答案](../exercises/10-registration.md)

下一阶段 · [`stage-11-datastore`](11-datastore.md) · 用 Kine 和 SQLite 验证重启后数据仍在
