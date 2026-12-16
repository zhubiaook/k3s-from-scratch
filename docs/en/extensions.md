# Further architecture topics

These upstream topics are reading material outside the required stage checks.

## Rootless

A user namespace changes UID mapping and mount ownership. Port forwarding must cross its network boundary. Our kubelet and host networking lab run as root.

[pkg/rootless/rootless.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/rootless/rootless.go)

## Windows agents

Windows uses its own runtime paths, sockets and network configuration. Our Linux cgroups, CNI bridge and systemd setup cannot be reused directly.

[pkg/agent/containerd/config_windows.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/containerd/config_windows.go)

## Spegel

Peer discovery and a registry mirror allow nodes to exchange layers. Here every node imports archives from its lab cache before kubelet starts.

[pkg/spegel/registry.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/spegel/registry.go)

## VPN

The VPN selects a reachable node address before overlay setup. The lab uses a private bridge for the underlay and VXLAN for the overlay.

[pkg/vpn/vpn.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/vpn/vpn.go)

## S3 snapshots

An object-store client adds credentials, upload, retrieval and retention after local snapshot creation. Keep a separate protected copy of keys needed for recovery.

[pkg/etcd/s3/s3.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/etcd/s3/s3.go)

## GPUs and runtimes

Runtime discovery populates containerd handlers. RuntimeClass selects a handler for a Pod. Device allocation additionally needs a device plugin or equivalent driver. The course uses runc.

[pkg/agent/containerd/runtimes.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/containerd/runtimes.go)

## Offline installation

Image import precedes Pod creation. The package includes binaries and image archives prepared on a connected system. Initial setup still requires Ubuntu packages and Helm, and a fully disconnected installation remains unverified.

[pkg/agent/containerd/containerd.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/containerd/containerd.go)

## Other CNI backends

Replacing Flannel requires matching allocation, routes, MTU, policy and host-port capabilities to the selected plugin. Disable competing writers to the CNI configuration directory.

[pkg/agent/flannel/setup.go](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/pkg/agent/flannel/setup.go)

## Gateway API

CRDs introduce GatewayClass, Gateway and routes. A compatible controller must reconcile listeners and attach routes. This course uses the Kubernetes Ingress provider in Traefik.

[manifests/gateway-api-crd.yaml](https://github.com/k3s-io/k3s/blob/e9ea7119a4f59ea0f01c66b2952abe376b10dd18/manifests/gateway-api-crd.yaml)
