# Verification and scope

[简体中文](../zh-CN/verification.md) · [Lab commands](lab.md) · [Branch index](../../README.md)

The status describes a lesson's observable outcome. PLANNED means the outcome is specified. IMPLEMENTED means code is present. VERIFIED means the lesson check ran successfully in its stated environment. BLOCKED records an unavailable check. A verified simulation demonstrates the modeled behavior only.

## Reproduction matrix

| Stages | Implementation and evidence | Environment |
| --- | --- | --- |
| 01–05 | Command dispatch, startup order, cancellation, configuration precedence and readiness gates. Workers are simulated. | Native Go |
| 06–10 | Real supervisor requests, TLS, token checks, persisted bootstrap and registration. Kubernetes workers are still simulated. | Native Go |
| 11 | Kine with SQLite. Close and reopen the datastore, then read the original key. | Native Go and Linux |
| 12–15 | API readiness, kubectl, controller and scheduler as child processes. Stage 15 uses a synthetic Node. | Native Go |
| 16–21 | Real CRI and kubelet, local bridge, Flannel, kube-proxy and single-node HTTP. Stage 21 runs Kubernetes as child processes. | Ubuntu amd64 |
| 21a–25 | Embedded commands, supervisor selection, reverse identity request, two kubelets and packet policy. | Ubuntu amd64 |
| 26–31 | Helm release, manifest repair, DNS, volume replacement, Ingress, ServiceLB and resource metrics. | Ubuntu amd64 |
| 32 | Two API servers write and read one ConfigMap through an external etcd. | Ubuntu amd64 |
| 33–34 | Three voting members, quorum loss and recovery, snapshot restoration in a separate API process. | Ubuntu amd64 |
| 35 | Offline credentials, authenticated HTTP and encrypted Secret rewrite in a disposable control plane. | Ubuntu amd64 |
| 36 | SHA-256 check, systemd installation, rollout, restart persistence and removal. | Ubuntu amd64 |

The course was developed on macOS arm64 with Go 1.27.5. The Linux lab used Ubuntu 24.04.5, Kubernetes v1.37.4-k3s1 and containerd 2.2.1. The following checks cover different concerns.

- `make check-stages` reads the ordered plan and checks ancestry, both lesson and answer files, formatting, vet, unit tests, Go executable build and CLI help in isolated branch archives. It needs all local branches. It does not launch every historical cluster.
- `make test-docker` runs datastore tests in Linux with a private temporary filesystem. Host-level networking is tested separately.
- `make verify` on the development Mac includes race tests, then the prepared Linux host runs the full two-node demo. Evidence includes `replacement-http=ok`, `reverse=blue`, `cross-node-http=ok`, `policy-denied=ok`, `policy-allowed=ok`, `manifest-recreated=ok`, `dns=ok`, `storage=ok`, `ingress=ok`, `servicelb=ok`, `metrics=ok` and 15 component stop records.
- `make test-ha` checks `shared-datastore=ok`, `failover=ok`, `minority-blocked=ok`, `recovered=ok` and `snapshot-restored=ok`. A timeout by itself does not prove that an operation can never commit.
- `make test-topology` starts three servers and two agents. It waits for all four bundled deployments, three Ready Nodes and three CPU samples from distinct Nodes before reporting `topology=ok`.
- `make test-operations` checks `credentials-rotated=ok`, two `encrypted=aescbc` envelopes and `encryption-rotated=ok`. The initial unencrypted check is expected to fail.
- `make package` and `make test-distribution` exercise the package and require `distribution=ok`.

## Limits

The final server runs real workloads. The teaching implementation covers a subset of K3s behavior. Supervisor selection occurs during join and the reverse tunnel carries the identity probe. Kubernetes clients use the selected API endpoint directly. Policy reconciliation polls and handles forwarded IPv4 traffic with numeric ports. The chart installs on startup. The cloud controller covers ServiceLB. Additional control planes use shared local bootstrap files, static membership and explicit API selection. Neither independent physical host failures nor automatic failover of every component was tested. Race tests cover native packages, with Linux-specific code checked separately by cross-build, vet and lab runs. Production hardening, upgrades, other architectures and [optional extensions](extensions.md) remain unverified.
