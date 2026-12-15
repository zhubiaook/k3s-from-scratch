# Inspect Flannel subnet allocation and routes

## Warm-up

10.42.0.1/24 becomes 10.42.0.0/24. The first host address serves as gateway.

## Experiment

Run `ip -d link show flannel.1` during the demo and check the VNI and MTU.

## Challenge

Pass `FLANNEL_SUBNET=10.42.9.1/24 FLANNEL_MTU=1400` and require 10.42.9.0/24 and 1400.

[← 19-flannel](../stages/19-flannel.md)
