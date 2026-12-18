package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1748"`) ||
		!strings.Contains(rec.Body.String(), `"porta":17480`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
}
func TestDemoAndPlan(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "river_class") {
		t.Fatalf("demo %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{"distance_km":10,"boat":"canoe","river_class":2,"paddlers":2}`))
	handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "canoe") {
		t.Fatalf("plan %d %s", rec.Code, rec.Body.String())
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, marker := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"ara1748-lang", `"en":`, `"pt":`, `"es":`, "127.0.0.1:17480"} {
		if !strings.Contains(paginaHTML, marker) {
			t.Fatalf("page missing %s", marker)
		}
	}
	for _, key := range []string{`"title":`, `"subtitle":`, `"checklist":`, `"verdict_go":`, `"chk6":`} {
		if strings.Count(paginaHTML, key) != 3 {
			t.Fatalf("key %s count %d, want 3 (en/pt/es)", key, strings.Count(paginaHTML, key))
		}
	}
}
func TestReadmesExistAndLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("missing %s", f)
		}
		s := string(data)
		if !strings.Contains(s, "README.pt-BR.md") || !strings.Contains(s, "README.es.md") ||
			!strings.Contains(s, "assets/demo.gif") {
			t.Fatalf("%s links/demo", f)
		}
	}
}
var _ = http.MethodGet
