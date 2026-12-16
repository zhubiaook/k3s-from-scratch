package netpol

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func snapshot(ctx context.Context, c *kubernetes.Clientset) (Inventory, error) {
	inv := Inventory{Namespaces: map[string]map[string]string{}}
	policies, err := c.NetworkingV1().NetworkPolicies("").List(ctx, meta.ListOptions{})
	if err != nil || len(policies.Items) == 0 {
		return inv, err
	}
	inv.Policies = policies.Items
	pods, err := c.CoreV1().Pods("").List(ctx, meta.ListOptions{})
	if err != nil {
		return inv, err
	}
	inv.Pods = pods.Items
	namespaces, err := c.CoreV1().Namespaces().List(ctx, meta.ListOptions{})
	if err != nil {
		return inv, err
	}
	for _, ns := range namespaces.Items {
		inv.Namespaces[ns.Name] = ns.Labels
	}
	return inv, nil
}

// Run owns the course_policy table until its supervisor cancels the context.
func Run(ctx context.Context, config string, ready func()) error {
	cfg, err := clientcmd.BuildConfigFromFlags("", config)
	if err != nil {
		return err
	}
	cfg.Timeout = 5 * time.Second
	c, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return err
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	previous := ""
	defer func() {
		if previous != "" {
			_ = exec.Command("nft", "delete", "table", "ip", "course_policy").Run()
		}
	}()
	for {
		inv, err := snapshot(ctx, c)
		if err != nil && ctx.Err() == nil {
			return fmt.Errorf("list network policy resources: %w", err)
		}
		if ctx.Err() != nil {
			return nil
		}
		if next := inv.Batch(); next != previous {
			cmd := exec.CommandContext(ctx, "nft", "-f", "-")
			cmd.Stdin = strings.NewReader(next)
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("install policy: %w: %s", err, out)
			}
			if previous == "" {
				ready()
			}
			previous = next
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}
