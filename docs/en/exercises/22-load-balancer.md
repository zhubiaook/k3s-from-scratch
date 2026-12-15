# Observe agent endpoint failover

## Warm-up

The agent receives `--server "https://127.0.0.1:1,$url"`. The second entry is the live supervisor.

## Experiment

New rejects an http URL before the first probe. TestRejectPlaintext checks this.

## Challenge

Use `w.WriteHeader(503)` on the first test server. Select should choose the second even though the first TCP connection succeeded.

[← 22-load-balancer](../stages/22-load-balancer.md)
