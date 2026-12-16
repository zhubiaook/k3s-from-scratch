# 加入第二个节点并验证 Pod 跨节点通信

## 基础

remote-web 通过 nodeName 固定到 blue。

## 进阶

目标子网通过 flannel.1 通往对端 VTEP。

## 挑战

在 blue 运行客户端，目标放到 local，用 nsenter 在 courseblue 中检查路由。

[← 24-multi-node](../stages/24-multi-node.md)
