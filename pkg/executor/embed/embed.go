package embed

import (
	"context"
	"fmt"

	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/config"
)

type Embedded struct {
	apiServerReady chan struct{}
	etcdReady      chan struct{}
	criReady       chan struct{}
	nodeReady      chan struct{}
	nodeConfig     *config.Node
}

func New() *Embedded {
	return &Embedded{}
}

func (e *Embedded) Bootstrap(_ context.Context, cfg *config.Node) {
	e.nodeConfig = cfg
	e.apiServerReady = make(chan struct{})
	e.etcdReady = make(chan struct{})
	e.criReady = make(chan struct{})
	e.nodeReady = make(chan struct{})
}

func (e *Embedded) Containerd(ctx context.Context) {
	fmt.Println("start", "containerd")
	defer fmt.Println("end", "containerd")

	close(e.criReady)
	<-ctx.Done()
}

func (e *Embedded) Kubelet(ctx context.Context) {
	<-e.criReady
	<-e.apiServerReady

	fmt.Println("start", "kubelet")
	defer fmt.Println("end", "kubelet")

	close(e.nodeReady)
	<-ctx.Done()
}

func (e *Embedded) KubeProxy(ctx context.Context) {
	<-e.apiServerReady

	fmt.Println("start", "kubeProxy")
	defer fmt.Println("end", "kubeProxy")

	<-ctx.Done()
}

func (e *Embedded) ETCD(ctx context.Context) {
	fmt.Println("start", "etcd")
	defer fmt.Println("end", "etcd")

	close(e.etcdReady)
	<-ctx.Done()
}

func (e *Embedded) APIServer(ctx context.Context) {
	<-e.etcdReady

	fmt.Println("start", "kube-apiserver")
	defer fmt.Println("end", "kube-apiserver")

	close(e.apiServerReady)
	<-ctx.Done()
}

func (e *Embedded) Scheduler(ctx context.Context) {
	<-e.apiServerReady

	fmt.Println("start", "kube-scheduler")
	defer fmt.Println("end", "kube-scheduler")

	<-ctx.Done()
}

func (e *Embedded) ControllerManager(ctx context.Context) {
	<-e.apiServerReady

	fmt.Println("start", "kube-controller-manager")
	defer fmt.Println("end", "kube-controller-manager")

	<-ctx.Done()
}

func (e *Embedded) ETCDReadyChan() <-chan struct{} {
	return e.etcdReady
}

func (e *Embedded) APIServerReadyChan() <-chan struct{} {
	return e.apiServerReady
}

func (e *Embedded) NodeReadyChan() <-chan struct{} {
	return e.nodeReady
}

func (e *Embedded) CRIReadyChan() <-chan struct{} {
	return e.criReady
}
