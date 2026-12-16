# 在 Pod 内解析 Service 名称

## 基础

UDP 和 TCP 都使用 53 端口。

## 进阶

应得到 DNS 服务自身的地址 10.43.0.10。

## 挑战

Pod 中的 127.0.0.53 指向其自身。存在 systemd-resolved 上游列表时优先使用它。

[← 27-coredns](../stages/27-coredns.md)
