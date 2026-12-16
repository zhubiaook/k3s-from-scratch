# Share an external datastore across servers

## Warm-up

Only the full server registers a kubelet. The second API runs in a private network and UTS namespace.

## Experiment

Both API processes use tls/service.key so either can validate a service account token.

## Challenge

One external member is a single point of failure. Additional API processes do not replicate that member.

[← 32-external-db](../stages/32-external-db.md)
