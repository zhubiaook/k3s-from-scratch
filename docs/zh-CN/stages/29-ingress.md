# 29-ingress · 通过 Traefik 转发 HTTP 请求

上一阶段 · [`stage-28-local-storage`](28-local-storage.md) · 替换 Pod 后验证 PVC 数据

准备 Go 1.26.12 或更新版本和 Make，切换到 `stage-29-ingress`。

## 为什么引入这一步

多个 HTTP 应用可以共享一个入口。控制器将请求的域名和路径转换为后端选择。

```mermaid
flowchart LR
    Ingress --> Traefik
    Client --> ClusterIP --> Traefik
    Traefik --> EndpointSlice --> Origin
```

## 源码导读

[manifests/traefik.yaml](../../../manifests/traefik.yaml) · Deployment 在 8000 端口启动 Traefik。Service 暴露 80 端口。IngressClass 选定控制器，控制器通过自身服务账号读取 Ingress 和 EndpointSlice。

## 动手实验

```sh
make lab-setup
sh scripts/cache-all.sh
make verify
```

脚本通过 Service IP 发送 Host 为 lesson.test 的请求并读取 nginx 欢迎页。出现 ingress=ok 还要求 unknown.test 的响应码为 404。

## 故障实验

```sh
sh tests/addons.sh ingress
```

在 Linux 实验目录中以 root 执行此专项测试，确保 PATH 包含 bin。仅修改 scripts/ingress.sh 的第一个 Host 请求头，路由检查应失败。

## 上游对照

[manifests/traefik.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/traefik.yaml) · 上游安装两个 Helm Chart。本阶段用精简清单启用 Kubernetes Ingress 提供程序，省略 TLS 自动化和自定义路由资源。

## 动手练习

### 基础

定位监听端口。

提示 · 查看 entrypoints.web。

### 进阶

为什么使用 Host 请求头？

提示 · 检查是否有公共 DNS 记录。

### 挑战

添加第二个后端。

提示 · 创建另一个 Service 和域名规则。

[参考答案](../exercises/29-ingress.md)

下一阶段 · [`stage-30-servicelb`](30-servicelb.md) · 通过云控制器和 ServiceLB 暴露服务
