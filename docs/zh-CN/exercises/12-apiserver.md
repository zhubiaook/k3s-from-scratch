# 启动真实 Kubernetes API 服务并检查就绪状态

## 基础

执行 `./bin/kube-apiserver --version`，与 v1.37.4-k3s1 比较。

## 进阶

保持 make run 运行，执行 `curl --cacert .local/k3s/tls/ca.crt 'https://127.0.0.1:6444/readyz?verbose'`，查看 etcd 行。

## 挑战

只将 bin/k3s 复制到临时目录并运行其 server 命令，预期控制器启动前报告找不到可执行文件。

[← 12-apiserver](../stages/12-apiserver.md)
