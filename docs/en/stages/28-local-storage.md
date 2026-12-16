# 28-local-storage · Retain PVC data across Pod replacement

Previous · [`stage-27-coredns`](27-coredns.md) · Resolve a Service name from a Pod

Use Go 1.26.12+ and Make. Check out `stage-28-local-storage`.

## Why this change matters

Deleting a Pod destroys its writable container layer. A local persistent volume keeps a notebook available to its replacement on the same node.

```mermaid
flowchart LR
    PVC --> Scheduler
    Scheduler --> Provisioner
    Provisioner --> HelperPod --> Directory
    Writer --> Directory
    Reader --> Directory
```

## Follow the code

[manifests/local-storage.yaml](../../../manifests/local-storage.yaml) · The StorageClass waits for the first consumer. A helper creates a directory under /var/lib/k3s-course/storage. The provisioner binds a PV with node affinity. The script deletes the writer before creating a reader.

## Run and observe

```sh
make lab-setup
sh scripts/cache-all.sh
make verify
```

storage=ok means the reader found persisted in /data/note and the PV disappeared after deleting the PVC.

## Failure experiment

```sh
make lab-up
make lab-status
```

On a clean lab, omit the helper image and observe PVC events with kubectl describe pvc notebook during the experiment. Restore the cache before retrying.

## Compare with upstream

[manifests/local-storage.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/local-storage.yaml) · This uses the upstream provisioner with an explicit lab root and cached helper. The capacity request does not configure disk quotas.

## Exercises

### Warm-up

Which policy deletes data?

Hint · Inspect the StorageClass.

### Experiment

Why wait for the consumer?

Hint · Look at volumeBindingMode.

### Challenge

What if the selected node fails?

Hint · Compare replacement and replication.

[Reference answers](../exercises/28-local-storage.md)

Next · [`stage-29-ingress`](29-ingress.md) · Route an HTTP request through Traefik
