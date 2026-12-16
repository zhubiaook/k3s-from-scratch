# Rotate certificates and tokens and verify Secrets encryption

## Warm-up

The CA certificate stays unchanged while the API leaf certificate changes.

## Experiment

The first key writes new ciphertext. Later keys and identity permit older encrypted and plaintext reads during migration.

## Challenge

Stop writers, back up the store and configuration, distribute the same ordered keys to all servers, restart and rewrite. Verify each object before retiring old keys. Retain backup keys separately.

[← 35-cluster-operations](../stages/35-cluster-operations.md)
