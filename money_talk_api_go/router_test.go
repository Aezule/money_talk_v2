package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestServerPort_Default(t *testing.T) {
	t.Setenv("PORT", "")
	if got := serverPort(); got != defaultPort {
		t.Fatalf("attendu %q, reçu %q", defaultPort, got)
	}
}

func TestServerPort_FromEnv(t *testing.T) {
	t.Setenv("PORT", "10000")
	if got := serverPort(); got != "10000" {
		t.Fatalf("attendu %q, reçu %q", "10000", got)
	}
}

func TestAllowedOrigins(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	if got := allowedOrigins(); !reflect.DeepEqual(got, []string{defaultAllowedOrigins}) {
		t.Fatalf("défaut : reçu %v", got)
	}
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://a.example, https://b.example")
	if got := allowedOrigins(); !reflect.DeepEqual(got, []string{"https://a.example", "https://b.example"}) {
		t.Fatalf("depuis l'environnement : reçu %v", got)
	}
}

func TestSetupRouter_Routes(t *testing.T) {
	registered := map[string]bool{}
	for _, route := range setupRouter(nil, nil).Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	for _, route := range []string{
		http.MethodGet + " /transactions",
		http.MethodPost + " /transactions",
		http.MethodGet + " /transactions/recurring",
		http.MethodGet + " /transactions/:id",
		http.MethodPut + " /transactions/:id",
		http.MethodDelete + " /transactions/:id",
		http.MethodGet + " /openapi.yaml",
		http.MethodGet + " /docs",
		http.MethodPost + " /auth/register",
		http.MethodPost + " /auth/login",
		http.MethodPost + " /auth/logout",
		http.MethodGet + " /auth/me",
	} {
		if !registered[route] {
			t.Errorf("route manquante : %s", route)
		}
	}
}

func TestSetupRouter_Protections(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	r := setupRouter(nil, nil)

	preflight := httptest.NewRequest(http.MethodOptions, "/transactions", nil)
	preflight.Header.Set("Origin", defaultAllowedOrigins)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, preflight)
	if w.Code != http.StatusNoContent || w.Header().Get("Access-Control-Allow-Origin") != defaultAllowedOrigins {
		t.Fatalf("preflight CORS : %d %v", w.Code, w.Header())
	}
	if w.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("en-têtes de sécurité absents")
	}

	form := httptest.NewRequest(http.MethodPost, "/transactions", nil)
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, form)
	if w.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("un POST de formulaire doit être refusé (415), reçu %d", w.Code)
	}

	forged := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	forged.Header.Set("Content-Type", "application/json")
	forged.Header.Set("Origin", "https://evil.example")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, forged)
	if w.Code != http.StatusForbidden {
		t.Fatalf("une écriture depuis un autre site doit être refusée (403), reçu %d", w.Code)
	}

	for _, path := range []string{"/transactions", "/transactions/recurring", "/auth/me"} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s sans session : attendu 401, reçu %d", path, w.Code)
		}
	}
}
