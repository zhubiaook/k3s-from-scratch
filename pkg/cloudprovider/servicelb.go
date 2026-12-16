// Package cloudprovider implements a small Service load balancer controller.
package cloudprovider

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

const marker = "course.k3s.io/service-uid"

func desired(s *core.Service) *apps.DaemonSet {
	labels := map[string]string{marker: string(s.UID)}
	no := false
	grace := int64(1)
	d := &apps.DaemonSet{
		ObjectMeta: meta.ObjectMeta{Name: "svclb-" + string(s.UID), Namespace: s.Namespace, Labels: labels, OwnerReferences: []meta.OwnerReference{*meta.NewControllerRef(s, core.SchemeGroupVersion.WithKind("Service"))}},
		Spec:       apps.DaemonSetSpec{Selector: &meta.LabelSelector{MatchLabels: labels}, Template: core.PodTemplateSpec{ObjectMeta: meta.ObjectMeta{Labels: labels}, Spec: core.PodSpec{AutomountServiceAccountToken: &no, TerminationGracePeriodSeconds: &grace}}},
	}
	d.Spec.Template.Spec.SecurityContext = &core.PodSecurityContext{Sysctls: []core.Sysctl{{Name: "net.ipv4.ip_forward", Value: "1"}}}
	ranges := strings.Join(s.Spec.LoadBalancerSourceRanges, ",")
	if ranges == "" {
		ranges = "0.0.0.0/0"
	}
	for _, p := range s.Spec.Ports {
		port := strconv.Itoa(int(p.Port))
		container := core.Container{
			Name:  "lb-" + strings.ToLower(string(p.Protocol)) + "-" + port,
			Image: "docker.io/rancher/klipper-lb:v0.4.18", ImagePullPolicy: core.PullNever,
			Ports:           []core.ContainerPort{{ContainerPort: p.Port, HostPort: p.Port, Protocol: p.Protocol}},
			SecurityContext: &core.SecurityContext{Capabilities: &core.Capabilities{Add: []core.Capability{"NET_ADMIN"}}},
			Env: []core.EnvVar{
				{Name: "SRC_PORT", Value: port}, {Name: "SRC_RANGES", Value: ranges},
				{Name: "DEST_PROTO", Value: string(p.Protocol)}, {Name: "DEST_PORT", Value: port}, {Name: "DEST_IPS", Value: s.Spec.ClusterIP},
			},
		}
		d.Spec.Template.Spec.Containers = append(d.Spec.Template.Spec.Containers, container)
	}
	return d
}

func syncService(ctx context.Context, c *kubernetes.Clientset, s *core.Service) error {
	want := desired(s)
	sets := c.AppsV1().DaemonSets(s.Namespace)
	ds, err := sets.Get(ctx, want.Name, meta.GetOptions{})
	active := s.Spec.Type == core.ServiceTypeLoadBalancer && s.Spec.LoadBalancerClass == nil
	if apierrors.IsNotFound(err) {
		if !active {
			return nil
		}
		_, err = sets.Create(ctx, want, meta.CreateOptions{})
		return err
	}
	if err != nil {
		return err
	}
	if !meta.IsControlledBy(ds, s) {
		return fmt.Errorf("unexpected owner of %s", ds.Name)
	}
	if !active {
		return sets.Delete(ctx, ds.Name, meta.DeleteOptions{})
	}
	actual := ds.Spec.Template.Spec.Containers
	target := want.Spec.Template.Spec.Containers
	changed := len(actual) != len(target)
	if !changed {
		for i, t := range target {
			if !reflect.DeepEqual(actual[i].Env, t.Env) || actual[i].Image != t.Image {
				changed = true
				break
			}
		}
	}
	if changed {
		ds.Spec.Template = want.Spec.Template
		_, err = sets.Update(ctx, ds, meta.UpdateOptions{})
		return err
	}
	pods, err := c.CoreV1().Pods(s.Namespace).List(ctx, meta.ListOptions{LabelSelector: marker + "=" + string(s.UID)})
	if err != nil {
		return err
	}
	var ingress []core.LoadBalancerIngress
	for _, p := range pods.Items {
		if !meta.IsControlledBy(&p, ds) || p.DeletionTimestamp != nil || p.Status.HostIP == "" {
			continue
		}
		for _, cond := range p.Status.Conditions {
			if cond.Type == core.PodReady && cond.Status == core.ConditionTrue {
				ingress = append(ingress, core.LoadBalancerIngress{IP: p.Status.HostIP})
			}
		}
	}
	if !reflect.DeepEqual(s.Status.LoadBalancer.Ingress, ingress) {
		s.Status.LoadBalancer.Ingress = ingress
		_, err = c.CoreV1().Services(s.Namespace).UpdateStatus(ctx, s, meta.UpdateOptions{})
	}
	return err
}

// Run serializes writes and returns once its supervisor cancels the context.
func Run(ctx context.Context, path string, ready func()) error {
	config, err := clientcmd.BuildConfigFromFlags("", path)
	if err != nil {
		return err
	}
	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return err
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		list, err := client.CoreV1().Services("").List(ctx, meta.ListOptions{})
		if err != nil {
			return fmt.Errorf("list services: %w", err)
		}
		for i := range list.Items {
			if err := syncService(ctx, client, &list.Items[i]); err != nil && !apierrors.IsConflict(err) && !apierrors.IsNotFound(err) {
				return fmt.Errorf("sync service %s: %w", list.Items[i].Name, err)
			}
		}
		if ready != nil {
			ready()
			ready = nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
