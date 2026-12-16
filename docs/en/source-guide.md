# Reading the source

## 01-cli · Run server and agent commands

[pkg/cli/cmds/app.go](../../pkg/cli/cmds/app.go) → [main.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/main.go)

Start in main.go. NewApp binds two injected functions to urfave commands. RunContext parses argv and invokes exactly one handler. Each writes to the app writer so tests can capture output without replacing stdout.

Upstream wraps handlers with initExecutor. We defer that step until we have components to supervise.

## 02-architecture · Trace simulated control plane and node startup

[pkg/server/server.go](../../pkg/server/server.go) → [pkg/cli/server/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cli/server/server.go)

StartServer sequences control.Server and agent.Run. The worker command skips control.Server. Both routes pass the writer through unchanged, so the trace is also testable.

The upstream server CLI can disable the local agent. Our coordinator always includes it and runs a synchronous trace.

## 03-lifecycle · Cancel concurrent tasks and shut down cleanly

[pkg/daemons/executor/lifecycle.go](../../pkg/daemons/executor/lifecycle.go) → [pkg/signals/signals.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/signals/signals.go)

signal.NotifyContext cancels the root context. Each worker waits on Done and writes its stop event before returning. Wait joins all goroutines. A mutex serializes concurrent writes and protects the first error.

Upstream centralizes signal handling in pkg/signals. Our entry point uses the standard library and owns the cancellation boundary.

## 04-configuration · Verify flag, environment and file precedence

[pkg/configfilearg/parser.go](../../pkg/configfilearg/parser.go) → [pkg/configfilearg/parser.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/configfilearg/parser.go)

Load starts with defaults, then decodes strict YAML. urfave already resolves explicit flags over environment variables. IsSet prevents an omitted option from erasing the file value. Print exposes only named fields.

Upstream converts config into arguments and supports drop-ins. This parser reads one explicit file into a typed struct.

## 05-executor · Gate startup on component readiness

[pkg/daemons/executor/lifecycle.go](../../pkg/daemons/executor/lifecycle.go) → [pkg/daemons/executor/executor.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/executor/executor.go)

Supervise waits for each worker to close a channel via ready. On early failure cancel records a cause and releases the coordinator. Wait joins workers already started.

Upstream has typed component methods. We use one narrow interface and an ordered list to expose readiness before adding real adapters.

## 06-supervisor · Reach the supervisor over HTTP

[pkg/server/server.go](../../pkg/server/server.go) → [pkg/server/handlers/router.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/server/handlers/router.go)

StartServer binds the socket before launching workers. Serve runs in a goroutine and reports its result through done. Shutdown drains pending requests when workers stop.

Upstream routes bootstrap and Kubernetes traffic through a larger handler chain. This listener serves a plain HTTP probe on loopback by default.

## 07-pki · Issue and verify TLS certificates

[pkg/daemons/control/deps/cert.go](../../pkg/daemons/control/deps/cert.go) → [pkg/daemons/control/deps/deps.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/deps/deps.go)

LoadCA creates or reloads an ECDSA key pair in the data directory. Server fills DNS and IP subject alternative names. StartServer wraps its socket with tls.NewListener. The demo passes only the public CA certificate to curl.

Upstream provisions multiple authorities and component identities. This lesson uses a single lab authority and issues a fresh serving certificate at startup.

## 08-token · Accept valid tokens and reject invalid ones

[pkg/clientaccess/token.go](../../pkg/clientaccess/token.go) → [pkg/clientaccess/token.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/clientaccess/token.go)

Secret loads the persisted token or generates one. Require checks the Authorization header before dispatch. The demo trusts the public CA explicitly.

K3s has secure token parsing and CA hashes. The lab distributes the CA separately and uses a simple bearer secret.

## 09-bootstrap · Initialize and reload cluster bootstrap data

[pkg/bootstrap/bootstrap.go](../../pkg/bootstrap/bootstrap.go) → [pkg/bootstrap/bootstrap.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/bootstrap/bootstrap.go)

Load initializes bootstrap.json only when absent. It compares the stored fingerprint with SHA-256 of the CA PEM before returning existing state. The protected handler encodes this public subset as JSON.

Upstream also transports protected server bootstrap files. The lab keeps private keys local and returns only cluster metadata.

## 10-registration · Register an agent and verify node identity

[pkg/clientaccess/join.go](../../pkg/clientaccess/join.go) → [pkg/nodepassword/nodepassword.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/nodepassword/nodepassword.go)

Join loads the CA, stores a password and posts the node headers. Require checks the token before Registry.Ensure compares the password digest under a lock. Successful registration returns the cluster ID.

Upstream can persist node credentials in Kubernetes Secrets. Here registration uses local files and does not create a Kubernetes Node yet.

## 11-datastore · Persist data with Kine and SQLite across restarts

