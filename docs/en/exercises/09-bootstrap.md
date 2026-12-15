# Initialize and reload cluster bootstrap data

## Warm-up

Pods use 10.42.0.0/16 and Services use 10.43.0.0/16.

## Experiment

Run `make demo` twice. Different temporary paths produce different cluster IDs.

## Challenge

Write `{` to bootstrap.json, call Load and assert both a non-nil error and unchanged file bytes.

[← 09-bootstrap](../stages/09-bootstrap.md)
