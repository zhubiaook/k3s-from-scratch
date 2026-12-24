# exercise-05

## 01 · Startup sequence

```text
server.Run()
│
├── server.PrepareServer()
│   ├── control.Prepare()
│   │   ├── [Mock] Cluster.Bootstrap()       Reconcile cluster bootstrap data
│   │   ├── [Mock] deps.GenServerDeps()      Generate or reuse certificates, keys, and kubeconfigs
│   │   └── [Mock] Cluster.ListenAndServe()  Register database routes and start the Supervisor
│   └── Runtime.Handler = handlers.NewHandler()
│
├── agent.Run()
│   ├── config.Get()                         Fetch configuration and certificates, then write kubeconfigs
│   ├── executor.Bootstrap()                 Store nodeConfig and start the API readiness probe
│   ├── go startCRI()                        Launch containerd as a child process
│   └── setupTunnelAndRunAgent()
│       └── agent.Agent()
│           ├── go … → startKubelet()
│           └── go … → startKubeProxy()
│
├── server.StartServer()
│   └── control.Server()
│       ├── Cluster.Start()                  Start embedded etcd
│       ├── go waitForAPIServerHandlers()    Receive the authenticator and HTTP handler
│       ├── apiServer()                      Launch kube-apiserver
│       ├── scheduler()                      Launch kube-scheduler
│       ├── controllerManager()              Launch kube-controller-manager
│       └── cloudControllerManager()         Launch the cloud controller manager
│
└── defer                                    Normal shutdown
    ├── <-ctx.Done()                         Wait for cancellation
    └── wg.Wait()                            Wait for tracked tasks to finish
```

Exercise-05 mock sequence

```
server.Run()
│
├── server.PrepareServer(&server.Config)
│   ├── Mock cluster.Bootstrap()      # bootstrap cluster data (reconcile shared cluster credentials, certificates, configuration)
│   ├── Mock deps.GenServerDeps()     # generate or reuses credentials, certificates, signing keys, kubeconfig-files 
│   └── Mock config.ControlConfig.cluster.ListenAndServe() # registe db-router and start supervisor server
│
├── agent.Run()
│   ├── GetNodeConfig() # get nodeConfig: GET https://<supervisor>/v1-k3s/config --> kubeconfig
│   ├── executor.Bootstrap(nodeConfig)  # none --> create rediness channel, store node-config, probe APIServerReadyChan, configures Flannel and CNI --> none
│   ├── executor.Containerd(nodeConfig) # none --> start containerd as a child process --> close(criReady) 
│   ├── executor.Kubelet(nodeConfig)    # executor.CRIReadyChan, e.APIServerReadyChan() --> start kubelet in a Goroutine --> nodeReady
│   └── executor.KubeProxy(nodeConfig)  # e.APIServerReadyChan() --> start kubeproxy in a Goroutine --> none
│
├── server.StartServer()
│   ├── executor.ETCD()      # none --> start embedded etcd server in Goroutine --> close(etcdReady)
│   ├── executor.APIServer() # e.ETCDReadyChan() --> start kube-apiserver in Goroutine --> close(APIServerReadyChan) 
│   ├── executor.Scheduler() # e.APIServerReadyChan(), nodeReady --> start kube-scheduler in Groutine --> none
│   └── executor.ControllerManager() # e.APIServerReadhChan() --> start kube-controller-manager in Groutine --> none
│
└── WaitForShutdown()
```

## 02 · Startup dependencies

Each component waits for all incoming conditions.

```mermaid
flowchart TD
    E[etcd] -->|etcdReady| A[kube-apiserver]
    A -->|/readyz succeeds| R([apiServerReady])
    C[containerd] -->|criReady| K[kubelet]
    R --> K
    R --> M[kube-controller-manager]
    R -->|RBAC ready| CCM[Cloud controller]
    R -->|nodeReady| S[kube-scheduler]
    R --> P[kube-proxy]
    H[Supervisor ready] -->|proxy enabled| P
```

With the embedded CCM enabled, [nodeReady](../pkg/daemons/control/server.go#L180) requires at least one node without the cloud provider’s `uninitialized` taint.

## 03 · From configuration to API readiness

```mermaid
sequenceDiagram
    participant A as Agent
    participant S as Supervisor
    participant K as kube-apiserver
    A->>S: GET /v1-k3s/config
    S-->>A: Cluster configuration
    A->>A: Fetch certificates and write kubeconfigs
    opt Probe runs before handler installation
        A->>S: GET /readyz
        S-->>A: 503 Service Unavailable
    end
    K-->>S: StartupConfig (handler and authenticator)
    loop Every 2 seconds until ready
        A->>S: GET /readyz
        S->>K: Dispatch request
        K-->>S: Readiness status
        S-->>A: Readiness status
    end
    A->>A: close(apiServerReady)
```

The [API probe](../pkg/util/api.go#L79) uses `k3scontroller.kubeconfig` and times out after 15 minutes. The [kube-proxy check](../pkg/agent/config/config.go#L81) uses the Supervisor’s separate `/v1-k3s/readyz` endpoint.

## 03 . Local load balancer 

```mermaid
flowchart LR
    subgraph Agent["Agent Node"]
        K[kubelet]
        P[kube-proxy]
        C[K3s Controller]
        LB["Local Load Balancer<br/>127.0.0.1:6444"]

        K --> LB
        P --> LB
        C --> LB
    end

    subgraph Servers["Server Nodes"]
        S1["Server 1<br/>192.168.1.101:6443"]
        S2["Server 2<br/>192.168.1.102:6443"]
        S3["Server 3<br/>192.168.1.103:6443"]
    end

    LB --> S1
    LB --> S2
    LB --> S3
```

---

**Source links** · [Server entry point](../pkg/cli/server/server.go#L606) · [Supervisor](../pkg/server/server.go#L54) · [Agent](../pkg/agent/run.go#L56) · [Node components](../pkg/daemons/agent/agent.go#L35) · [Control plane](../pkg/daemons/control/server.go#L69) · [Embedded executor](../pkg/executor/embed/embed.go#L137)
