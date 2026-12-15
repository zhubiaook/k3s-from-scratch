# Reach a workload through a Service

## Warm-up

The default target port is the same as the exposed port, 80.

## Experiment

Run `kubectl get endpointslice -l kubernetes.io/service-name=web -o wide` with the lab config. Compare the endpoint with pod-ip.

## Challenge

Use `--port=8080 --target-port=80` and curl the Service on 8080 while leaving the direct request on 80.

[← 20-kube-proxy](../stages/20-kube-proxy.md)
