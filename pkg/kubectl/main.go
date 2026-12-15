package kubectl

import (
	"os"
	"path/filepath"
	"syscall"

	"github.com/urfave/cli/v2"
)

func Run(c *cli.Context) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	path := filepath.Join(filepath.Dir(exe), "kubectl")
	env := os.Environ()
	if os.Getenv("KUBECONFIG") == "" {
		dir := os.Getenv("K3S_DATA_DIR")
		if dir == "" {
			dir = ".local/k3s"
		}
		env = append(env, "KUBECONFIG="+filepath.Join(dir, "admin.kubeconfig"))
	}
	return syscall.Exec(path, append([]string{"kubectl"}, c.Args().Slice()...), env)
}