[pkg/cluster/storage.go](../../pkg/cluster/storage.go) → [pkg/cluster/storage.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cluster/storage.go)

Open binds a random loopback port, starts the SQLite backend and registers the Kine gRPC bridge. Close stops RPCs before joining backend workers. TestRestart uses a real etcd client.

Upstream also encrypts and stores bootstrap files through its datastore layer. Here we focus on a local gRPC endpoint for a trusted single-user lab.

## 12-apiserver · Start a real Kubernetes API server and check readiness

[pkg/daemons/control/apiserver.go](../../pkg/daemons/control/apiserver.go) → [pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go)

APIServer builds flags and a CA-backed probe. Process launches the sibling binary, polls over TLS and propagates early exits. Storage remains open until the child has exited. The tools module pins the fork and gives its command one signal setup path.

Upstream builds component flags and invokes an embedded executor. This branch isolates Kubernetes in a child process to make its lifetime observable.

## 13-kubeconfig · Query the API with kubectl and generated credentials

[pkg/clientaccess/kubeconfig.go](../../pkg/clientaccess/kubeconfig.go) → [pkg/clientaccess/kubeconfig.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/clientaccess/kubeconfig.go)

WriteConfig embeds the CA, client certificate and private key in a mode 0600 file. The kubectl command forwards arguments and respects KUBECONFIG. Its fallback is .local/k3s/admin.kubeconfig.

Upstream has helpers for multiple clients. This stage uses a dedicated admin identity. Keep the file private because it grants full lab access.

## 14-controller-manager · Observe a controller reconcile replicas

[pkg/daemons/control/controller.go](../../pkg/daemons/control/controller.go) → [pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go)

Component creates a system:kube-controller-manager identity and enables individual service accounts. Process waits for its health endpoint. The demo waits for the default service account before creating the deployment.

Upstream supports multiple servers and leader election. This single-controller lab disables election and uses an independent proxy CA for aggregated API identity.

## 15-scheduler · Trace a scheduling decision with a test node

[pkg/daemons/control/controller.go](../../pkg/daemons/control/controller.go) → [pkg/daemons/control/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/control/server.go)

StartServer adds kube-scheduler after the manager. Its dedicated system identity watches unbound Pods. The demo creates a synthetic classroom Node, patches status with capacity and Ready, then removes the startup taint.

The upstream scheduler is embedded. This command runs separately with leader election disabled. A synthetic Node replaces kubelet status only for this experiment.

## 16-containerd · Inspect the running container runtime through CRI

[pkg/agent/containerd/containerd.go](../../pkg/agent/containerd/containerd.go) → [pkg/agent/containerd/containerd.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/containerd/containerd.go)

Command writes containerd v3 settings under the data directory. Version calls CRI over a Unix socket before ctr imports archives into k8s.io. The remote host needs no Docker Hub connection. lab-setup builds on the development host and extracts Ubuntu packages under /opt/k3s-from-scratch.

Upstream manages runtime templates and image watchers. Here a startup import and Ubuntu containerd 2.x provide the same lab boundary.

## 17-kubelet · Register a node and start a host-network Pod

[pkg/daemons/agent/agent.go](../../pkg/daemons/agent/agent.go) → [pkg/daemons/agent/agent.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/agent/agent.go)

Kubelet writes a system:node identity and a configuration pointing to the local CRI socket. Both runtime and kubelet use systemd cgroups. The Pod directly names local, skips token mounts and runs sleep with imagePullPolicy Never.

Upstream assembles a larger kubelet configuration. Here we keep the runtime socket, identity, serving address and lab directories explicit.

## 18-cni · Connect a Pod to a local network

[pkg/agent/flannel/setup.go](../../pkg/agent/flannel/setup.go) → [pkg/agent/flannel/setup_linux.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/flannel/setup_linux.go)

WriteBridge creates a CNI list before containerd starts. The bridge plugin attaches a veth pair to course0 and host-local stores leases under the lab directory. The demo waits for a Ready node and lets the scheduler bind nginx.

K3s derives network settings from Flannel. Here one fixed subnet makes the local CNI path visible before an overlay is introduced.

## 19-flannel · Inspect Flannel subnet allocation and routes

[pkg/agent/flannel/flannel.go](../../pkg/agent/flannel/flannel.go) → [pkg/agent/flannel/flannel.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/flannel/flannel.go)

The tools/flanneld program registers the real VXLAN backend using the Kubernetes subnet manager. Command waits for subnet.env. parseLease masks the gateway address to derive the subnet and passes the advertised MTU to the bridge plugin.

Upstream embeds several backends. This helper imports only VXLAN and uses a lab admin config. It omits outbound masquerading.

## 20-kube-proxy · Reach a workload through a Service

[pkg/daemons/agent/agent.go](../../pkg/daemons/agent/agent.go) → [pkg/daemons/agent/agent.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/daemons/agent/agent.go)

