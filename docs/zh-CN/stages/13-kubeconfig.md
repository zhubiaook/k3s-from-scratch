# 13-kubeconfig · 使用生成的凭据通过 kubectl 查询 API

上一阶段 · [`stage-12-apiserver`](12-apiserver.md) · 启动真实 Kubernetes API 服务并检查就绪状态

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-13-kubeconfig`。

## 为什么引入这一步

加入令牌负责注册，Kubernetes 有独立的身份体系。这里为临时实验签发管理员证书。

```mermaid
flowchart LR
    CA --> admin
    admin --> kubeconfig
    kubeconfig --> kubectl
    kubectl --> API
    API --> Kine
```

## 源码导读

[pkg/clientaccess/kubeconfig.go](../../../pkg/clientaccess/kubeconfig.go) · WriteConfig 把 CA、客户端证书和私钥嵌入权限为 0600 的文件。kubectl 子命令转发参数，尊重 KUBECONFIG，默认使用 .local/k3s/admin.kubeconfig。

## 动手实验

```sh
make build
make demo
go test -v ./pkg/clientaccess
```

预期看到 configmap/lesson created 和 blue。演示将 KUBECONFIG 指向新目录，写入真实对象并用 JSONPath 读取数据。

## 故障实验

```sh
KUBECONFIG=/dev/null ./bin/k3s kubectl --server=https://127.0.0.1:1 get namespaces
```

显式地址覆盖集群端点。连接失败发生在认证之前。实验不要使用其他个人集群的 kubeconfig。

## 上游对照

[pkg/clientaccess/kubeconfig.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/clientaccess/kubeconfig.go) · 上游为多个客户端提供辅助函数。这里使用专门的管理员身份。该文件拥有完整权限，请妥善保管。

## 动手练习

### 基础

查看运行中集群的命名空间。

提示 · 指定文件。

### 进阶

修改示例颜色。

提示 · 修改输入和断言。

### 挑战

验证 API 持久化。

提示 · 复用数据目录。

[参考答案](../exercises/13-kubeconfig.md)

下一阶段 · [`stage-14-controller-manager`](14-controller-manager.md) · 观察控制器协调副本数
