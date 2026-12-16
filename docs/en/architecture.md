# Architecture evolution

## 01-cli · Run server and agent commands


```mermaid
flowchart LR
    main --> NewApp
    NewApp --> server.Run
    NewApp --> agent.Run
```

A single executable must distinguish a control-plane host from a worker before it loads any cluster state. Follow the command name through the program.

## 02-architecture · Trace simulated control plane and node startup


```mermaid
flowchart LR
    server --> control.Server
    server --> agent.Run
    worker --> agent.Run
```

A single machine can both schedule and run a workload. Compare the component lists before deciding whether the two roles are mutually exclusive.

## 03-lifecycle · Cancel concurrent tasks and shut down cleanly


```mermaid
flowchart LR
    SIGTERM --> NotifyContext
    NotifyContext --> workers
    workers --> Wait
```

A server command now remains active until interrupted. If main returned as soon as it launched workers, they would never finish their cleanup.

## 04-configuration · Verify flag, environment and file precedence


```mermaid
flowchart LR
    defaults --> YAML
    YAML --> environment
    environment --> flags
    flags --> validation
```

A lab can share a YAML file and give each node its own identity. Inspect the resolved values without starting any workers.

## 05-executor · Gate startup on component readiness


```mermaid
flowchart LR
    store --> API
    API --> controllers
    controllers --> scheduler
    scheduler --> node
```

Storage must accept requests before API startup. A component can signal readiness while continuing to run.

## 06-supervisor · Reach the supervisor over HTTP


```mermaid
flowchart LR
    client --> listener
    listener --> ServeMux
    ServeMux --> ping
```

A worker needs an address it can actually contact. A small HTTP route lets us check reachability before handling credentials.

## 07-pki · Issue and verify TLS certificates


```mermaid
flowchart LR
    CA --> certificate
    certificate --> supervisor
    CA --> curl
    curl --> supervisor
```

A supervisor address alone cannot establish identity. The client needs a trusted issuer and the certificate must name the host it contacted.

## 08-token · Accept valid tokens and reject invalid ones


```mermaid
flowchart LR
    agent --> TLS
    TLS --> Require
    Require --> config
```

TLS identifies the server. The server also needs evidence that the client may request cluster configuration.

## 09-bootstrap · Initialize and reload cluster bootstrap data


```mermaid
flowchart LR
    CA --> Load
    Load --> disk
    Load --> config
    config --> agent
```

If each restart generated a new cluster ID, a worker could silently join a different cluster. Persist the network ranges and authority fingerprint with that ID.

## 10-registration · Register an agent and verify node identity


```mermaid
flowchart LR
    agent --> Join
    Join --> HTTPS
    HTTPS --> Registry
    Registry --> bootstrap
```

A cluster token authorizes new members. A separate random password binds a returning node to its name so another holder of the cluster token cannot silently claim it.

## 11-datastore · Persist data with Kine and SQLite across restarts


```mermaid
flowchart LR
    client --> gRPC
    gRPC --> Kine
    Kine --> SQLite
```

Kubernetes speaks the etcd API. Kine translates its operations into SQL, so a single host can persist objects without an etcd cluster.

## 12-apiserver · Start a real Kubernetes API server and check readiness


```mermaid
flowchart LR
    Supervisor --> Process
    Process --> API
    API --> Kine
    Kine --> SQLite
    Probe --> API
```

A running child process may still be installing resources. We wait for /readyz before starting anything that needs Kubernetes.

## 13-kubeconfig · Query the API with kubectl and generated credentials


```mermaid
flowchart LR
    CA --> admin
    admin --> kubeconfig
    kubeconfig --> kubectl
    kubectl --> API
    API --> Kine
```

The join token authorizes registration. Kubernetes has a separate identity system. We issue an administrator certificate for a disposable lab.

## 14-controller-manager · Observe a controller reconcile replicas


```mermaid
flowchart LR
    Deployment --> controller
    controller --> ReplicaSet
    ReplicaSet --> PodA
    ReplicaSet --> PodB
```

An API write stores intent. A controller compares that intent with the objects it watches and creates missing resources.

## 15-scheduler · Trace a scheduling decision with a test node


```mermaid
flowchart LR
    Pods --> Scheduler
    Node --> Scheduler
    Scheduler --> Binding
    Binding --> API
```

Controllers create Pods without a target. The scheduler selects a feasible Node and records the binding in the API. We can observe this decision before installing a runtime.

## 16-containerd · Inspect the running container runtime through CRI


```mermaid
flowchart LR
    K3s --> containerd
    containerd --> CRI
    archives --> ctr
    ctr --> containerd
```

