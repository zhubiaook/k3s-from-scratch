# 使用生成的凭据通过 kubectl 查询 API

## 基础

保持 make run 运行，执行 `./bin/k3s kubectl --kubeconfig=.local/k3s/admin.kubeconfig get ns`。

## 进阶

将 color=blue 改为 color=green，同步更新 tests/verify.sh 的 grep。节点名保持不变。

## 挑战

用实验配置创建 ConfigMap，停止并重新执行 make run，再取回同一个对象。Kine 将其保存在 db/state.db。

[← 13-kubeconfig](../stages/13-kubeconfig.md)
