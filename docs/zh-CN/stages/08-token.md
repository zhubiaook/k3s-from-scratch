# 08-token · 接受有效令牌并拒绝无效令牌

上一阶段 · [`stage-07-pki`](07-pki.md) · 签发并验证 TLS 证书

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-08-token`。

## 为什么引入这一步

TLS 识别服务端，服务端也需要判断客户端是否有权请求集群配置。

```mermaid
flowchart LR
    agent --> TLS
    TLS --> Require
    Require --> config
```

## 源码导读

[pkg/clientaccess/token.go](../../../pkg/clientaccess/token.go) · Secret 加载持久化令牌或生成新令牌。Require 在分发前检查 Authorization 头。演示显式信任公共 CA。

## 动手实验

```sh
make build
make demo
./bin/k3s server --token example --print-config
```

pong 后出现 authorized，配置预览不显示令牌。

## 故障实验

```sh
go test -v ./pkg/server -run TestAuthentication
```

缺失和错误令牌都得到 401，仅正确令牌能进入处理函数。

## 上游对照

[pkg/clientaccess/token.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/clientaccess/token.go) · 上游支持安全令牌解析和 CA 哈希。实验单独分发 CA 并使用简化的 Bearer 密钥。

## 动手练习

### 基础

找到令牌文件。

提示 · 跟踪 Secret。

### 进阶

测试错误认证方式。

提示 · 保留令牌值。

### 挑战

验证持久化。

提示 · 用 t.TempDir。

[参考答案](../exercises/08-token.md)

下一阶段 · [`stage-09-bootstrap`](09-bootstrap.md) · 初始化并重新加载集群引导数据
