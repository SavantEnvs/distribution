// Package fuzz fuzzes the htpasswd access controller: file parsing + Basic auth check.
package fuzz

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/distribution/distribution/v3/registry/auth"
	_ "github.com/distribution/distribution/v3/registry/auth/htpasswd"
)

var (
	ac   auth.AccessController
	path string
)

func init() {
	dir, err := os.MkdirTemp("", "htp")
	if err != nil {
		panic(err)
	}
	path = filepath.Join(dir, "htpasswd")
	ac, err = auth.GetAccessController("htpasswd", map[string]any{"realm": "fuzz", "path": path})
	if err != nil {
		panic(err)
	}
}

// Fuzz: the input is the htpasswd file; authenticate user "user"/"password" against it.
func Fuzz(data []byte) int {
	if err := os.WriteFile(path, data, 0o600); err != nil {
		panic(err)
	}
	req, _ := http.NewRequest(http.MethodGet, "http://registry.example/v2/", nil)
	req.SetBasicAuth("user", "password")
	if _, err := ac.Authorized(req); err != nil {
		return 0
	}
	return 1
}
