# 注册节点代理并验证节点身份

## 基础

在脚本副本中把 `--node-name blue` 改成 `--node-name green` 并检查 registered=green。

## 进阶

节点代理读取 agent/password，服务端从 nodes/blue 重载摘要，退出进程后两者均保留。

## 挑战

用两个协程在同一 Registry 上对同一名称调用 Ensure，用缓冲通道收集结果。查找与保存由同一把锁保护，应只有一个成功。

[← 10-registration](../stages/10-registration.md)
