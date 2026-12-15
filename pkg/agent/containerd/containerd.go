package containerd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	cri "k8s.io/cri-api/pkg/apis/runtime/v1"

	"k3s-from-scratch/pkg/daemons/control/deps"
	"k3s-from-scratch/pkg/daemons/executor"
)

func Socket(dir string) string { return filepath.Join(dir, "run", "containerd.sock") }

func Command(dir string) (executor.Command, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return executor.Command{}, err
	}
	exe, err := os.Executable()
	if err != nil {
		return executor.Command{}, err
	}
	lab := filepath.Dir(filepath.Dir(exe))
	socket := Socket(root)
	config := filepath.Join(root, "containerd.toml")
	raw := fmt.Sprintf(`version = 3
root = %q
state = %q
[grpc]
  address = %q
[plugins."io.containerd.cri.v1.runtime".containerd.runtimes.runc]
  runtime_type = "io.containerd.runc.v2"
[plugins."io.containerd.cri.v1.runtime".containerd.runtimes.runc.options]
  SystemdCgroup = true
[plugins."io.containerd.cri.v1.runtime".cni]
  bin_dirs = [%q]
  conf_dir = %q
[plugins."io.containerd.cri.v1.images".pinned_images]
  sandbox = "registry.k8s.io/pause:3.10.1"
`, filepath.Join(root, "containerd"), filepath.Join(root, "run"), socket, filepath.Join(lab, "runtime/usr/lib/cni"), filepath.Join(root, "cni"))
	if err := deps.WriteFile(config, []byte(raw)); err != nil {
		return executor.Command{}, err
	}
	return executor.Command{Binary: "containerd", Args: []string{"--config", config}, Probe: func(ctx context.Context) error {
		if err := Version(ctx, socket); err != nil {
			return err
		}
		archives, err := filepath.Glob(filepath.Join(lab, "images", "*.tar"))
		if err != nil {
			return err
		}
		for _, archive := range archives {
			cmd := exec.CommandContext(ctx, filepath.Join(lab, "bin", "ctr"), "--address", socket, "--namespace", "k8s.io", "images", "import", "--no-unpack", archive)
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("import %s: %w: %s", archive, err, out)
			}
		}
		return nil
	}}, nil
}

func Version(ctx context.Context, socket string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	conn, err := grpc.NewClient("unix://"+socket, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	v, err := cri.NewRuntimeServiceClient(conn).Version(ctx, &cri.VersionRequest{Version: "v1"})
	if err != nil {
		return err
	}
	if v.RuntimeName != "containerd" || v.RuntimeApiVersion != "v1" {
		return fmt.Errorf("unexpected runtime %s/%s", v.RuntimeName, v.RuntimeApiVersion)
	}
	return nil
}
