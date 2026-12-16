// Package operations provides offline rotations and online Secret migration.
package operations

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/urfave/cli/v2"
	client "go.etcd.io/etcd/client/v3"
	meta "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"k3s-from-scratch/pkg/configfilearg"
	"k3s-from-scratch/pkg/daemons/control/deps"
	"k3s-from-scratch/pkg/etcd"
	"k3s-from-scratch/pkg/server"
)

type key struct {
	Name   string `json:"name"`
	Secret []byte `json:"secret"`
}
type provider struct {
	AES *struct {
		Keys []key `json:"keys"`
	} `json:"aescbc,omitempty"`
	Identity *struct{} `json:"identity,omitempty"`
}
type resource struct {
	Resources []string   `json:"resources"`
	Providers []provider `json:"providers"`
}
type configuration struct {
	Version   string     `json:"apiVersion"`
	Kind      string     `json:"kind"`
	Resources []resource `json:"resources"`
}

func rotateKeys(dir string) error {
	path := filepath.Join(dir, "encryption.json")
	var cfg configuration
	data, err := os.ReadFile(path)
	switch {
	case os.IsNotExist(err):
		cfg = configuration{"apiserver.config.k8s.io/v1", "EncryptionConfiguration", []resource{{[]string{"secrets"}, []provider{{AES: &struct {
			Keys []key `json:"keys"`
		}{}}, {Identity: &struct{}{}}}}}}
	case err != nil:
		return err
	default:
		if err := json.Unmarshal(data, &cfg); err != nil {
			return err
		}
		if len(cfg.Resources) != 1 || len(cfg.Resources[0].Providers) != 2 || cfg.Resources[0].Providers[0].AES == nil {
			return fmt.Errorf("unexpected encryption configuration")
		}
	}
	aes := cfg.Resources[0].Providers[0].AES
	next := key{"key-" + rand.Text(), make([]byte, 32)}
	rand.Read(next.Secret)
	aes.Keys = append([]key{next}, aes.Keys...)
	data, err = json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return deps.WriteFile(path, data)
}

func rewrite(ctx context.Context, dir string) error {
	cfg, err := clientcmd.BuildConfigFromFlags("", filepath.Join(dir, "admin.kubeconfig"))
	if err != nil {
		return err
	}
	c, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return err
	}
	secrets, err := c.CoreV1().Secrets("").List(ctx, meta.ListOptions{})
	if err != nil {
		return err
	}
	for i := range secrets.Items {
		s := &secrets.Items[i]
		if s.Annotations == nil {
			s.Annotations = map[string]string{}
		}
		s.Annotations["course.k3s.io/rewrite"] = time.Now().UTC().Format(time.RFC3339Nano)
		if _, err := c.CoreV1().Secrets(s.Namespace).Update(ctx, s, meta.UpdateOptions{}); err != nil {
			return fmt.Errorf("rewrite %s/%s: %w", s.Namespace, s.Name, err)
		}
	}
	return nil
}

func check(ctx context.Context, dir, ip, object string) error {
	cfg, err := etcd.Client(dir, ip)
	if err != nil {
		return err
	}
	c, err := client.New(cfg)
	if err != nil {
		return err
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	response, err := c.Get(ctx, "/registry/secrets/"+object)
	if err != nil {
		return err
	}
	if len(response.Kvs) != 1 || !bytes.HasPrefix(response.Kvs[0].Value, []byte("k8s:enc:aescbc:v1:")) {
		return fmt.Errorf("missing or unencrypted Secret")
	}
	fmt.Println("encrypted=aescbc")
	return nil
}

func Command() *cli.Command {
	return &cli.Command{Name: "operations", Usage: "Rotate offline or migrate online / 离线轮换或在线迁移", ArgsUsage: "certificate|token|rotate-key|rewrite|check [namespace/name]", Flags: []cli.Flag{
		&cli.StringFlag{Name: "data-dir", Value: ".local/k3s", Usage: "Data directory / 数据目录"},
		&cli.StringFlag{Name: "node-name", Value: "local", Usage: "Member name / 成员名"},
		&cli.StringFlag{Name: "node-ip", Value: "127.0.0.1", Usage: "Member IP / 成员地址"},
	}, Action: func(c *cli.Context) error {
		dir, ip := c.String("data-dir"), c.String("node-ip")
		if _, err := os.Stat(filepath.Join(dir, "bootstrap.json")); err != nil {
			return err
		}
		switch c.Args().First() {
		case "certificate":
			return server.Prepare(configfilearg.Config{DataDir: dir, NodeName: c.String("node-name"), NodeIP: ip})
		case "token":
			return deps.WriteFile(filepath.Join(dir, "token"), []byte(rand.Text()+"\n"))
		case "rotate-key":
			return rotateKeys(dir)
		case "rewrite":
			return rewrite(c.Context, dir)
		case "check":
			return check(c.Context, dir, ip, c.Args().Get(1))
		default:
			return fmt.Errorf("unknown operation / 未知操作")
		}
	}}
}
