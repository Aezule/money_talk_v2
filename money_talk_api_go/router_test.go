package main

import (
	"net/http"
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

func TestSetupRouter_Routes(t *testing.T) {
	registered := map[string]bool{}
	for _, route := range setupRouter().Routes() {
		registered[route.Method+" "+route.Path] = true
	}
	for _, route := range []string{
		http.MethodGet + " /transactions",
		http.MethodGet + " /transactions/:id",
	} {
		if !registered[route] {
			t.Errorf("route manquante : %s", route)
		}
	}
}
