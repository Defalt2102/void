//go:build embedweb
// +build embedweb

package kiteweb

import (
	"embed"
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// The docs from kite-docs, built with the base URL /docs/ and copied here
// before the service is built, like the Dockerfile does.
//
//go:embed all:docs
var docsFS embed.FS

// NewDocsHandler serves the docs under /docs/. Docusaurus writes pages as
// page.html, so a path is tried as it is, then with .html, then as a folder.
func NewDocsHandler() (http.Handler, error) {
	sub, err := fs.Sub(docsFS, "docs")
	if err != nil {
		return nil, err
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil, errors.New("docs not built")
	}
	notFound, _ := fs.ReadFile(sub, "404.html")
	files := http.FileServerFS(sub)

	return http.StripPrefix("/docs", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "" || name == "." {
			name = "index.html"
		}
		for _, candidate := range []string{name, name + ".html", path.Join(name, "index.html")} {
			if info, err := fs.Stat(sub, candidate); err == nil && !info.IsDir() {
				if strings.HasPrefix(candidate, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				r2 := r.Clone(r.Context())
				r2.URL.Path = "/" + candidate
				// The file server redirects /index.html to the folder.
				if path.Base(candidate) == "index.html" {
					r2.URL.Path = "/" + strings.TrimSuffix(candidate, "index.html")
				}
				files.ServeHTTP(w, r2)
				return
			}
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		w.Write(notFound)
	})), nil
}
