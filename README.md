# K3s from Scratch

[简体中文](README.zh-CN.md) · [Plan](docs/en/course.md) · [Lab guide](docs/en/lab.md) · [Architecture](docs/en/architecture.md) · [Source guide](docs/en/source-guide.md) · [Verification](docs/en/verification.md) · [Extensions](docs/en/extensions.md)

Follow one Go program from its first two commands to a working Linux cluster. Each of the **37 runnable branches** adds a small, observable change. The course implements orchestration independently and embeds real Kubernetes commands from stage 21a.

## First lesson

Use Go 1.26.12+, Make and a POSIX shell. Keep this index open on main and try the first branch in a separate worktree.

```sh
git worktree add ../k3s-lesson stage-01-cli
cd ../k3s-lesson
make verify
./bin/k3s server
./bin/k3s agent
git switch stage-02-architecture
git diff stage-01-cli..HEAD -- pkg
make verify
```

The first branch prints `role=server` and `role=agent`. In the second, compare which components start under each role. Open the lesson for the branch you are running. Each includes a failure experiment and three exercises with separate answers.

## Final cluster

```mermaid
flowchart LR
    CLI --> Supervisor
    Supervisor --> API
    API --> Kine --> SQLite
    API --> Etcd
    Scheduler --> API
    Controllers --> API
    Agent --> Supervisor
    Agent --> Kubelet --> Containerd --> Pod
    Kubelet --> API
    Agent --> Flannel
    Agent --> Proxy
    Agent --> Policy
    API --> Addons
```

Run from **main**. Use a disposable Ubuntu host with systemd, cgroup v2, SSH root access and no existing Kubernetes cluster. The lab changes host networking. Install Skopeo on the development host. Read the [lab guide](docs/en/lab.md) before starting.

```sh
export LAB_HOST=root@your-lab
export LAB_ARCH=amd64
make lab-setup
sh scripts/cache-all.sh
make verify
make test-ha
make test-topology
make test-operations
make package
make test-distribution
```

The lab imports images pulled on the development host. It runs separate network namespaces on **one physical machine**. The course simplifies registration, load balancing, network policy, add-ons and upgrades. It is intended for teaching. See [scope and test limits](docs/en/verification.md).

## Branch index

### Architecture

- VERIFIED · [`stage-01-cli`](docs/en/stages/01-cli.md) · Run server and agent commands
- VERIFIED · [`stage-02-architecture`](docs/en/stages/02-architecture.md) · Trace simulated control plane and node startup
- VERIFIED · [`stage-03-lifecycle`](docs/en/stages/03-lifecycle.md) · Cancel concurrent tasks and shut down cleanly
- VERIFIED · [`stage-04-configuration`](docs/en/stages/04-configuration.md) · Verify flag, environment and file precedence
- VERIFIED · [`stage-05-executor`](docs/en/stages/05-executor.md) · Gate startup on component readiness

### Cluster foundations

- VERIFIED · [`stage-06-supervisor`](docs/en/stages/06-supervisor.md) · Reach the supervisor over HTTP
- VERIFIED · [`stage-07-pki`](docs/en/stages/07-pki.md) · Issue and verify TLS certificates
- VERIFIED · [`stage-08-token`](docs/en/stages/08-token.md) · Accept valid tokens and reject invalid ones
- VERIFIED · [`stage-09-bootstrap`](docs/en/stages/09-bootstrap.md) · Initialize and reload cluster bootstrap data
- VERIFIED · [`stage-10-registration`](docs/en/stages/10-registration.md) · Register an agent and verify node identity

### Control plane

- VERIFIED · [`stage-11-datastore`](docs/en/stages/11-datastore.md) · Persist data with Kine and SQLite across restarts
- VERIFIED · [`stage-12-apiserver`](docs/en/stages/12-apiserver.md) · Start a real Kubernetes API server and check readiness
- VERIFIED · [`stage-13-kubeconfig`](docs/en/stages/13-kubeconfig.md) · Query the API with kubectl and generated credentials
- VERIFIED · [`stage-14-controller-manager`](docs/en/stages/14-controller-manager.md) · Observe a controller reconcile replicas
- VERIFIED · [`stage-15-scheduler`](docs/en/stages/15-scheduler.md) · Trace a scheduling decision with a test node

### Workloads

- VERIFIED · [`stage-16-containerd`](docs/en/stages/16-containerd.md) · Inspect the running container runtime through CRI
- VERIFIED · [`stage-17-kubelet`](docs/en/stages/17-kubelet.md) · Register a node and start a host-network Pod
- VERIFIED · [`stage-18-cni`](docs/en/stages/18-cni.md) · Connect a Pod to a local network
- VERIFIED · [`stage-19-flannel`](docs/en/stages/19-flannel.md) · Inspect Flannel subnet allocation and routes
- VERIFIED · [`stage-20-kube-proxy`](docs/en/stages/20-kube-proxy.md) · Reach a workload through a Service
- VERIFIED · [`stage-21-single-node`](docs/en/stages/21-single-node.md) · Run Kubernetes as child processes and reach an application on one node
- VERIFIED · [`stage-21a-embedded-executor`](docs/en/stages/21a-embedded-executor.md) · Run the same workload with embedded Kubernetes commands and compare the result with stage 21

### Multiple nodes

- VERIFIED · [`stage-22-load-balancer`](docs/en/stages/22-load-balancer.md) · Observe agent endpoint failover
- VERIFIED · [`stage-23-tunnel`](docs/en/stages/23-tunnel.md) · Verify a reverse tunnel between server and agent
- VERIFIED · [`stage-24-multi-node`](docs/en/stages/24-multi-node.md) · Join a second node and test cross-node Pod traffic
- VERIFIED · [`stage-25-network-policy`](docs/en/stages/25-network-policy.md) · Verify allowed and denied traffic

### Bundled services

- VERIFIED · [`stage-26-manifests`](docs/en/stages/26-manifests.md) · Reconcile manifests and install a Helm chart
- VERIFIED · [`stage-27-coredns`](docs/en/stages/27-coredns.md) · Resolve a Service name from a Pod
- VERIFIED · [`stage-28-local-storage`](docs/en/stages/28-local-storage.md) · Retain PVC data across Pod replacement
- VERIFIED · [`stage-29-ingress`](docs/en/stages/29-ingress.md) · Route an HTTP request through Traefik
- VERIFIED · [`stage-30-servicelb`](docs/en/stages/30-servicelb.md) · Expose a LoadBalancer Service with the cloud controller
- VERIFIED · [`stage-31-metrics`](docs/en/stages/31-metrics.md) · Read resource usage from Metrics Server

### High availability and operations

- VERIFIED · [`stage-32-external-db`](docs/en/stages/32-external-db.md) · Share an external datastore across servers
- VERIFIED · [`stage-33-embedded-etcd`](docs/en/stages/33-embedded-etcd.md) · Verify quorum and failover with embedded etcd
- VERIFIED · [`stage-34-snapshot`](docs/en/stages/34-snapshot.md) · Restore cluster state from a snapshot
- VERIFIED · [`stage-35-cluster-operations`](docs/en/stages/35-cluster-operations.md) · Rotate certificates and tokens and verify Secrets encryption

### Distribution

- VERIFIED · [`stage-36-distribution`](docs/en/stages/36-distribution.md) · Package, install, run under systemd, verify and uninstall

Apache-2.0 · Upstream reference [k3s-io/k3s @ e9ea7119](https://github.com/k3s-io/k3s/tree/e9ea7119a4f59ea0f01c66b2952abe376b10dd18)
