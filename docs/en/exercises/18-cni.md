# Connect a Pod to a local network

## Warm-up

Run `ip addr show course0` on Linux while the Pod exists. The gateway is normally 10.42.0.1.

## Experiment

Compare `kubectl get pod classroom -o wide` against `ip addr`. The Pod has an address separate from the host interface.

## Challenge

Create a second copy named classroom2, wait for Ready and compare both Pod IPs. Each namespace can bind port 80. Delete both before stopping the runtime.

[← 18-cni](../stages/18-cni.md)
