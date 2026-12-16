# K3s from Scratch

[简体中文](README.zh-CN.md) · [Plan](docs/en/course.md) · [Architecture](docs/en/architecture.md) · [Source guide](docs/en/source-guide.md)

**37/37** · [Package, install, run under systemd, verify and uninstall](docs/en/stages/36-distribution.md)

Runnable Go implementation, Linux cluster labs and a systemd distribution. Use a disposable Ubuntu host. Review the lab guide before installation.


```mermaid
flowchart LR
    Build --> Archive
    Images --> Archive
    Archive --> Install
    Install --> Systemd --> Cluster
    Cluster --> Verify --> Uninstall
```


Go 1.26.12+, Make and a POSIX shell. Run in the repository root.

```sh
export LAB_HOST=root@your-lab
make lab-setup
sh scripts/cache-all.sh
make verify
```

Previous · `stage-35-cluster-operations` · Rotate certificates and tokens and verify Secrets encryption

Next · —

## Progress at this checkout

- VERIFIED · [stage-01-cli](docs/en/stages/01-cli.md) · Run server and agent commands
- VERIFIED · [stage-02-architecture](docs/en/stages/02-architecture.md) · Trace simulated control plane and node startup
- VERIFIED · [stage-03-lifecycle](docs/en/stages/03-lifecycle.md) · Cancel concurrent tasks and shut down cleanly
- VERIFIED · [stage-04-configuration](docs/en/stages/04-configuration.md) · Verify flag, environment and file precedence
- VERIFIED · [stage-05-executor](docs/en/stages/05-executor.md) · Gate startup on component readiness
- VERIFIED · [stage-06-supervisor](docs/en/stages/06-supervisor.md) · Reach the supervisor over HTTP
- VERIFIED · [stage-07-pki](docs/en/stages/07-pki.md) · Issue and verify TLS certificates
- VERIFIED · [stage-08-token](docs/en/stages/08-token.md) · Accept valid tokens and reject invalid ones
- VERIFIED · [stage-09-bootstrap](docs/en/stages/09-bootstrap.md) · Initialize and reload cluster bootstrap data
- VERIFIED · [stage-10-registration](docs/en/stages/10-registration.md) · Register an agent and verify node identity
- VERIFIED · [stage-11-datastore](docs/en/stages/11-datastore.md) · Persist data with Kine and SQLite across restarts
- VERIFIED · [stage-12-apiserver](docs/en/stages/12-apiserver.md) · Start a real Kubernetes API server and check readiness
- VERIFIED · [stage-13-kubeconfig](docs/en/stages/13-kubeconfig.md) · Query the API with kubectl and generated credentials
- VERIFIED · [stage-14-controller-manager](docs/en/stages/14-controller-manager.md) · Observe a controller reconcile replicas
- VERIFIED · [stage-15-scheduler](docs/en/stages/15-scheduler.md) · Trace a scheduling decision with a test node
- VERIFIED · [stage-16-containerd](docs/en/stages/16-containerd.md) · Inspect the running container runtime through CRI
- VERIFIED · [stage-17-kubelet](docs/en/stages/17-kubelet.md) · Register a node and start a host-network Pod
- VERIFIED · [stage-18-cni](docs/en/stages/18-cni.md) · Connect a Pod to a local network
- VERIFIED · [stage-19-flannel](docs/en/stages/19-flannel.md) · Inspect Flannel subnet allocation and routes
- VERIFIED · [stage-20-kube-proxy](docs/en/stages/20-kube-proxy.md) · Reach a workload through a Service
- VERIFIED · [stage-21-single-node](docs/en/stages/21-single-node.md) · Run Kubernetes as child processes and reach an application on one node
- VERIFIED · [stage-21a-embedded-executor](docs/en/stages/21a-embedded-executor.md) · Run the same workload with embedded Kubernetes commands and compare the result with stage 21
- VERIFIED · [stage-22-load-balancer](docs/en/stages/22-load-balancer.md) · Observe agent endpoint failover
- VERIFIED · [stage-23-tunnel](docs/en/stages/23-tunnel.md) · Verify a reverse tunnel between server and agent
- VERIFIED · [stage-24-multi-node](docs/en/stages/24-multi-node.md) · Join a second node and test cross-node Pod traffic
- VERIFIED · [stage-25-network-policy](docs/en/stages/25-network-policy.md) · Verify allowed and denied traffic
- VERIFIED · [stage-26-manifests](docs/en/stages/26-manifests.md) · Reconcile manifests and install a Helm chart
- VERIFIED · [stage-27-coredns](docs/en/stages/27-coredns.md) · Resolve a Service name from a Pod
- VERIFIED · [stage-28-local-storage](docs/en/stages/28-local-storage.md) · Retain PVC data across Pod replacement
- VERIFIED · [stage-29-ingress](docs/en/stages/29-ingress.md) · Route an HTTP request through Traefik
- VERIFIED · [stage-30-servicelb](docs/en/stages/30-servicelb.md) · Expose a LoadBalancer Service with the cloud controller
- VERIFIED · [stage-31-metrics](docs/en/stages/31-metrics.md) · Read resource usage from Metrics Server
- VERIFIED · [stage-32-external-db](docs/en/stages/32-external-db.md) · Share an external datastore across servers
- VERIFIED · [stage-33-embedded-etcd](docs/en/stages/33-embedded-etcd.md) · Verify quorum and failover with embedded etcd
- VERIFIED · [stage-34-snapshot](docs/en/stages/34-snapshot.md) · Restore cluster state from a snapshot
- VERIFIED · [stage-35-cluster-operations](docs/en/stages/35-cluster-operations.md) · Rotate certificates and tokens and verify Secrets encryption
- VERIFIED · [stage-36-distribution](docs/en/stages/36-distribution.md) · Package, install, run under systemd, verify and uninstall