A real runtime needs Linux namespaces and cgroups. Use a dedicated Ubuntu 24.04 AMD64 host with SSH, apt, systemd and root access. Substitute its address below. Install Skopeo on your development machine.

## 17-kubelet · Register a node and start a host-network Pod


```mermaid
flowchart LR
    API --> kubelet
    kubelet --> CRI
    CRI --> containerd
    containerd --> witness
```

Complete the image cache steps in the README first. We need to distinguish a real container from a scheduler binding. A host-network Pod can run before a CNI network is configured.

## 18-cni · Connect a Pod to a local network


```mermaid
flowchart LR
    kubelet --> CRI
    CRI --> bridge
    bridge --> IPAM
    IPAM --> Pod
```

Stage 17 shared the host network. To give a Pod its own address we need a virtual link, a gateway and an allocator. Use the dedicated Ubuntu host and cached images from the README.

## 19-flannel · Inspect Flannel subnet allocation and routes


```mermaid
flowchart LR
    Node --> PodCIDR
    PodCIDR --> Flannel
    Flannel --> VXLAN
    Flannel --> lease
    lease --> CNI
```

A fixed subnet would give multiple nodes overlapping addresses. Let the node controller allocate a PodCIDR and ask Flannel to manage the overlay.

## 20-kube-proxy · Reach a workload through a Service


```mermaid
flowchart LR
    client --> ClusterIP
    ClusterIP --> iptables
    iptables --> Pod
    EndpointSlice --> proxy
    proxy --> iptables
```

A Pod address changes when its sandbox is replaced. A Service gives the client one destination while kube-proxy updates forwarding rules.

## 21-single-node · Run Kubernetes as child processes and reach an application on one node


```mermaid
flowchart LR
    Kine --> API
    API --> controllers
    controllers --> scheduler
    scheduler --> kubelet
    kubelet --> containerd
    Flannel --> CNI
    Service --> proxy
    proxy --> nginx
```

A successful first response does not demonstrate reconciliation. This lab replaces a replica while keeping the same Service, then changes the desired replica count.

## 21a-embedded-executor · Run the same workload with embedded Kubernetes commands and compare the result with stage 21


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

Repeat the stage 21 workload with the same API arguments and readiness probes. The execution boundary changes. Five Kubernetes commands now share one process and one logging configuration.

## 22-load-balancer · Observe agent endpoint failover


```mermaid
flowchart LR
    agent --> Pool
    Pool --> A
    Pool --> B
    B --> register
```

An agent must still join when its first supervisor is unavailable. Give it a list of HTTPS endpoints and probe one at a time before sending a registration request.

## 23-tunnel · Verify a reverse tunnel between server and agent


```mermaid
flowchart LR
    Agent --> WebSocket
    WebSocket --> Supervisor
    Supervisor --> Hub
    Hub --> Identity
```

An agent may reach a server even when the server cannot initiate a new connection back to it. An outbound WebSocket carries a request in the opposite direction.

## 24-multi-node · Join a second node and test cross-node Pod traffic


```mermaid
flowchart LR
    Server --> CA
    CA --> Agent
    Agent --> Kubelet
    Kubelet --> CRI
    LocalPod --> VXLAN --> RemotePod
```

A registered name alone cannot run a Pod. Build the same node stack on each side and give each kubelet its own address and client identity.

## 25-network-policy · Verify allowed and denied traffic


```mermaid
flowchart LR
    Policy --> Inventory
    Pods --> Inventory
    Inventory --> nftables
    Client --> Forward --> Server
```

Routing provides reachability. Isolation also requires checking both ends of a new flow.

## 26-manifests · Reconcile manifests and install a Helm chart


```mermaid
flowchart LR
    Embed --> Stage
    Stage --> YAML --> Apply
    Stage --> Chart --> Helm
    Apply --> API
    Helm --> API
```

Once the API is ready, ship cluster services as declarative resources. Compare a periodic apply loop with Helm release ownership.

## 27-coredns · Resolve a Service name from a Pod


```mermaid
flowchart LR
    Pod --> DNSService
    DNSService --> CoreDNS
    CoreDNS --> APIServer
    APIServer --> EndpointSlices
```

Service IPs are allocated dynamically. A stable name lets clients discover the current address through a cluster resolver.

## 28-local-storage · Retain PVC data across Pod replacement


```mermaid
flowchart LR
    PVC --> Scheduler
    Scheduler --> Provisioner
    Provisioner --> HelperPod --> Directory
    Writer --> Directory
    Reader --> Directory
```

Deleting a Pod destroys its writable container layer. A local persistent volume keeps a notebook available to its replacement on the same node.

## 29-ingress · Route an HTTP request through Traefik


