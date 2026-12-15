# 将 Pod 接入本地网络

## 基础

Pod 存在时在 Linux 执行 `ip addr show course0`，网关通常是 10.42.0.1。

## 进阶

对比 `kubectl get pod classroom -o wide` 和 `ip addr`，Pod 地址不同于主机网卡。

## 挑战

增加名为 classroom2 的副本，等待 Ready 并比较 Pod IP。每个网络命名空间都可绑定端口 80。停止运行时前删除两者。

[← 18-cni](../stages/18-cni.md)
