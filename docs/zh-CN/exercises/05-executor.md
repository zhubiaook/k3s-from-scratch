# 按组件就绪状态控制启动顺序

## 基础

查看 `append(control.Components(), agent.Components()...)`，下一项是 containerd。

## 进阶

在 store 分支使用 `return io.ErrUnexpectedEOF`，断言启动记录只有 store。

## 挑战

添加 `case <-time.After(time.Second): cancel(fmt.Errorf("%s readiness timeout", name))`。测试执行器等待取消且不调用 ready。

[← 05-executor](../stages/05-executor.md)
