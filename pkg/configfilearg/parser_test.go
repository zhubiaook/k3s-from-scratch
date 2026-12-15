package configfilearg_test

import (
	"bytes"
	"k3s-from-scratch/pkg/cli/cmds"
	"k3s-from-scratch/pkg/cli/server"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrecedence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("K3S_NODE_NAME", "env")
	for _, tc := range []struct{ file, flag, want string }{
		{"node-name: file", "cli", "cli"},
		{"node-name: file", "", "env"},
		{"node-typo: file", "", ""},
		{"node-name: file\nnode-name: two", "", ""},
	} {
		if err := os.WriteFile(path, []byte(tc.file), 0600); err != nil {
			t.Fatal(err)
		}
		app := cmds.NewApp(server.Run, nil)
		var out bytes.Buffer
		app.Writer = &out
		args := []string{"k3s", "server", "--print-config", "--config", path}
		if tc.flag != "" {
			args = append(args, "--node-name", tc.flag)
		}
		err := app.Run(args)
		if tc.want == "" {
			if err == nil {
				t.Fatal("accepted invalid YAML")
			}
			continue
		}
		if err != nil || !strings.Contains(out.String(), "node-name="+tc.want) {
			t.Fatalf("%s: %v", out.String(), err)
		}
	}
}
