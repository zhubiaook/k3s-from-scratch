# Route an HTTP request through Traefik

## Warm-up

The container listens on 8000 and the Service targets the named port web.

## Experiment

The request goes directly to a ClusterIP. The header supplies the application name without public DNS.

## Challenge

Use a second nginx Pod with different content and map other.test to its Service. Both requests use the same Traefik IP.

[← 29-ingress](../stages/29-ingress.md)
