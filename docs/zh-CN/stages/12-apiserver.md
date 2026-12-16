# 12-apiserver · 启动真实 Kubernetes API 服务并检查就绪状态

上一阶段 · [`stage-11-datastore`](11-datastore.md) · 用 Kine 和 SQLite 验证重启后数据仍在

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-12-apiserver`。

## 为什么引入这一步

子进程存在时可能还在安装资源。只有 /readyz 成功后才启动依赖 Kubernetes 的组件。

```mermaid
flowchart LR
    Supervisor --> Process
    Process --> API
    API --> Kine
    Kine --> SQLite
    Probe --> API
```

## 源码导读

[pkg/daemons/control/apiserver.go](../../../pkg/daemons/control/apiserver.go) · APIServer 构造参数和信任 CA 的探针。Process 启动同目录程序，通过 TLS 轮询并传播提前退出错误。子进程退出后再关闭存储。tools 模块固定 fork 版本并避免重复初始化信号处理。

## 动手实验

```sh
make build
make demo
go test ./pkg/cluster -count=1
```

首次编译 Kubernetes 需要时间。预期看到 ready control=kube-apiserver 和 curl 独立返回的 ok。本地 6444 提供 API，管理服务使用其他端口。回环实验关闭服务端点协调。

## 故障实验

```sh
./bin/k3s server --listen 127.0.0.1:6444
```

故意让管理服务占用 API 端口。绑定失败后依赖组件应保持停止。恢复默认管理地址后重试。

## 上游对照

[pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go) · 上游构造组件参数后调用嵌入式执行器。这里单独启动 Kubernetes 子进程以观察生命周期。

## 动手练习

### 基础

检查组件版本。

提示 · 运行同目录程序。

### 进阶

查看各项就绪检查。

提示 · 使用详细输出。

### 挑战

测试组件缺失。

提示 · 复制启动器。

[参考答案](../exercises/12-apiserver.md)

下一阶段 · [`stage-13-kubeconfig`](13-kubeconfig.md) · 使用生成的凭据通过 kubectl 查询 API
