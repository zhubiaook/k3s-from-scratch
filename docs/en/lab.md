# Lab guide

[简体中文](../zh-CN/lab.md) · [Course index](../../README.md) · [Source guide](source-guide.md)

## Start small

Use Go 1.26.12 or newer, Make, Git and a POSIX shell. Start in a clean checkout. Save your own edits before switching. Each branch contains the code shown in its lesson. Links to local code follow the current checkout, so switch before reading an early implementation.

```sh
git switch stage-01-cli
make verify
./bin/k3s server
./bin/k3s agent
git diff stage-01-cli..stage-02-architecture -- pkg
git switch stage-02-architecture
make verify
git switch main
```

The first command pair prints the selected role. In stage 02 follow component order in the trace. Progress through [the plan](course.md) one branch at a time. Stage 21a repeats stage 21 with embedded Kubernetes commands. Use a separate working directory for experiments if you want to keep the course index open.

```sh
git worktree add ../k3s-lesson stage-01-cli
```

## Set up the complete lab

Use a **dedicated disposable Ubuntu host with systemd and cgroup v2**. The course manipulates forwarding, iptables, nftables, CNI, cgroups and network namespaces as root. Avoid existing Kubernetes installations and overlapping 10.42.0.0/16, 10.43.0.0/16 or 172.27.222.0/24 networks. Keep the host isolated from public traffic. Use SSH key access, curl, iproute2, iptables, nftables, util-linux and a working Ubuntu package mirror. The tested target was Ubuntu 24.04.5 amd64. The development host needs Skopeo, SSH and SCP. The first build compiles Kubernetes and can take several minutes.

```sh
export LAB_HOST=root@your-lab
export LAB_ARCH=amd64
make lab-setup
sh scripts/cache-all.sh
make verify
```

Setup writes to `/opt/k3s-from-scratch` on the target. It extracts Ubuntu packages there and fetches Helm if absent. The development host pulls each [image](../../scripts/images.txt) for Linux and the target architecture, then transfers archives. Containerd imports them at startup. Repeat setup when changing branches and refresh the cache when the image list changes. The local upstream checkout is never required.

On macOS, `make verify` runs unit, vet and race checks locally and the full workload on the prepared host. On Linux the same target runs locally and expects a prepared Linux root with runtime tools. From a separate Linux development host use `make test-e2e` for remote execution. For a local Docker datastore test, preload a Linux BusyBox image and run `make test-docker`. Override `TEST_IMAGE` to use another local image with a shell.

## Inspect a running cluster

```sh
make lab-up SERVERS=1 AGENTS=2
make lab-status
ssh "$LAB_HOST" 'cd /opt/k3s-from-scratch && bin/kubectl --kubeconfig=.local/k3s/admin.kubeconfig get pods -A -o wide'
make lab-down
```

| SERVERS | Topology | Directory |
| --- | --- | --- |
| 1 | Full server and SQLite through Kine | .local/k3s |
| 2 | Full server and one control-only server sharing external etcd | .local/ha2 |
| 3 | Full server and two control-only servers with three embedded etcd members | .local/ha3 |

AGENTS selects 0–9 additional workers. Each gets a network namespace and a systemd slice. Multiple processes on one host share a kernel, physical resources and a failure domain. The full server owns add-ons. A control-only server has no kubelet and does not appear as a worker Node. Use the directory in the table for its cluster's admin kubeconfig. Keep credentials private.

Stop the persistent lab before another topology or test. Down removes lab networking and stops bundled deployments, preserving cluster data. Delete your own workloads before shutdown. The stop script assumes a dedicated cluster. The demo uses disposable data. For debugging use `journalctl -u k3s-course-local`, `bin/kubectl describe pod` with the lab kubeconfig, and `ip netns list` on the target. During startup transient connection errors can precede readiness. Check the final exit status and the markers in [verification](verification.md).

## Exercise operations

```sh
make test-ha
make test-topology
make test-operations
make package
make test-distribution
```

Run sequentially. These tests stop and resume lab processes, restore a snapshot into a separate cluster, rotate disposable credentials, and install and remove a systemd unit. Test the two-server variant separately with `make lab-up SERVERS=2` or run `sh tests/ha.sh 2` inside the prepared host root with its bin directory on PATH.

## Install a package manually

On the lab host, use the archive under `/opt/k3s-from-scratch/dist`. Verify its digest against a trusted copy. The archive contains runtime tools and images. It excludes the lab data directory. The installation root must be unused.

```sh
cd /opt/k3s-from-scratch/dist
sha256sum -c k3s-course-linux-x86_64.tar.gz.sha256
tar xzf k3s-course-linux-x86_64.tar.gz
cd k3s-course
sh scripts/install.sh
systemctl status k3s-course
systemctl restart k3s-course
systemctl stop k3s-course
systemctl start k3s-course
sh scripts/uninstall.sh
```

Default uninstall keeps state at `/opt/k3s-course/.local`. Back it up and move it aside before reinstalling. For a disposable installation only, choose `sh scripts/uninstall.sh --purge` at uninstall time to remove the installation tree. Back up local volumes under `/var/lib/k3s-course/storage` separately. The systemd unit starts transient component units. Inspect them individually if the top-level unit is active but the API is unavailable.
