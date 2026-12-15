# Cancel concurrent tasks and shut down cleanly

## Warm-up

Read the last section of `make demo`. Three stopped events match its three components.

## Experiment

Wrap ctx with `ctx, cancel := context.WithTimeout(ctx, time.Second)` and defer cancel in main. The same Done channel closes.

## Challenge

For each component compare `strings.Index(trace,"mock "+name)` and `strings.Index(trace,"stopped "+name)`. Require both to exist and the first index to be smaller.

[← 03-lifecycle](../stages/03-lifecycle.md)
