# Reach the supervisor over HTTP

## Warm-up

The Listen default ends in 6443. Use `--listen 127.0.0.1:0` for automatic allocation.

## Experiment

TestRoutes expects 405 on POST /ping. ServeMux matched the path but rejected the method.

## Challenge

Start `./bin/k3s server` twice from separate shells. The second bind fails. Stop the first with Ctrl+C and retry.

[← 06-supervisor](../stages/06-supervisor.md)
