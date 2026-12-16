# Package, install, run under systemd, verify and uninstall

## Warm-up

It dereferences image cache links, so the archive carries image bytes. It never copies .local.

## Experiment

ExecStart calls cluster.sh up with SERVERS and AGENTS from cluster.env. The service remains active after the helper exits.

## Challenge

Back up state, keys, volume paths and topology before changing binaries. Restart-proof checks state persistence on the same version. It cannot establish cross-version compatibility.

[← 36-distribution](../stages/36-distribution.md)
