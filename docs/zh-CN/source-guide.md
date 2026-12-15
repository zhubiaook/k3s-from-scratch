# 源码阅读指南

## 01-cli · 运行 server 和 agent 命令

[pkg/cli/cmds/app.go](../../pkg/cli/cmds/app.go) → [main.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/main.go)

从 main.go 开始。NewApp 将注入的两个函数绑定到 urfave 命令，RunContext 解析参数并选择一个处理函数。通过应用的 Writer 输出，测试就能捕获结果而无需替换标准输出。

上游用 initExecutor 包装处理函数。等到需要监管组件时再引入该步骤。

## 02-architecture · 观察模拟控制平面与节点组件的启动过程

[pkg/server/server.go](../../pkg/server/server.go) → [pkg/cli/server/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cli/server/server.go)

StartServer 依次调用 control.Server 和 agent.Run。工作节点命令跳过 control.Server。两条路径都传递同一个输出目标，测试可以直接检查轨迹。

上游服务端命令允许关闭本地节点代理。这里的协调函数始终包含它，并同步输出轨迹。
