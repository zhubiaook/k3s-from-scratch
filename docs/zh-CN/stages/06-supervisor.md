# 06-supervisor · 请求集群管理服务的 HTTP 接口

上一阶段 · [`stage-05-executor`](05-executor.md) · 按组件就绪状态控制启动顺序

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-06-supervisor`。

## 为什么引入这一步

节点需要一个可实际访问的地址。用简单的 HTTP 路由先检查连通性，再处理凭据。

```mermaid
flowchart LR
    client --> listener
    listener --> ServeMux
    ServeMux --> ping
```

## 源码导读

[pkg/server/server.go](../../../pkg/server/server.go) · StartServer 在启动工作协程前绑定端口。Serve 在协程中通过 done 报告结果。组件退出后 Shutdown 等待请求完成。

## 动手实验

```sh
make build
make demo
go test ./pkg/server -run TestRoutes -v
```

预期出现 pong。演示通过 :0 请求空闲端口，从服务日志读取地址。GET /ping 仅说明管理服务可以访问。

## 故障实验

```sh
./bin/k3s server --listen 127.0.0.1:99999
```

端口 99999 无法绑定，失败后不应启动任何模拟组件。

## 上游对照

[pkg/server/handlers/router.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/server/handlers/router.go) · 上游通过更长的处理链分发引导和 Kubernetes 流量。这里默认只在回环地址提供 HTTP 探针。

## 动手练习

### 基础

找到默认端口。

提示 · 检查 Load。

### 进阶

验证方法不匹配。

提示 · 将 GET 改为 POST。

### 挑战

证明两个监听器不能共用地址。

提示 · 启动两个服务。

[参考答案](../exercises/06-supervisor.md)

下一阶段 · [`stage-07-pki`](07-pki.md) · 签发并验证 TLS 证书
