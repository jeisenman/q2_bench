// Package harnessapp serves the local Data Engineering interface preview.
package harnessapp

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"strings"

	deplugin "github.com/jeisenman/q2_bench/plugins/data-engineering"
)

//go:embed web
var assets embed.FS

// Plugin identifies the declarative preview bundle.
type Plugin struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Status describes the preview's execution limits.
type Status struct {
	Mode           string `json:"mode"`
	Plugin         Plugin `json:"plugin"`
	RealSecrets    bool   `json:"realSecrets"`
	RealExecution  bool   `json:"realExecution"`
	FactoryEnabled bool   `json:"factoryEnabled"`
}

// Handler returns a read-only preview using embedded assets and fixed status.
// It never reads local configuration or invokes external services.
func Handler() http.Handler {
	web, err := fs.Sub(assets, "web")
	if err != nil {
		panic("embedded preview assets are missing")
	}
	files := http.FileServer(http.FS(web))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Only GET and HEAD are supported", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path == "/api/status" {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodHead {
				return
			}
			_ = json.NewEncoder(w).Encode(Status{
				Mode: "mock", Plugin: Plugin{Name: "Data Engineering", Version: "0.1.0-preview"},
			})
			return
		}
		if r.URL.Path == "/api/plugin" {
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(deplugin.Manifest()))
			}
			return
		}
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		assetPath := r.URL.Path
		if assetPath == "/" || assetPath == "/harness.html" {
			assetPath = "/index.html"
		}
		// Reject ambiguous paths and directory listings before the file server.
		if path.Clean(assetPath) != assetPath || strings.Contains(assetPath, "\\") {
			http.NotFound(w, r)
			return
		}
		for _, segment := range strings.Split(assetPath, "/") {
			if strings.HasPrefix(segment, ".") {
				http.NotFound(w, r)
				return
			}
		}
		file, err := fs.Stat(web, strings.TrimPrefix(assetPath, "/"))
		if err != nil || file.IsDir() {
			http.NotFound(w, r)
			return
		}
		// FileServer redirects /index.html. Serve the alias as the directory root.
		clone := r.Clone(r.Context())
		clone.URL.Path = assetPath
		if assetPath == "/index.html" {
			clone.URL.Path = "/"
		}
		files.ServeHTTP(w, clone)
	})
}
