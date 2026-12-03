package api

import (
	"bytes"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

const (
	assets    = "assets/"
	immutable = "public, max-age=31536000, immutable"
)

var reserved = []string{"/api", "/v1", scimPrefix, prefix, "/healthz"}

func files(directory string) http.Handler {
	if directory == "" {
		return http.HandlerFunc(missing)
	}
	root := os.DirFS(directory)
	server := http.FileServerFS(root)
	index, err := fs.ReadFile(root, "index.html")
	if err != nil {
		return http.HandlerFunc(missing)
	}
	modified := time.Now()
	if info, err := fs.Stat(root, "index.html"); err == nil {
		modified = info.ModTime()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead || endpoint(r.URL.Path) {
			missing(w, r)
			return
		}
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name != "" && name != "index.html" {
			if info, err := fs.Stat(root, name); err == nil && info.Mode().IsRegular() {
				if strings.HasPrefix(name, assets) {
					w.Header().Set("Cache-Control", immutable)
				}
				server.ServeHTTP(w, r)
				return
			}
			if strings.HasPrefix(name, assets) {
				missing(w, r)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, "index.html", modified, bytes.NewReader(index))
	})
}

func endpoint(target string) bool {
	for _, root := range reserved {
		if target == root || strings.HasPrefix(target, root+"/") {
			return true
		}
	}
	return false
}
