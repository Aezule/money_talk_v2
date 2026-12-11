package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	setupRouter(nil, nil).ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("%s : attendu 200, reçu %d", path, w.Code)
	}
	return w
}

func TestDocs_OpenAPISpec(t *testing.T) {
	w := get(t, "/openapi.yaml")
	if !strings.HasPrefix(w.Body.String(), "openapi: 3") {
		t.Fatalf("contrat OpenAPI inattendu : %.40q", w.Body.String())
	}
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/yaml") {
		t.Fatalf("Content-Type inattendu : %q", w.Header().Get("Content-Type"))
	}
}

func TestDocs_SwaggerUI(t *testing.T) {
	w := get(t, "/docs")
	body := w.Body.String()
	for _, want := range []string{"swagger-ui-bundle.js", "integrity=\"sha384-", "/docs/init.js"} {
		if !strings.Contains(body, want) {
			t.Errorf("page /docs : %q absent", want)
		}
	}
	if csp := w.Header().Get("Content-Security-Policy"); csp != docsCSP {
		t.Fatalf("CSP de /docs inattendue : %q", csp)
	}
	if strings.Contains(body, "<script>") {
		t.Fatal("la page /docs ne doit contenir aucun script inline")
	}
}

func TestDocs_InitScript(t *testing.T) {
	w := get(t, "/docs/init.js")
	if !strings.Contains(w.Body.String(), "url: '/openapi.yaml'") {
		t.Fatalf("init.js ne pointe pas vers le contrat : %s", w.Body.String())
	}
}