Proxy creates a system:kube-proxy client, selects iptables and waits for local health. The demo exposes a labeled Pod. EndpointSlice updates and kernel rule updates are asynchronous, so curl retries briefly.

Upstream supports configurable proxy flags. This lab fixes the iptables mode and disables automatic conntrack tuning.

## 21-single-node · Run Kubernetes as child processes and reach an application on one node

[pkg/server/server.go](../../pkg/server/server.go) → [pkg/server/server.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/server/server.go)

StartServer constructs the complete command map. The executor now rejects missing components. scripts/demo.sh verifies Pod and Service access, creates a two-replica Deployment, deletes one Pod, waits for two ready replicas, then scales to one.

The upstream server normally runs Kubernetes commands in process. This branch intentionally keeps distinct child processes for inspection and later comparison.

## 21a-embedded-executor · Run the same workload with embedded Kubernetes commands and compare the result with stage 21

[pkg/executor/embed/embedded_linux.go](../../pkg/executor/embed/embedded_linux.go) → [pkg/executor/embed/embed.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/executor/embed/embed.go)

Embedded selects a Cobra command, supplies the original flags and calls ExecuteContext. Each ready signal follows a real HTTP probe. Flannel and containerd still run as children. Cancellation gives embedded commands a bounded grace period because some workers live until process exit.

Upstream exposes typed methods for each embedded component. This lab reuses one command specification across execution modes.

## 22-load-balancer · Observe agent endpoint failover

[pkg/agent/loadbalancer/servers.go](../../pkg/agent/loadbalancer/servers.go) → [pkg/agent/loadbalancer/servers.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/loadbalancer/servers.go)

Pool.Select rotates the start index atomically and checks /ping. Join uses the selected URL with the original trust roots. A rejected registration is returned to the caller without replay.

Upstream tracks backend health and connection weights. This lab uses request-time selection with equal weights.

## 23-tunnel · Verify a reverse tunnel between server and agent

[pkg/agent/tunnel/tunnel.go](../../pkg/agent/tunnel/tunnel.go) → [pkg/agent/tunnel/tunnel.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/tunnel/tunnel.go)

Join records the selected endpoint. Run opens a TLS WebSocket with the registered identity. reverseRoutes checks both credentials before the hub accepts requests. The only destination is the local identity handler.

Upstream routes selected kubelet and workload traffic. The lab exposes only an identity probe on the reverse channel.

## 24-multi-node · Join a second node and test cross-node Pod traffic

[pkg/agent/run.go](../../pkg/agent/run.go) → [pkg/agent/run.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/run.go)

Configure wires the four commands. Join saves signed credentials. An errgroup owns the worker and reverse connection and cancels both on exit. The lab uses nsenter for networking and separate systemd slices so kubelets cannot reap sibling cgroups.

The course sends signed client bundles over authenticated TLS. Upstream has additional bootstrap and renewal paths. A single physical host shares the kernel and failure domain.

## 25-network-policy · Verify allowed and denied traffic

[pkg/agent/netpol/netpol.go](../../pkg/agent/netpol/netpol.go) → [pkg/agent/netpol/netpol.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/netpol/netpol.go)

Run polls the API each second. Batch expands selectors and emits allows before a final drop per isolated IP. Separate hooks evaluate ingress and egress. The supervisor cancels Run and the controller deletes its table.

Upstream integrates kube-router. This teaching compiler handles IPv4 forwarded traffic, selectors, IP blocks and numeric ports. Named port allowances are skipped. Same-bridge enforcement depends on bridge filtering. Polling leaves convergence gaps. Do not use for production isolation.

## 26-manifests · Reconcile manifests and install a Helm chart

[pkg/deploy/controller.go](../../pkg/deploy/controller.go) → [pkg/deploy/controller.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/deploy/controller.go)

Stage writes defaults to the data directory under manifests. Run installs the chart at startup and reapplies top-level YAML files every five seconds. Cancellation stops the ticker and any active tool.

Upstream tracks AddOn objects and HelmChart resources. Here Helm runs once per server start. Only plain manifests receive periodic drift repair. No automatic pruning.

## 27-coredns · Resolve a Service name from a Pod

[manifests/coredns.yaml](../../manifests/coredns.yaml) → [manifests/coredns.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/coredns.yaml)

The kubelet writes 10.43.0.10 into Pod DNS configuration. The kube-dns Service forwards queries to CoreDNS, whose service account watches Services and EndpointSlices. The resolver script compares the answer with the API.

The upstream manifest is adapted for one IPv4 domain with a static empty NodeHosts file. External DNS depends on routing to the host resolvers.

## 28-local-storage · Retain PVC data across Pod replacement

[manifests/local-storage.yaml](../../manifests/local-storage.yaml) → [manifests/local-storage.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/local-storage.yaml)

