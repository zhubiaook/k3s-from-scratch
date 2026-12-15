# Persist data with Kine and SQLite across restarts

## Warm-up

The server uses `<data-dir>/db/state.db`. The demo removes its temporary directory on exit.

## Experiment

Change the Get path to /registry/other. The response has zero KVs and the assertion fails.

## Challenge

Call `c.Put(ctx,"/registry/lab","green")` after blue and check for green on restart. The key stays unique.

[← 11-datastore](../stages/11-datastore.md)
