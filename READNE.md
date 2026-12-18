# exercise-02

## components

```
server:
  control-plane:
    kube-apiserver
    kube-scheduler
    kube-controller-manager
    datastore
  agent

agent:
  kubelet
  containerd
  kube-proxy
```

## Help

```bash
Usage: make <target>

  help     Show available targets (default)
  check    Check code quality and dependency integrity
  fix      Fix code and formatting issues and tidy dependencies
  test     Run all tests
  build    Build the k3s executable
  run      Run the k3s server and agent locally
  clean    Remove build artifacts
```
