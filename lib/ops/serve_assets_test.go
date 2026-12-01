package ops

import (
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"testing"
)

const chartVendorSHA256 = "3f288f4f26882c26b58931fb586a9b4f30370b5de38d69dc005b0bd05b08e113"

var cssCascadeFiles = []string{
	"tokens.css",
	"base.css",
	"components/topbar.css",
	"components/hero.css",
	"components/loop-band.css",
	"components/grass.css",
	"components/panels.css",
	"components/tabs.css",
	"components/graph.css",
	"components/settings.css",
}

func TestServeAssetsCascadeCSS(t *testing.T) {
	s := newServeTestServer(t, 7, 17510)
	h := s.Handler()

	for _, name := range cssCascadeFiles {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/assets/"+name, nil))
		if rec.Code != 200 {
			t.Fatalf("%s status = %d, want 200", name, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/css; charset=utf-8" {
			t.Fatalf("%s Content-Type = %q, want text/css; charset=utf-8", name, ct)
		}
		if name == "components/settings.css" {
			continue
		}
		if rec.Body.Len() == 0 {
			t.Fatalf("%s empty css body", name)
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/assets/tokens.css", nil))
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag header")
	}
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest("GET", "/assets/tokens.css", nil)
	req2.Header.Set("If-None-Match", etag)
	h.ServeHTTP(rec2, req2)
	if rec2.Code != 304 {
		t.Fatalf("If-None-Match status = %d, want 304", rec2.Code)
	}
}

func TestServeAssetsChartVendorIntegrity(t *testing.T) {
	s := newServeTestServer(t, 7, 17511)
	h := s.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/assets/chart.vendor.js", nil))
	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/javascript; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want text/javascript; charset=utf-8", ct)
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(rec.Body.Bytes()))
	if sum != chartVendorSHA256 {
		t.Fatalf("chart.vendor.js sha256 = %s, want %s — vendor file drifted", sum, chartVendorSHA256)
	}
}

func TestServeAssetsAppAndGraphJS(t *testing.T) {
	s := newServeTestServer(t, 7, 17512)
	h := s.Handler()

	for _, name := range []string{"app.js", "graph.svg.js"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/assets/"+name, nil))
		if rec.Code != 200 {
			t.Fatalf("%s status = %d, want 200", name, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/javascript; charset=utf-8" {
			t.Fatalf("%s Content-Type = %q, want text/javascript; charset=utf-8", name, ct)
		}
	}
}

func TestServeAssetsUnknown404(t *testing.T) {
	s := newServeTestServer(t, 7, 17513)
	h := s.Handler()

	for _, p := range []string{"/assets/missing.js", "/assets/", "/assets/../serve.go"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if rec.Code == 200 {
			t.Fatalf("%s status = 200, want non-200", p)
		}
		if rec.Code != 404 && rec.Code != 301 && rec.Code != 307 && rec.Code != 308 {
			t.Fatalf("%s status = %d, want 404 or mux normalize redirect", p, rec.Code)
		}
	}
}
