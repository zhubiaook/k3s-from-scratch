# K3s from Scratch · Course plan

[简体中文](../zh-CN/course.md)

This plan describes intended outcomes, not implementation status. It assumes basic Go and Kubernetes experience. Each branch builds on its predecessor. Compare adjacent branches with Git. The final main branch will contain the complete course and implementation.

## Architecture

| Branch | Observable outcome |
| --- | --- |
| `stage-01-cli` | Run server and agent commands |
| `stage-02-architecture` | Trace simulated control plane and node startup |
| `stage-03-lifecycle` | Cancel concurrent tasks and shut down cleanly |
| `stage-04-configuration` | Verify flag, environment and file precedence |
| `stage-05-executor` | Gate startup on component readiness |

## Cluster foundations

| Branch | Observable outcome |
| --- | --- |
| `stage-06-supervisor` | Reach the supervisor over HTTP |
| `stage-07-pki` | Issue and verify TLS certificates |
| `stage-08-token` | Accept valid tokens and reject invalid ones |
| `stage-09-bootstrap` | Initialize and reload cluster bootstrap data |
| `stage-10-registration` | Register an agent and verify node identity |

## Kubernetes control plane

| Branch | Observable outcome |
| --- | --- |
| `stage-11-datastore` | Persist data with Kine and SQLite across restarts |
| `stage-12-apiserver` | Start a real Kubernetes API server and check readiness |
| `stage-13-kubeconfig` | Query the API with kubectl and generated credentials |
| `stage-14-controller-manager` | Observe a controller reconcile replicas |
| `stage-15-scheduler` | Trace a scheduling decision with a test node |

## Workloads

| Branch | Observable outcome |
| --- | --- |
| `stage-16-containerd` | Inspect the running container runtime through CRI |
| `stage-17-kubelet` | Register a node and start a host-network Pod |
| `stage-18-cni` | Connect a Pod to a local network |
| `stage-19-flannel` | Inspect Flannel subnet allocation and routes |
| `stage-20-kube-proxy` | Reach a workload through a Service |
| `stage-21-single-node` | Run Kubernetes as child processes and reach an application on one node |
| `stage-21a-embedded-executor` | Run the same workload with embedded Kubernetes commands and compare the result with stage 21 |

## Multiple nodes

| Branch | Observable outcome |
| --- | --- |
| `stage-22-load-balancer` | Observe agent endpoint failover |
| `stage-23-tunnel` | Verify a reverse tunnel between server and agent |
| `stage-24-multi-node` | Join a second node and test cross-node Pod traffic |
| `stage-25-network-policy` | Verify allowed and denied traffic |

## Bundled services

| Branch | Observable outcome |
| --- | --- |
| `stage-26-manifests` | Reconcile manifests and install a Helm chart |
| `stage-27-coredns` | Resolve a Service name from a Pod |
| `stage-28-local-storage` | Retain PVC data across Pod replacement |
| `stage-29-ingress` | Route an HTTP request through Traefik |
| `stage-30-servicelb` | Expose a LoadBalancer Service with the cloud controller |
| `stage-31-metrics` | Read resource usage from Metrics Server |

## High availability and operations

| Branch | Observable outcome |
| --- | --- |
| `stage-32-external-db` | Share an external datastore across servers |
| `stage-33-embedded-etcd` | Verify quorum and failover with embedded etcd |
| `stage-34-snapshot` | Restore cluster state from a snapshot |
| `stage-35-cluster-operations` | Rotate certificates and tokens and verify Secrets encryption |

## Distribution

| Branch | Observable outcome |
| --- | --- |
| `stage-36-distribution` | Package, install, run under systemd, verify and uninstall |

## Stage requirements

Each branch must build and run independently. Include tests, identify simulated and real components, and verify the outcome before advancing. Provide make targets for `help`, `build`, `run`, `test`, `demo`, `verify`, `clean`. Where applicable, add `lab-up`, `lab-down`, `test-integration`, `test-e2e`.

Each tutorial covers objectives, prerequisites, motivation, Mermaid diagrams, implementation steps, source walkthrough, hands-on commands, expected output, failure experiments, upstream differences, exercises and the next step. Keep English and Simplified Chinese editions in sync.

## Scope

Preserve upstream package paths, responsibilities, key function names and call relationships as they become relevant. Start with simulated components, introduce real processes, then embed Kubernetes commands. The final cluster must run real workloads.

Simplifications may cover flag and configuration compatibility, packaging and extraction, image management, host checks, logging, monitoring details and legacy behavior.

Optional implementation topics still require architecture notes and upstream references. These include rootless mode, Windows agents, Spegel, VPN, S3 snapshots, GPUs and special runtimes, offline installation, alternative CNI backends and Gateway API.
