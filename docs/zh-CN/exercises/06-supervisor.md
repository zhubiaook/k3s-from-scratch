# 请求集群管理服务的 HTTP 接口

## 基础

Listen 默认端口为 6443，传入 `--listen 127.0.0.1:0` 可自动分配。

## 进阶

TestRoutes 预期 POST /ping 得到 405。ServeMux 匹配路径后拒绝该方法。

## 挑战

在不同终端运行 `./bin/k3s server`，第二次绑定失败。用 Ctrl+C 停止第一个后重试。

[← 06-supervisor](../stages/06-supervisor.md)
