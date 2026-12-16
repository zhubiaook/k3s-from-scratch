package netpol

import (
	"strings"
	"testing"

	core "k8s.io/api/core/v1"
	network "k8s.io/api/networking/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func TestIsolationAndUnion(t *testing.T) {
	p := core.Pod{ObjectMeta: meta.ObjectMeta{Namespace: "lab", Labels: map[string]string{"app": "server"}}, Status: core.PodStatus{PodIP: "10.42.1.2"}}
	other := p
	other.Namespace = "other"
	other.Status.PodIP = "10.42.1.3"
	deny := network.NetworkPolicy{ObjectMeta: meta.ObjectMeta{Namespace: "lab"}, Spec: network.NetworkPolicySpec{PolicyTypes: []network.PolicyType{"Ingress", "Egress"}}}
	allow := deny
	port := intstr.FromInt(80)
	allow.Spec.Ingress = []network.NetworkPolicyIngressRule{{From: []network.NetworkPolicyPeer{{PodSelector: &meta.LabelSelector{}}}, Ports: []network.NetworkPolicyPort{{Port: &port}}}}
	inv := Inventory{Pods: []core.Pod{p, other}, Policies: []network.NetworkPolicy{deny, allow}}
	batch := inv.Batch()
	accept := strings.Index(batch, "ip daddr 10.42.1.2 ip saddr 10.42.1.2 tcp dport 80 accept")
	if accept < 0 || accept > strings.Index(batch, "ip daddr 10.42.1.2 counter drop") || strings.Contains(batch, "10.42.1.3") || strings.Count(batch, "counter drop") != 2 {
		t.Fatal(batch)
	}
}
