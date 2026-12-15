# 运行 server 和 agent 命令

## 基础

执行 `make run ARGS=agent`，程序仅调用 agent 动作。

## 进阶

添加 `Aliases: []string{"worker"}` 并执行 `go run . worker`。两个名称调用同一个函数。

## 挑战

向 NewApp 注入 `func(*cli.Context) error { return sentinel }` 并断言 `errors.Is(app.Run([]string{"k3s","server"}), sentinel)`，只有 main 负责退出。

[← 01-cli](../stages/01-cli.md)
