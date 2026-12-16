# Read resource usage from Metrics Server

## Warm-up

The raw node endpoint is /apis/metrics.k8s.io/v1beta1/nodes/local.

## Experiment

A rate requires a counter difference over elapsed time, so the first sample alone is insufficient.

## Challenge

The aggregation layer skips serving certificate verification in this manifest. The scraper validates the kubelet CA. For stricter aggregation issue a serving certificate and configure caBundle.

[← 31-metrics](../stages/31-metrics.md)
