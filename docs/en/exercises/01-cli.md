# Run server and agent commands

## Warm-up

Run `make run ARGS=agent`. Only the agent action runs.

## Experiment

Add `Aliases: []string{"worker"}` and run `go run . worker`. Both names dispatch to the same function.

## Challenge

Inject `func(*cli.Context) error { return sentinel }` into NewApp and assert `errors.Is(app.Run([]string{"k3s","server"}), sentinel)`. Only main exits.

[← 01-cli](../stages/01-cli.md)
