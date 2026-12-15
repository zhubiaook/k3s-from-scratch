# Register an agent and verify node identity

## Warm-up

Change `--node-name blue` to `--node-name green` in a copy of the demo and check registered=green.

## Experiment

The agent reads agent/password and the server reloads the digest under nodes/blue. Both survive process exit.

## Challenge

Start two goroutines calling Ensure on the same registry and name. Collect both results on a buffered channel. Exactly one succeeds because the lock covers lookup and save.

[← 10-registration](../stages/10-registration.md)
