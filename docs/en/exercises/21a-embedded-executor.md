# Run the same workload with embedded Kubernetes commands and compare the result with stage 21

## Warm-up

There are five. The proxy cleanup helper runs only after shutdown.

## Experiment

Run `ps -o comm= --ppid PID` using the server PID. Expect containerd and flanneld.

## Challenge

A failed command returns an error to Supervise and cancels siblings. An unrecovered panic in a shared process terminates all five commands. A separate child process can exit independently.

[← 21a-embedded-executor](../stages/21a-embedded-executor.md)
