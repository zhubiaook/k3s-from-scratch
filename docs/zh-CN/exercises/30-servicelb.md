# 通过云控制器和 ServiceLB 暴露服务

## 基础

控制器使用就绪转发 Pod 的 status.hostIP。

## 进阶

两个容器分别处理 TCP 8080 和 UDP 53，目标都是 Service 的 ClusterIP。

## 挑战

新的 UID 改变选择器和 DaemonSet 名称，防止接管旧 Service 的 Pod。

[← 30-servicelb](../stages/30-servicelb.md)
