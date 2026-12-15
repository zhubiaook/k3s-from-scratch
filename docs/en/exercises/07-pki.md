# Issue and verify TLS certificates

## Warm-up

The curl argument points to `tls/ca.crt`. Keep ca.key on the server.

## Experiment

Call `ca.Server("supervisor","127.0.0.1","lab.test")` and verify lab.test with the same roots.

## Challenge

Set `CurrentTime: pair.Leaf.NotAfter.Add(time.Second)` in VerifyOptions. The CA remains valid, isolating leaf expiry.

[← 07-pki](../stages/07-pki.md)
