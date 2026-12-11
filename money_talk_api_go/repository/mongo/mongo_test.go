package mongoConnect

import "testing"

func TestMongoURI_Default(t *testing.T) {
	t.Setenv("MONGODB_URI", "")
	if got := mongoURI(); got != defaultMongoURI {
		t.Fatalf("attendu %q, reçu %q", defaultMongoURI, got)
	}
}

func TestMongoURI_FromEnv(t *testing.T) {
	const uri = "mongodb://mongo:27017"
	t.Setenv("MONGODB_URI", uri)
	if got := mongoURI(); got != uri {
		t.Fatalf("attendu %q, reçu %q", uri, got)
	}
}
