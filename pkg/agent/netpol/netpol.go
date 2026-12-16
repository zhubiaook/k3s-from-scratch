// Package netpol compiles IPv4 Pod policies into one atomic nftables batch.
package netpol

import (
	"fmt"
	"net/netip"
	"strings"

	core "k8s.io/api/core/v1"
	netv1 "k8s.io/api/networking/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func matches(sel *meta.LabelSelector, set map[string]string) bool {
	if sel == nil {
		return true
	}
	s, err := meta.LabelSelectorAsSelector(sel)
	return err == nil && s.Matches(labels.Set(set))
}

type Inventory struct {
	Pods       []core.Pod
	Namespaces map[string]map[string]string
	Policies   []netv1.NetworkPolicy
}

func address(p *core.Pod) string {
	ip, err := netip.ParseAddr(p.Status.PodIP)
	if err != nil || !ip.Is4() || p.Spec.HostNetwork || p.Status.Phase == core.PodSucceeded || p.Status.Phase == core.PodFailed {
		return ""
	}
	return ip.String()
}

func (inv Inventory) peers(ns, field string, peers []netv1.NetworkPolicyPeer) []string {
	if len(peers) == 0 {
		return []string{""}
	}
	var result []string
	for _, peer := range peers {
		if block := peer.IPBlock; block != nil {
			prefix, err := netip.ParsePrefix(block.CIDR)
			if err != nil || !prefix.Addr().Is4() {
				continue
			}
			rule := field + " " + prefix.String()
			for _, except := range block.Except {
				if sub, err := netip.ParsePrefix(except); err == nil && sub.Addr().Is4() {
					rule += " " + field + " != " + sub.String()
				}
			}
			result = append(result, rule)
			continue
		}
		for i := range inv.Pods {
			p := &inv.Pods[i]
			if peer.NamespaceSelector == nil && ns != p.Namespace {
				continue
			}
			if ip := address(p); ip != "" && matches(peer.NamespaceSelector, inv.Namespaces[p.Namespace]) && matches(peer.PodSelector, p.Labels) {
				result = append(result, field+" "+ip)
			}
		}
	}
	return result
}

func ports(list []netv1.NetworkPolicyPort) []string {
	if len(list) == 0 {
		return []string{""}
	}
	var result []string
	for _, p := range list {
		proto := "tcp"
		if p.Protocol != nil {
			proto = strings.ToLower(string(*p.Protocol))
		}
		if proto != "tcp" && proto != "udp" && proto != "sctp" {
			continue
		}
		if p.Port == nil {
			result = append(result, "meta l4proto "+proto)
			continue
		}
		if p.Port.Type != intstr.Int {
			continue
		}
		rule := fmt.Sprintf("%s dport %d", proto, p.Port.IntVal)
		if p.EndPort != nil {
			rule += fmt.Sprintf("-%d", *p.EndPort)
		}
		result = append(result, rule)
	}
	return result
}

// Separate base chains ensure an ingress allowance cannot bypass egress.
func (inv Inventory) Batch() string {
	var b strings.Builder
	b.WriteString("add table ip course_policy\ndelete table ip course_policy\ntable ip course_policy {\n")
	for _, ingress := range []bool{true, false} {
		name, local, remote := "egress", "ip saddr", "ip daddr"
		if ingress {
			name, local, remote = "ingress", remote, local
		}
		fmt.Fprintf(&b, " chain %s {\n  type filter hook forward priority -5; policy accept;\n  ct state established,related accept\n", name)
		for i := range inv.Pods {
			pod := &inv.Pods[i]
			ip := address(pod)
			if ip == "" {
				continue
			}
			isolated := false
			allow := func(peers []netv1.NetworkPolicyPeer, ps []netv1.NetworkPolicyPort) {
				for _, peer := range inv.peers(pod.Namespace, remote, peers) {
					for _, port := range ports(ps) {
						fmt.Fprintf(&b, "  %s %s %s %s accept\n", local, ip, peer, port)
					}
				}
			}
			for _, policy := range inv.Policies {
				spec := policy.Spec
				if policy.Namespace != pod.Namespace || !matches(&spec.PodSelector, pod.Labels) {
					continue
				}
				for _, kind := range spec.PolicyTypes {
					switch {
					case ingress && kind == netv1.PolicyTypeIngress:
						isolated = true
						for _, rule := range spec.Ingress {
							allow(rule.From, rule.Ports)
						}
					case !ingress && kind == netv1.PolicyTypeEgress:
						isolated = true
						for _, rule := range spec.Egress {
							allow(rule.To, rule.Ports)
						}
					}
				}
			}
			if isolated {
				fmt.Fprintf(&b, "  %s %s counter drop\n", local, ip)
			}
		}
		b.WriteString(" }\n")
	}
	return b.String() + "}\n"
}
