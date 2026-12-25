package httpapi

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminUIEmbedRoutes(t *testing.T) {
	sub, err := fs.Sub(adminUIFS, "adminui/dist")
	if err != nil {
		t.Fatalf("sub embed: %v", err)
	}
	if _, err := fs.Stat(sub, "spa.html"); err != nil {
		t.Skip("UI admin belum dibangun; jalankan scripts/build-admin.sh lebih dulu")
	}

	s := &Server{mux: http.NewServeMux()}
	s.routes()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	s.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/admin" {
		t.Fatalf("root: status %d location %q, ingin 302 ke /admin", rec.Code, rec.Header().Get("Location"))
	}

	for _, path := range []string{"/admin", "/admin/", "/admin/login", "/admin/users", "/admin/catalog"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		s.mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d, ingin 200", path, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
			t.Fatalf("%s: content-type %q, ingin HTML", path, ct)
		}
		if !strings.Contains(rec.Body.String(), "<!doctype html>") {
			t.Fatalf("%s: body bukan shell SPA", path)
		}
	}

	var asset string
	err = fs.WalkDir(sub, "_app/immutable", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".js") && asset == "" {
			asset = p
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk asset: %v", err)
	}
	if asset == "" {
		t.Fatal("aset JS immutable tidak ditemukan di embed")
	}

	req = httptest.NewRequest(http.MethodGet, "/admin/"+asset, nil)
	rec = httptest.NewRecorder()
	s.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("aset %s: status %d", asset, rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Fatalf("aset immutable: Cache-Control %q", cc)
	}

	req = httptest.NewRequest(http.MethodGet, "/admin/_app/immutable/tidak-ada.js", nil)
	rec = httptest.NewRecorder()
	s.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("aset hilang: status %d, ingin 404", rec.Code)
	}
}
