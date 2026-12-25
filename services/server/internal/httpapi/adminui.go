package httpapi

import (
	"bytes"
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

// UI admin (SvelteKit static) disalin ke adminui/dist oleh scripts/build-admin.sh
// sebelum binary Go dibangun. Placeholder.txt menjaga direktori ini tetap ada di repo.
//
//go:embed all:adminui/dist
var adminUIFS embed.FS

func (s *Server) adminUI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "metode tidak didukung", http.StatusMethodNotAllowed)
		return
	}
	sub, err := fs.Sub(adminUIFS, "adminui/dist")
	if err != nil {
		http.Error(w, "UI admin belum dibangun", http.StatusServiceUnavailable)
		return
	}

	name := strings.TrimPrefix(r.URL.Path, "/admin")
	name = strings.TrimPrefix(name, "/")
	if name == "" {
		name = "spa.html"
	}
	name = strings.TrimPrefix(path.Clean("/"+name), "/")
	if name == "." || name == "" {
		name = "spa.html"
	}
	if !fs.ValidPath(name) {
		http.NotFound(w, r)
		return
	}

	data, readErr := fs.ReadFile(sub, name)
	if readErr != nil {
		// Rute SPA tanpa ekstensi memakai shell; aset yang hilang tetap 404.
		if path.Ext(name) != "" || strings.HasPrefix(name, "_app/") {
			http.NotFound(w, r)
			return
		}
		data, readErr = fs.ReadFile(sub, "spa.html")
		if readErr != nil {
			http.Error(w, "UI admin belum dibangun", http.StatusServiceUnavailable)
			return
		}
		name = "spa.html"
	}

	if strings.HasPrefix(name, "_app/immutable/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	w.Header().Set("Content-Type", contentTypeFor(name))
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}

func contentTypeFor(name string) string {
	switch path.Ext(name) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".woff2":
		return "font/woff2"
	case ".woff":
		return "font/woff"
	case ".png":
		return "image/png"
	case ".ico":
		return "image/x-icon"
	}
	if ct := mime.TypeByExtension(path.Ext(name)); ct != "" {
		return ct
	}
	return "application/octet-stream"
}
