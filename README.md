# K3s from Scratch

[简体中文](README.zh-CN.md) · [Plan](docs/en/course.md) · [Architecture](docs/en/architecture.md) · [Source guide](docs/en/source-guide.md)

**22/37** · [Run the same workload with embedded Kubernetes commands and compare the result with stage 21](docs/en/stages/21a-embedded-executor.md)

Embedded Kubernetes on Linux. Containerd and the VXLAN helper remain external. Reserve disk space for the first Go build.


```mermaid
flowchart LR
    K3s --> Embedded
    Embedded --> API
    Embedded --> controllers
    Embedded --> scheduler
    Embedded --> kubelet
    Embedded --> proxy
    K3s --> containerd
    K3s --> Flannel
```


Go 1.26.12+, Make and a POSIX shell. Run in the repository root.

```sh
export LAB_HOST=root@your-lab
make lab-setup
sh scripts/cache-image.sh registry.k8s.io/pause:3.10.1
sh scripts/cache-image.sh docker.io/library/nginx:1.27-alpine
make verify
```

Previous · `stage-21-single-node` · Run Kubernetes as child processes and reach an application on one node

Next · `stage-22-load-balancer` · Observe agent endpoint failover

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
- PLANNED · `stage-22-load-balancer` · Observe agent endpoint failover
- PLANNED · `stage-23-tunnel` · Verify a reverse tunnel between server and agent
- PLANNED · `stage-24-multi-node` · Join a second node and test cross-node Pod traffic
- PLANNED · `stage-25-network-policy` · Verify allowed and denied traffic
- PLANNED · `stage-26-manifests` · Reconcile manifests and install a Helm chart
- PLANNED · `stage-27-coredns` · Resolve a Service name from a Pod
- PLANNED · `stage-28-local-storage` · Retain PVC data across Pod replacement
- PLANNED · `stage-29-ingress` · Route an HTTP request through Traefik
- PLANNED · `stage-30-servicelb` · Expose a LoadBalancer Service with the cloud controller
- PLANNED · `stage-31-metrics` · Read resource usage from Metrics Server
- PLANNED · `stage-32-external-db` · Share an external datastore across servers
- PLANNED · `stage-33-embedded-etcd` · Verify quorum and failover with embedded etcd
- PLANNED · `stage-34-snapshot` · Restore cluster state from a snapshot
- PLANNED · `stage-35-cluster-operations` · Rotate certificates and tokens and verify Secrets encryption
- PLANNED · `stage-36-distribution` · Package, install, run under systemd, verify and uninstall
