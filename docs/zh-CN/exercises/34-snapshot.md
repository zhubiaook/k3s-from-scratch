# 从快照恢复集群状态

## 基础

使用 bin/k3s etcd-snapshot --node-ip IP --data-dir DIR save FILE。选项位于动作之前。

## 进阶

提升修订后，监听旧版本的客户端应重新列出资源以重建缓存。

## 挑战

安全保留信任根、令牌、签名密钥和加密配置。本地卷目录也在 etcd 之外。

[← 34-snapshot](../stages/34-snapshot.md)
