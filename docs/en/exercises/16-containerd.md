# Inspect the running container runtime through CRI

## Warm-up

The ctr option is `--namespace k8s.io`. Other namespaces have separate image lists.

## Experiment

After lab-up run `bin/ctr --address .local/k3s/run/containerd.sock version` from the remote lab root. Compare client and server.

## Challenge

Use `Version(t.Context(),filepath.Join(t.TempDir(),"missing"))`. Require a non-nil error. The deadline prevents indefinite blocking.

[← 16-containerd](../stages/16-containerd.md)
