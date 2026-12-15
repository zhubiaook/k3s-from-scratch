# Reading the source

## 01-cli · Run server and agent commands

[pkg/cli/cmds/app.go](../../pkg/cli/cmds/app.go) → [main.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/main.go)

Start in main.go. NewApp binds two injected functions to urfave commands. RunContext parses argv and invokes exactly one handler. Each writes to the app writer so tests can capture output without replacing stdout.

Upstream wraps handlers with initExecutor. We defer that step until we have components to supervise.
