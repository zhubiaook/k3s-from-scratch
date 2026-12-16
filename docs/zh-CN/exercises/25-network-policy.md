# 验证网络策略放行和阻断流量

## 基础

两条链挂在 forward，优先级为 -5。

## 进阶

第二次 wget 持续超时，因为 nginx 监听 80。

## 挑战

选择 app 为 local-client 的 Pod，不设置出站规则。仅允许入站无法恢复流量。

[← 25-network-policy](../stages/25-network-policy.md)
