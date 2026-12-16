# 通过 Traefik 转发 HTTP 请求

## 基础

容器监听 8000，服务目标为名为 web 的端口。

## 进阶

请求直达 ClusterIP，请求头提供应用名称，无需公共 DNS。

## 挑战

使用具有不同内容的第二个 nginx Pod，把 other.test 指向其服务。两个请求都使用同一个 Traefik IP。

[← 29-ingress](../stages/29-ingress.md)
