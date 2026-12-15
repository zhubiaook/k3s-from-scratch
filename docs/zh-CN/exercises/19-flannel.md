# 检查 Flannel 子网分配和路由

## 基础

10.42.0.1/24 转为 10.42.0.0/24，第一个主机地址作为网关。

## 进阶

演示期间执行 `ip -d link show flannel.1`，检查 VNI 和 MTU。

## 挑战

传入 `FLANNEL_SUBNET=10.42.9.1/24 FLANNEL_MTU=1400`，断言结果为 10.42.9.0/24 和 1400。

[← 19-flannel](../stages/19-flannel.md)
