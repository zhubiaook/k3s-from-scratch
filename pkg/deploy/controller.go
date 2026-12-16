package deploy

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"k3s-from-scratch/manifests"
	"k3s-from-scratch/pkg/daemons/control/deps"
)

func Stage(dir string) error {
	return fs.WalkDir(manifests.Files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := manifests.Files.ReadFile(name)
		if err != nil {
			return err
		}
		return deps.WriteFile(filepath.Join(dir, "manifests", name), data)
	})
}

func reconcile(ctx context.Context, dir string) error {
	path := filepath.Join(dir, "manifests")
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(path, e.Name()))
		if err != nil {
			return err
		}
		if err := Apply(ctx, dir, data); err != nil {
			return fmt.Errorf("%s: %w", e.Name(), err)
		}
	}
	return nil
}

func install(ctx context.Context, dir string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, filepath.Join(filepath.Dir(exe), "helm"), "upgrade", "--install", "course", filepath.Join(dir, "manifests", "chart"), "--namespace", "kube-system", "--kubeconfig", filepath.Join(dir, "admin.kubeconfig"), "--history-max", "3")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("install course chart: %w: %s", err, out)
	}
	return nil
}

// Run owns one synchronous reconciliation loop. Child tools inherit its context.
func Run(ctx context.Context, dir string, ready func()) error {
	if err := Stage(dir); err != nil {
		return err
	}
	if err := install(ctx, dir); err != nil {
		return err
	}
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		if err := reconcile(ctx, dir); err != nil {
			fmt.Fprintln(os.Stderr, "reconcile manifests:", err)
		} else if ready != nil {
			ready()
			ready = nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}