The StorageClass waits for the first consumer. A helper creates a directory under /var/lib/k3s-course/storage. The provisioner binds a PV with node affinity. The script deletes the writer before creating a reader.

This uses the upstream provisioner with an explicit lab root and cached helper. The capacity request does not configure disk quotas.

## 29-ingress · Route an HTTP request through Traefik

[manifests/traefik.yaml](../../manifests/traefik.yaml) → [manifests/traefik.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/traefik.yaml)

The deployment starts Traefik on port 8000. Its Service exposes port 80. The IngressClass selects the controller, which reads Ingress objects and EndpointSlices with its own service account.

Upstream installs two Helm charts. Here a compact manifest enables the Kubernetes Ingress provider only. TLS automation and custom routing resources are omitted.

## 30-servicelb · Expose a LoadBalancer Service with the cloud controller

[pkg/cloudprovider/servicelb.go](../../pkg/cloudprovider/servicelb.go) → [pkg/cloudprovider/servicelb.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cloudprovider/servicelb.go)

The supervised controller lists Services every two seconds. desired assigns the Service UID as owner and creates a container per port. Ready Pod host addresses populate status. Context cancellation stops polling.

This compact cloud controller implements the load balancer role for default-class IPv4 Services using Cluster traffic policy. It omits node pools and cloud instance discovery. The lab allows namespaced IPv4 forwarding and gives the helper NET_ADMIN.

## 31-metrics · Read resource usage from Metrics Server

[manifests/metrics-server-deployment.yaml](../../manifests/metrics-server-deployment.yaml) → [manifests/metrics-server/metrics-server-deployment.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/metrics-server/metrics-server-deployment.yaml)

Metrics Server authenticates to the kubelet, verifies its certificate with the mounted CA and samples every 15 seconds. APIService delegates metrics.k8s.io requests to its Service.

Upstream manifests are adapted for cached images, internal IPs and the lab CA. No historical monitoring backend is installed.

## 32-external-db · Share an external datastore across servers

[pkg/cluster/storage.go](../../pkg/cluster/storage.go) → [pkg/cluster/cluster.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cluster/cluster.go)

Connect retains the local SQLite path unless an endpoint is supplied. Prepare creates separate datastore credentials. scripts/ha.sh distributes bootstrap files to a control-only server and starts both with leader election. The lab owns the external process.

The course uses external etcd with mutual TLS. It distributes bootstrap files locally under root permissions. Upstream also supports external SQL through Kine and encrypted bootstrap distribution.

## 33-embedded-etcd · Verify quorum and failover with embedded etcd

[pkg/etcd/etcd.go](../../pkg/etcd/etcd.go) → [pkg/etcd/etcd.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/etcd/etcd.go)

Each supervisor starts an embedded member, waits for readiness, then points its API at that member. Peer and client ports require mutual TLS. The supervisor closes etcd after its Kubernetes commands stop.

Static membership replaces upstream discovery and learner promotion. The experiment switches API clients explicitly. All members share a physical host, so this cannot establish host failure tolerance.

## 34-snapshot · Restore cluster state from a snapshot

[pkg/etcd/snapshot.go](../../pkg/etcd/snapshot.go) → [pkg/etcd/snapshot.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/etcd/snapshot.go)

Save streams one authenticated endpoint into a temporary directory and publishes a new file without overwriting. Restore verifies the hash, bumps revisions and bootstraps a fresh single member. Keep the matching bootstrap keys separately.

Only local on-demand snapshots and restore into a new single member are covered. Upstream adds scheduling, retention and object storage.

## 35-cluster-operations · Rotate certificates and tokens and verify Secrets encryption

[pkg/cli/operations/operations.go](../../pkg/cli/operations/operations.go) → [pkg/cli/secretsencrypt/secrets_encrypt.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/cli/secretsencrypt/secrets_encrypt.go)

With the control plane stopped, operations certificate renews serving credentials under the same CA, token replaces the join secret and rotate-key prepends a fresh AES key. Restart loads the configuration. Online rewrite updates Secret annotations to force writes.

This lab uses offline rotation, retains old encryption keys and an identity read fallback, and verifies a single-server migration. It omits CA replacement and upstream distributed rotation coordination. Protect the data directory and snapshots.

## 36-distribution · Package, install, run under systemd, verify and uninstall

[scripts/install.sh](../../scripts/install.sh) → [install.sh](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/install.sh)

package.sh includes selected executables, runtime dependencies, cached images and scripts. The systemd unit delegates start and stop to cluster.sh. tests/distribution.sh owns a disposable installation at /opt/k3s-course.

Upstream distributes a self-extracting binary and a platform-aware installer. The course uses a Linux archive, a fixed installation root and systemd. No automatic upgrades, rollback or multi-host installer.
