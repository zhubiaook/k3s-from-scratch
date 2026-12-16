package cloudprovider

import (
	core "k8s.io/api/core/v1"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"testing"
)

func TestServicePorts(t *testing.T) {
	s := &core.Service{ObjectMeta: meta.ObjectMeta{UID: "test", Name: "web", Namespace: "lab"}, Spec: core.ServiceSpec{ClusterIP: "10.43.1.3", Ports: []core.ServicePort{{Port: 8080, Protocol: core.ProtocolTCP}, {Port: 53, Protocol: core.ProtocolUDP}}}}
	ds := desired(s)
	if ds.Namespace != "lab" || !meta.IsControlledBy(ds, s) {
		t.Fatal("missing ownership")
	}
	containers := ds.Spec.Template.Spec.Containers
	if len(containers) != 2 || containers[0].Ports[0].HostPort != 8080 || containers[1].Ports[0].Protocol != "UDP" || containers[1].Env[4].Value != s.Spec.ClusterIP {
		t.Fatal("incorrect forwarding")
	}
}
