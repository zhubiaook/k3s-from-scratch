# 取消并发任务并优雅退出

## 基础

检查 `make demo` 最后一个区段，三条退出事件对应三个组件。

## 进阶

在 main 添加 `ctx, cancel := context.WithTimeout(ctx, time.Second)` 并延迟调用 cancel，同样会关闭 Done 通道。

## 挑战

逐组件比较 `strings.Index(trace,"mock "+name)` 和 `strings.Index(trace,"stopped "+name)`，两者都应存在且前者更小。

[← 03-lifecycle](../stages/03-lifecycle.md)
