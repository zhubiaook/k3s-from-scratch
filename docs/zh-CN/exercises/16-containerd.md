# 通过 CRI 检查运行中的 containerd

## 基础

ctr 使用 `--namespace k8s.io`，其他命名空间有独立镜像清单。

## 进阶

lab-up 后在远端实验目录执行 `bin/ctr --address .local/k3s/run/containerd.sock version`，比较客户端与服务端。

## 挑战

调用 `Version(t.Context(),filepath.Join(t.TempDir(),"missing"))` 并断言错误，截止时间避免无限等待。

[← 16-containerd](../stages/16-containerd.md)
