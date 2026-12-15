# Trace a scheduling decision with a test node

## Warm-up

The JSONPath expression reads `.spec.nodeName`. The scheduler sets it via a binding request.

## Experiment

Before creating the node run `./bin/k3s kubectl set resources deployment lesson --requests=cpu=8`. Four CPUs cannot satisfy a single eight-CPU request.

## Challenge

Print `{.status.phase}` and `{.spec.nodeName}` together. The binding points to classroom while the Pod remains Pending until a kubelet can run it.

[← 15-scheduler](../stages/15-scheduler.md)
