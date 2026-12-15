package containerd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPaths(t *testing.T) {
	dir := t.TempDir()
	cmd, err := Command(dir)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "containerd.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Binary != "containerd" || !strings.Contains(string(raw), Socket(dir)) {
		t.Fatal(string(raw))
	}
}
