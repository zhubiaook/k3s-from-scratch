package clientaccess

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"k3s-from-scratch/pkg/daemons/control/deps"
)

func Secret(path, provided string) (string, error) {
	raw, err := os.ReadFile(path)
	if err == nil {
		value := strings.TrimSpace(string(raw))
		if value == "" || provided != "" && provided != value {
			return "", fmt.Errorf("invalid or conflicting secret at %s", path)
		}
		return value, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if provided == "" {
		provided = rand.Text()
	}
	if strings.ContainsAny(provided, " \r\n\t") {
		return "", fmt.Errorf("invalid whitespace in secret")
	}
	return provided, deps.WriteFile(path, []byte(provided+"\n"))
}

func Require(token string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
