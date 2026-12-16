# 07-pki · 签发并验证 TLS 证书

上一阶段 · [`stage-06-supervisor`](06-supervisor.md) · 请求集群管理服务的 HTTP 接口

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-07-pki`。

## 为什么引入这一步

仅靠管理服务地址无法确定身份。客户端需要信任签发者，证书还必须覆盖所访问的主机。

```mermaid
flowchart LR
    CA --> certificate
    certificate --> supervisor
    CA --> curl
    curl --> supervisor
```

## 源码导读

[pkg/daemons/control/deps/cert.go](../../../pkg/daemons/control/deps/cert.go) · LoadCA 在数据目录中创建或重载 ECDSA 密钥对。Server 填写 DNS 与 IP 备用名称。StartServer 用 tls.NewListener 包装套接字。演示只将 CA 公共证书交给 curl。

## 动手实验

```sh
make build
make demo
go test -v ./pkg/daemons/control/deps
```

预期通过 HTTPS 得到 pong。测试确认重新加载 CA 后旧证书依然有效。

## 故障实验

```sh
go test -run TestTrustAndRestart -v ./pkg/daemons/control/deps
```

测试先使用错误名称，再移除临时 CA 密钥。这两步必须分别触发错误。实验仅操作临时文件。

## 上游对照

[pkg/daemons/control/deps/deps.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/deps/deps.go) · 上游维护多个 CA 与组件身份。本阶段用一个实验 CA，每次启动重新签发服务证书。

## 动手练习

### 基础

找到信任根。

提示 · 查看 scripts/demo.sh。

### 进阶

在单元测试中接受另一个名称。

提示 · 修改备用名称清单。

### 挑战

确定性复现叶证书过期。

提示 · 覆盖验证时间。

[参考答案](../exercises/07-pki.md)

下一阶段 · [`stage-08-token`](08-token.md) · 接受有效令牌并拒绝无效令牌
