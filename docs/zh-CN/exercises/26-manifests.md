# 自动部署清单并安装 Helm Chart

## 基础

lesson 的值成为渲染后 ConfigMap 的 data.lesson。

## 进阶

下次轮询会更新 ConfigMap，重启恢复打包时的默认值。

## 挑战

Apply 没有对象归属清单。安全清理需要记录资源标识，并在删除前检查归属。

[← 26-manifests](../stages/26-manifests.md)
