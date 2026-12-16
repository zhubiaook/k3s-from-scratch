package operations

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRotateKeys(t *testing.T) {
	dir := t.TempDir()
	var first string
	for i := range 2 {
		if err := rotateKeys(dir); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "encryption.json")
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var cfg configuration
		if err := json.Unmarshal(b, &cfg); err != nil {
			t.Fatal(err)
		}
		keys := cfg.Resources[0].Providers[0].AES.Keys
		if len(keys) != i+1 || len(keys[0].Secret) != 32 {
			t.Fatal("unexpected key count or size")
		}
		if i == 1 && (keys[0].Name == first || keys[1].Name != first) {
			t.Fatal("incorrect read key order")
		}
		first = keys[0].Name
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm()&0077 != 0 {
			t.Fatal("unsafe permissions")
		}
	}
}
