# Expose a LoadBalancer Service with the cloud controller

## Warm-up

The controller uses status.hostIP from a Ready forwarding Pod.

## Experiment

One container handles TCP 8080 and the other UDP 53. They target the Service ClusterIP.

## Challenge

A new UID changes the selector and DaemonSet name, preventing adoption of Pods from the old Service.

[← 30-servicelb](../stages/30-servicelb.md)
