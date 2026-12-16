# 通过 Metrics Server 查看资源用量

## 基础

原始节点端点为 /apis/metrics.k8s.io/v1beta1/nodes/local。

## 进阶

计算速率需要一段时间内的计数差值，单次采样不足。

## 挑战

清单中聚合层跳过服务端证书验证，采集器验证 kubelet CA。更严格的聚合需签发服务证书并配置 caBundle。

[← 31-metrics](../stages/31-metrics.md)
