# 36-distribution · Package, install, run under systemd, verify and uninstall

Previous · [`stage-35-cluster-operations`](35-cluster-operations.md) · Rotate certificates and tokens and verify Secrets encryption

Use Go 1.26.12+ and Make. Check out `stage-36-distribution`.

## Why this change matters

A runnable distribution must keep tools, cached images, state and service lifetime consistent across restarts.

```mermaid
flowchart LR
    Build --> Archive
    Images --> Archive
    Archive --> Install
    Install --> Systemd --> Cluster
    Cluster --> Verify --> Uninstall
```

## Follow the code

[scripts/install.sh](../../../scripts/install.sh) · package.sh includes selected executables, runtime dependencies, cached images and scripts. The systemd unit delegates start and stop to cluster.sh. tests/distribution.sh owns a disposable installation at /opt/k3s-course.

## Run and observe

```sh
make lab-setup
sh scripts/cache-all.sh
make package
make test-distribution
```

On a clean dedicated Ubuntu lab, check the SHA-256 result, CoreDNS rollout and distribution=ok. A ConfigMap survives restart. The test removes only its temporary installation. Build output remains in the lab dist directory.

## Failure experiment

```sh
make test-distribution
```

An existing /opt/k3s-course or unit makes the test stop before installation. For a manual install, uninstall.sh retains state by default. Its --purge option removes the entire installation directory. Keep backups elsewhere.

## Compare with upstream

[install.sh](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/install.sh) · Upstream distributes a self-extracting binary and a platform-aware installer. The course uses a Linux archive, a fixed installation root and systemd. No automatic upgrades, rollback or multi-host installer.

## Exercises

### Warm-up

What makes the archive portable across lab runs?

Hint · Inspect cp -L.

### Experiment

Which command starts the cluster?

Hint · Read the unit file.

### Challenge

What should an upgrade preserve?

Hint · Trace restart-proof.

[Reference answers](../exercises/36-distribution.md)

Next · —
