# 01-cli · Run server and agent commands

Previous · —

Use Go 1.26.12+ and Make. Check out `stage-01-cli`.

## Why this change matters

A single executable must distinguish a control-plane host from a worker before it loads any cluster state. Follow the command name through the program.

```mermaid
flowchart LR
    main --> NewApp
    NewApp --> server.Run
    NewApp --> agent.Run
```

## Follow the code

[pkg/cli/cmds/app.go](../../../pkg/cli/cmds/app.go) · Start in main.go. NewApp binds two injected functions to urfave commands. RunContext parses argv and invokes exactly one handler. Each writes to the app writer so tests can capture output without replacing stdout.

## Run and observe

```sh
make build
./bin/k3s --help
make demo
```

Look for role=server followed by role=agent. Both commands return immediately. No background process owns a socket.

## Failure experiment

```sh
./bin/k3s server --invalid
```

The parser rejects the flag before dispatch. Run `echo $?` immediately and expect a nonzero exit code.

## Compare with upstream

[main.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/main.go) · Upstream wraps handlers with initExecutor. We defer that step until we have components to supervise.

## Exercises

### Warm-up

Print only the worker role.

Hint · Use ARGS.

### Experiment

Make worker an alias for agent and check its output.

Hint · Edit the agent command.

### Challenge

Test a handler error without exiting the test process.

Hint · Call app.Run directly.

[Reference answers](../exercises/01-cli.md)

Next · [`stage-02-architecture`](02-architecture.md) · Trace simulated control plane and node startup
