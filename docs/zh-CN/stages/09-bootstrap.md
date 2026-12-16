# 09-bootstrap · 初始化并重新加载集群引导数据

上一阶段 · [`stage-08-token`](08-token.md) · 接受有效令牌并拒绝无效令牌

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-09-bootstrap`。

## 为什么引入这一步

每次重启重新生成集群标识会让节点悄然加入其他集群。将网络范围、CA 指纹与标识共同持久化。

```mermaid
flowchart LR
    CA --> Load
    Load --> disk
    Load --> config
    config --> agent
```

## 源码导读

[pkg/bootstrap/bootstrap.go](../../../pkg/bootstrap/bootstrap.go) · Load 只在缺少 bootstrap.json 时初始化。返回已有状态前，将记录的指纹与 CA PEM 的 SHA-256 比较。受保护的接口用 JSON 返回可分发的字段。

## 动手实验

```sh
make build
make demo
go test -v ./pkg/bootstrap
```

演示返回 clusterID、caHash 和两个网段。每次演示使用新目录，TestReload 重用同一目录。

## 故障实验

```sh
go test -v ./pkg/bootstrap -run TestReload
```

测试在成功重载后替换 CA，Load 必须拒绝指纹不匹配的状态。

## 上游对照

[pkg/bootstrap/bootstrap.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/bootstrap/bootstrap.go) · 上游还传输受保护的服务端引导文件。实验保留本地私钥，仅返回集群元数据。

## 动手练习

### 基础

找出两个地址范围。

提示 · 查看 State 初始化。

### 进阶

观察两个集群标识。

提示 · 比较新目录。

### 挑战

确保加载失败后损坏的 JSON 仍保留。

提示 · 写入截断的对象。

[参考答案](../exercises/09-bootstrap.md)

下一阶段 · [`stage-10-registration`](10-registration.md) · 注册节点代理并验证节点身份
