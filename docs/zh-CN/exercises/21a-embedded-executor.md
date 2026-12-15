# 用进程内嵌入的 Kubernetes 命令运行相同工作负载，与第 21 阶段对比结果

## 基础

共五个，代理清理程序仅在退出后执行。

## 进阶

将服务器 PID 代入 `ps -o comm= --ppid PID`，应看到 containerd 与 flanneld。

## 挑战

命令报错后 Supervise 会取消同组组件。共享进程中未恢复的 panic 会终止全部五个命令，而独立子进程可以独自退出。

[← 21a-embedded-executor](../stages/21a-embedded-executor.md)
