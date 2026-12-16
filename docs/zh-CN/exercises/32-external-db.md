# 多个服务端共享外部数据库

## 基础

只有完整服务端注册 kubelet。第二个 API 位于私有网络和 UTS 命名空间。

## 进阶

两个 API 使用 tls/service.key，因此都能验证服务账号令牌。

## 挑战

单个外部成员存在单点故障。增加 API 进程不会复制存储成员。

[← 32-external-db](../stages/32-external-db.md)