```mermaid
flowchart LR
    Ingress --> Traefik
    Client --> ClusterIP --> Traefik
    Traefik --> EndpointSlice --> Origin
```

Several HTTP applications can share one entry point. A controller translates the requested host and path into a backend selection.

## 30-servicelb · Expose a LoadBalancer Service with the cloud controller


```mermaid
flowchart LR
    LoadBalancer --> Controller --> DaemonSet
    DaemonSet --> HostPort
    HostPort --> ClusterIP --> Backend
    Controller --> Status
```

A bare Linux lab has no cloud load balancer API. A node port mapping and a per-node forwarding Pod can expose the requested Service port.

## 31-metrics · Read resource usage from Metrics Server


```mermaid
flowchart LR
    Kubectl --> Aggregator --> MetricsServer
    MetricsServer --> Kubelet --> Runtime
```

Resource usage is time-dependent. The aggregated API exposes recent samples without persisting a time series in the Kubernetes store.

## 32-external-db · Share an external datastore across servers


```mermaid
flowchart LR
    API1 --> ExternalEtcd
    API2 --> ExternalEtcd
    RootCA --> API1
    RootCA --> API2
```

Two API processes need a shared revision history and common trust. An external etcd instance owns persistence independently of either server.

## 33-embedded-etcd · Verify quorum and failover with embedded etcd


```mermaid
flowchart LR
    API1 --> A
    API2 --> B
    API3 --> C
    A <--> B
    B <--> C
    C <--> A
```

An external single member remains a failure point. Three voting members can continue committing writes after one becomes unavailable.

## 34-snapshot · Restore cluster state from a snapshot


```mermaid
flowchart LR
    Member --> Snapshot
    Snapshot --> Restore
    Bootstrap --> Restore
    Restore --> IsolatedAPI
```

Replicas also replicate mistakes. To recover a deleted object, preserve an earlier revision and restore it outside the running cluster.

## 35-cluster-operations · Rotate certificates and tokens and verify Secrets encryption


```mermaid
flowchart LR
    OfflineRotation --> Restart
    Restart --> API
    API --> Rewrite --> Ciphertext
    Check --> Etcd
```

Changing a key affects future writes. Existing data must remain readable while being rewritten. Separately, a leaked join token must stop authenticating after rotation.

## 36-distribution · Package, install, run under systemd, verify and uninstall


```mermaid
flowchart LR
    Build --> Archive
    Images --> Archive
    Archive --> Install
    Install --> Systemd --> Cluster
    Cluster --> Verify --> Uninstall
```

A runnable distribution must keep tools, cached images, state and service lifetime consistent across restarts.

## Trace a worker from startup to a running Pod

The server may answer supervisor requests while its API starts. The lab waits for readiness before joining workers. This sequence omits the scheduler binding and Flannel lease exchange to isolate the worker's path.

```mermaid
sequenceDiagram
    participant CLI
    participant Supervisor
    participant API
    participant Agent
    participant Kubelet
    participant Runtime
    CLI->>Supervisor: StartServer
    Supervisor->>API: APIServer
    API-->>Supervisor: /readyz
    Agent->>Supervisor: /v1-k3s/register
    Supervisor-->>Agent: Registration
    Agent->>Runtime: containerd
    Agent->>Kubelet: kubelet
    Kubelet->>API: Node
    API-->>Kubelet: Pod
    Kubelet->>Runtime: RunPodSandbox
    Runtime-->>Kubelet: PodIP
    Kubelet->>API: PodStatus
```

### Who stops each goroutine?

| Owner | Lifetime and stop condition |
| --- | --- |
| main | SIGINT or SIGTERM cancels the command context. |
| server.StartServer | Owns the HTTP serving goroutine. A serving error cancels supervision. On shutdown it drains HTTP for up to three seconds and reads the completion channel. |
| executor.Supervise | Starts one worker per dependency, waits for its readiness signal and cancels siblings on an early exit. The wait group joins the workers. |
| executor.Process | Waits for the child in a goroutine. Cancellation sends SIGTERM with a bounded wait. |
| embed.Embedded | Runs Kubernetes Cobra commands in the server process. A cancellation gives the command five seconds. Some workers live until process exit. In multi-server mode the upstream scheduler can exit the process when relinquishing leadership. |
| agent.Run and tunnel.Run | An error group cancels the node and reverse dialer together. Closing the identity HTTP server ends its serving goroutine. |
| cluster.Open and etcd.Start | The Kine store stops gRPC, cancels backend work and waits for its workers. The embedded member closes after the control plane. External etcd is a separate unit. |
| deploy.Run, netpol.Run and cloudprovider.Run | Supervision owns the periodic loops. Each checks cancellation and stops its ticker. The policy loop removes its own nftables table on ordinary shutdown. |
