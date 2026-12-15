# 通过 Service 访问工作负载

## 基础

默认目标端口与暴露的 80 端口相同。

## 进阶

使用实验配置运行 `kubectl get endpointslice -l kubernetes.io/service-name=web -o wide`，与 pod-ip 对照。

## 挑战

用 `--port=8080 --target-port=80` 暴露 Service，访问 8080，直接访问 Pod 仍使用 80。

[← 20-kube-proxy](../stages/20-kube-proxy.md)
