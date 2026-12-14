package transactions

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/aezule/money_talk_Go/domain"
)

// Tests unitaires du handler : le store est remplacé par une implémentation en mémoire.

const (
	testUser  = "user-1"
	otherUser = "user-2"
	knownID   = "6ae352026d8d526402e487b5"
	unknownID = "6ae352026d8d526402e487ff"
	validBody = `{"amount":1200,"type":"expense","date":"2026-10-29T12:00:00Z","description":"Courses","isRecurring":true}`
)

var errBoom = errors.New("boom")

type memoryStore struct {
	items map[string]domain.Transaction
	err   error
}

func newMemoryStore(items ...domain.Transaction) *memoryStore {
	s := &memoryStore{items: map[string]domain.Transaction{}}
	for _, t := range items {
		s.items[t.ID] = t
	}
	return s
}

func (s *memoryStore) List(_ context.Context, userID string, onlyRecurring bool) ([]domain.Transaction, error) {
	if s.err != nil {
		return nil, s.err
	}
	out := []domain.Transaction{}
	for _, t := range s.items {
		if t.UserID == userID && (!onlyRecurring || t.IsRecurring) {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *memoryStore) Get(_ context.Context, userID, id string) (domain.Transaction, error) {
	if s.err != nil {
		return domain.Transaction{}, s.err
	}
	t, ok := s.items[id]
	if !ok || t.UserID != userID {
		return t, ErrNotFound
	}
	return t, nil
}

func (s *memoryStore) Create(_ context.Context, t domain.Transaction) error {
	if s.err != nil {
		return s.err
	}
	s.items[t.ID] = t
	return nil
}

func (s *memoryStore) Update(_ context.Context, userID, id string, in domain.TransactionInput, updatedAt time.Time) (domain.Transaction, error) {
	if s.err != nil {
		return domain.Transaction{}, s.err
	}
	t, ok := s.items[id]
	if !ok || t.UserID != userID {
		return t, ErrNotFound
	}
	in.ApplyTo(&t)
	t.UpdatedAt = updatedAt
	s.items[id] = t
	return t, nil
}

func (s *memoryStore) Delete(_ context.Context, userID, id string) error {
	if s.err != nil {
		return s.err
	}
	if t, ok := s.items[id]; !ok || t.UserID != userID {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}

func sample(id string, recurring bool) domain.Transaction {
	return domain.Transaction{ID: id, UserID: testUser, Amount: 100, Type: "expense", Description: "test", IsRecurring: recurring}
}

func owner(userID string) func(*gin.Context) string {
	return func(*gin.Context) string { return userID }
}

func do(t *testing.T, store Store, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	return doAs(t, testUser, store, method, path, body)
}

// doAs simule une requête de l'utilisateur userID (la session est vérifiée par auth.RequireAuth,
// testé dans le package auth).
func doAs(t *testing.T, userID string, store Store, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewHandler(store)
	h.userID = owner(userID)
	h.Register(r)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("réponse JSON invalide : %v - body: %s", err, w.Body.String())
	}
	return v
}

func expectStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("attendu %d, reçu %d - body: %s", want, w.Code, w.Body.String())
	}
}

func expectError(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	expectStatus(t, w, want)
	body := decode[apiError](t, w)
	if body.StatusCode != want || body.Message == "" {
		t.Fatalf("erreur mal formée : %+v", body)
	}
}

func TestList(t *testing.T) {
	store := newMemoryStore(sample(knownID, false), sample(unknownID, true))
	w := do(t, store, http.MethodGet, "/transactions", "")
	expectStatus(t, w, http.StatusOK)
	if got := decode[[]domain.Transaction](t, w); len(got) != 2 {
		t.Fatalf("attendu 2 transactions, reçu %d", len(got))
	}
}

func TestList_EmptyIsArray(t *testing.T) {
	w := do(t, newMemoryStore(), http.MethodGet, "/transactions", "")
	expectStatus(t, w, http.StatusOK)
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("attendu [], reçu %s", w.Body.String())
	}
}

func TestListRecurring(t *testing.T) {
	store := newMemoryStore(sample(knownID, false), sample(unknownID, true))
	w := do(t, store, http.MethodGet, "/transactions/recurring", "")
	expectStatus(t, w, http.StatusOK)
	got := decode[[]domain.Transaction](t, w)
	if len(got) != 1 || !got[0].IsRecurring {
		t.Fatalf("attendu une seule transaction récurrente, reçu %+v", got)
	}
}

func TestGet(t *testing.T) {
	w := do(t, newMemoryStore(sample(knownID, false)), http.MethodGet, "/transactions/"+knownID, "")
	expectStatus(t, w, http.StatusOK)
	raw := decode[map[string]any](t, w)
	if raw["ID"] != knownID {
		t.Fatalf("champ ID attendu %q (contrat OpenAPI), reçu %v", knownID, raw["ID"])
	}
	if _, leaked := raw["MongoID"]; leaked {
		t.Fatal("l'_id Mongo ne doit pas être exposé")
	}
}

func TestGet_NotFound(t *testing.T) {
	w := do(t, newMemoryStore(), http.MethodGet, "/transactions/"+unknownID, "")
	expectError(t, w, http.StatusNotFound)
}

