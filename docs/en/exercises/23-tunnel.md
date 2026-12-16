# Verify a reverse tunnel between server and agent

## Warm-up

The path is /v1-k3s/connect over wss.

## Experiment

Request /v1-k3s/nodes/green/ping using the lab token while only blue is online. Expect HTTP 503.

## Challenge

After Ensure succeeds, call Check with another random value. Expect an error and confirm the original still works.

[← 23-tunnel](../stages/23-tunnel.md)
