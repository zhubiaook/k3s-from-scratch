# Verify allowed and denied traffic

## Warm-up

Both chains attach to forward at priority -5.

## Experiment

The second wget keeps timing out because nginx listens on 80.

## Challenge

Select app local-client with no egress rules. An ingress permit alone cannot restore the flow.

[← 25-network-policy](../stages/25-network-policy.md)