func TestInvalidID(t *testing.T) {
	for _, id := range []string{"aaaaa", "123", "zzzzzzzzzzzzzzzzzzzzzzzz"} {
		for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			t.Run(method+" "+id, func(t *testing.T) {
				w := do(t, newMemoryStore(), method, "/transactions/"+id, validBody)
				expectError(t, w, http.StatusBadRequest)
			})
		}
	}
}

func TestCreate(t *testing.T) {
	store := newMemoryStore()
	w := do(t, store, http.MethodPost, "/transactions", validBody)
	expectStatus(t, w, http.StatusCreated)
	got := decode[domain.Transaction](t, w)
	if got.ID == "" || got.UserID != testUser || got.Amount != 1200 || !got.IsRecurring {
		t.Fatalf("transaction créée inattendue : %+v", got)
	}
	if got.CreatedAt.IsZero() || !got.CreatedAt.Equal(got.UpdatedAt) {
		t.Fatalf("dates de création incohérentes : %+v", got)
	}
	if _, ok := store.items[got.ID]; !ok {
		t.Fatal("la transaction n'a pas été enregistrée")
	}
}

func TestCreate_InvalidBody(t *testing.T) {
	cases := map[string]string{
		"json cassé":       `{"amount":`,
		"montant manquant": `{"type":"expense","date":"2026-10-29T12:00:00Z"}`,
		"montant négatif":  `{"amount":-5,"type":"expense","date":"2026-10-29T12:00:00Z"}`,
		"montant décimal":  `{"amount":12.5,"type":"expense","date":"2026-10-29T12:00:00Z"}`,
		"type inconnu":     `{"amount":100,"type":"gift","date":"2026-10-29T12:00:00Z"}`,
		"date manquante":   `{"amount":100,"type":"income"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			w := do(t, newMemoryStore(), http.MethodPost, "/transactions", body)
			expectError(t, w, http.StatusBadRequest)
		})
	}
}

func TestUpdate(t *testing.T) {
	store := newMemoryStore(sample(knownID, false))
	w := do(t, store, http.MethodPut, "/transactions/"+knownID, validBody)
	expectStatus(t, w, http.StatusOK)
	got := decode[domain.Transaction](t, w)
	if got.ID != knownID || got.Amount != 1200 || got.Description != "Courses" || got.UpdatedAt.IsZero() {
		t.Fatalf("transaction mise à jour inattendue : %+v", got)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	w := do(t, newMemoryStore(), http.MethodPut, "/transactions/"+unknownID, validBody)
	expectError(t, w, http.StatusNotFound)
}

func TestUpdate_InvalidBody(t *testing.T) {
	w := do(t, newMemoryStore(sample(knownID, false)), http.MethodPut, "/transactions/"+knownID, `{}`)
	expectError(t, w, http.StatusBadRequest)
}

func TestDelete(t *testing.T) {
	store := newMemoryStore(sample(knownID, false))
	w := do(t, store, http.MethodDelete, "/transactions/"+knownID, "")
	expectStatus(t, w, http.StatusOK)
	if _, ok := store.items[knownID]; ok {
		t.Fatal("la transaction n'a pas été supprimée")
	}
}

func TestDelete_NotFound(t *testing.T) {
	w := do(t, newMemoryStore(), http.MethodDelete, "/transactions/"+unknownID, "")
	expectError(t, w, http.StatusNotFound)
}

func TestStoreFailure(t *testing.T) {
	cases := []struct{ method, path, body string }{
		{http.MethodGet, "/transactions", ""},
		{http.MethodGet, "/transactions/recurring", ""},
		{http.MethodGet, "/transactions/" + knownID, ""},
		{http.MethodPost, "/transactions", validBody},
		{http.MethodPut, "/transactions/" + knownID, validBody},
		{http.MethodDelete, "/transactions/" + knownID, ""},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			store := newMemoryStore(sample(knownID, false))
			store.err = errBoom
			w := do(t, store, tc.method, tc.path, tc.body)
			expectError(t, w, http.StatusInternalServerError)
			if strings.Contains(w.Body.String(), errBoom.Error()) {
				t.Fatal("le détail de l'erreur interne ne doit pas fuiter")
			}
		})
	}
}

// Un utilisateur ne voit ni ne modifie jamais les transactions d'un autre (pas d'IDOR) :
// elles lui apparaissent comme inexistantes.
func TestOtherUsersTransactionsAreInvisible(t *testing.T) {
	store := newMemoryStore(sample(knownID, true))

	w := doAs(t, otherUser, store, http.MethodGet, "/transactions", "")
	expectStatus(t, w, http.StatusOK)
	if got := decode[[]domain.Transaction](t, w); len(got) != 0 {
		t.Fatalf("la liste ne doit contenir que ses propres transactions, reçu %+v", got)
	}
	w = doAs(t, otherUser, store, http.MethodGet, "/transactions/recurring", "")
	if got := decode[[]domain.Transaction](t, w); len(got) != 0 {
		t.Fatalf("idem pour les récurrentes, reçu %+v", got)
	}
	expectError(t, doAs(t, otherUser, store, http.MethodGet, "/transactions/"+knownID, ""), http.StatusNotFound)
	expectError(t, doAs(t, otherUser, store, http.MethodPut, "/transactions/"+knownID, validBody), http.StatusNotFound)
	expectError(t, doAs(t, otherUser, store, http.MethodDelete, "/transactions/"+knownID, ""), http.StatusNotFound)
	if store.items[knownID].Description != "test" {
		t.Fatal("la transaction d'un autre utilisateur ne doit pas être modifiée")
	}
}
