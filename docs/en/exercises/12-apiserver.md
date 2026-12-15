# Start a real Kubernetes API server and check readiness

## Warm-up

Use `./bin/kube-apiserver --version` and compare with v1.37.4-k3s1.

## Experiment

With make run active, use `curl --cacert .local/k3s/tls/ca.crt 'https://127.0.0.1:6444/readyz?verbose'`. Inspect the etcd line.

## Challenge

Copy only bin/k3s into a temporary directory and run its server command. Expect an executable lookup failure before controllers start.

[← 12-apiserver](../stages/12-apiserver.md)
