# 源码阅读指南

## 01-cli · 运行 server 和 agent 命令

[pkg/cli/cmds/app.go](../../pkg/cli/cmds/app.go) → [main.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/main.go)

从 main.go 开始。NewApp 将注入的两个函数绑定到 urfave 命令，RunContext 解析参数并选择一个处理函数。通过应用的 Writer 输出，测试就能捕获结果而无需替换标准输出。

上游用 initExecutor 包装处理函数。等到需要监管组件时再引入该步骤。
