# 注册节点并启动使用宿主机网络的 Pod

## 基础

主体为 system:node:local，组为 system:nodes，节点名覆盖参数必须匹配。

## 进阶

将 sleep 300 改成 sleep 15，延迟删除并观察重启数。默认重启策略为 Always。

## 挑战

移除 nodeName 并观察事件。尚无就绪节点，调度器无法安置此普通 Pod。

[← 17-kubelet](../stages/17-kubelet.md)
