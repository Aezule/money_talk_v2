package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/aezule/money_talk_Go/domain"
)

// Tests unitaires de l'authentification : le store est remplacé par une implémentation en mémoire.

const (
	aliceEmail = "alice@example.com"
	alicePass  = "azertyuiop"
	aliceBody  = `{"email":" Alice@Example.com ","password":"azertyuiop","firstName":"Alice","lastName":"Martin"}`
)

var errBoom = errors.New("boom")

type memoryStore struct {
	mu       sync.Mutex
	users    map[string]domain.User
	sessions map[string]domain.Session
	err      error
}

func newMemoryStore() *memoryStore {
	return &memoryStore{users: map[string]domain.User{}, sessions: map[string]domain.Session{}}
}

func (s *memoryStore) CreateUser(_ context.Context, u domain.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	for _, existing := range s.users {
		if existing.Email == u.Email {
			return ErrEmailTaken
		}
	}
	s.users[u.ID] = u
	return nil
}

func (s *memoryStore) UserByEmail(_ context.Context, email string) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return domain.User{}, s.err
	}
	for _, u := range s.users {
		if u.Email == email {
			return u, nil
		}
	}
	return domain.User{}, ErrNotFound
}

func (s *memoryStore) UserByID(_ context.Context, id string) (domain.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return domain.User{}, s.err
	}
	u, ok := s.users[id]
	if !ok {
		return u, ErrNotFound
	}
	return u, nil
}

func (s *memoryStore) CreateSession(_ context.Context, session domain.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	s.sessions[session.TokenHash] = session
	return nil
}

func (s *memoryStore) SessionByTokenHash(_ context.Context, tokenHash string) (domain.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return domain.Session{}, s.err
	}
	session, ok := s.sessions[tokenHash]
	if !ok {
		return session, ErrNotFound
	}
	return session, nil
}

func (s *memoryStore) DeleteSession(_ context.Context, tokenHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	delete(s.sessions, tokenHash)
	return nil
}

type testAPI struct {
	t      *testing.T
	store  *memoryStore
	h      *Handler
	router *gin.Engine
}

func newTestAPI(t *testing.T) *testAPI {
	t.Helper()
	gin.SetMode(gin.TestMode)
	store := newMemoryStore()
	h := NewHandler(store, Config{BcryptCost: bcrypt.MinCost})
	r := gin.New()
	protected := r.Group("/", h.RequireAuth())
	h.Register(r, protected)
	protected.GET("/private", func(c *gin.Context) { c.String(http.StatusOK, UserID(c)) })
	return &testAPI{t: t, store: store, h: h, router: r}
}

func (a *testAPI) do(method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	a.router.ServeHTTP(w, req)
	return w
}

func sessionCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == CookieName {
			return c
		}
	}
	t.Fatalf("cookie %s absent - en-têtes : %v", CookieName, w.Header())
	return nil
}

func expectStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("attendu %d, reçu %d - body: %s", want, w.Code, w.Body.String())
	}
}

func (a *testAPI) registerAlice() *http.Cookie {
	a.t.Helper()
	w := a.do(http.MethodPost, "/auth/register", aliceBody)
	expectStatus(a.t, w, http.StatusCreated)
	return sessionCookie(a.t, w)
}

func TestRegister(t *testing.T) {
	api := newTestAPI(t)
	w := api.do(http.MethodPost, "/auth/register", aliceBody)
	expectStatus(t, w, http.StatusCreated)

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["email"] != aliceEmail || body["firstName"] != "Alice" || body["id"] == "" {
		t.Fatalf("utilisateur inattendu : %v", body)
	}
	for _, secret := range []string{"passwordHash", "PasswordHash", "password", "MongoID"} {
		if _, leaked := body[secret]; leaked {
			t.Fatalf("le champ %q ne doit jamais être exposé", secret)
		}
	}

	stored, _ := api.store.UserByEmail(context.Background(), aliceEmail)
	if bcrypt.CompareHashAndPassword(stored.PasswordHash, []byte(alicePass)) != nil {
		t.Fatal("le mot de passe doit être stocké sous forme de hash bcrypt")
	}

	c := sessionCookie(t, w)
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" {
		t.Fatalf("attributs du cookie de session insuffisants : %+v", c)
	}
	if c.MaxAge != int(defaultSessionTTL.Seconds()) {
		t.Fatalf("durée de session inattendue : %d", c.MaxAge)
	}
	if _, ok := api.store.sessions[c.Value]; ok {
		t.Fatal("le jeton ne doit pas être stocké en clair")
	}
}

func TestRegister_EmailTaken(t *testing.T) {
	api := newTestAPI(t)
	api.registerAlice()
	w := api.do(http.MethodPost, "/auth/register", strings.Replace(aliceBody, " Alice@Example.com ", aliceEmail, 1))
	expectStatus(t, w, http.StatusConflict)
}

func TestRegister_InvalidData(t *testing.T) {
	cases := map[string]string{
		"json cassé":          `{"email":`,
		"e-mail invalide":     `{"email":"alice","password":"azertyuiop","firstName":"A","lastName":"M"}`,
		"mot de passe court":  `{"email":"a@b.fr","password":"court","firstName":"A","lastName":"M"}`,
		"mot de passe 73 o.":  `{"email":"a@b.fr","password":"` + strings.Repeat("a", 73) + `","firstName":"A","lastName":"M"}`,
		"prénom manquant":     `{"email":"a@b.fr","password":"azertyuiop","lastName":"M"}`,
		"nom trop long":       `{"email":"a@b.fr","password":"azertyuiop","firstName":"A","lastName":"` + strings.Repeat("x", 101) + `"}`,
		"champs tous absents": `{}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			expectStatus(t, newTestAPI(t).do(http.MethodPost, "/auth/register", body), http.StatusBadRequest)
		})
	}
}

func TestLogin(t *testing.T) {
	api := newTestAPI(t)
	first := api.registerAlice()

	w := api.do(http.MethodPost, "/auth/login", `{"email":"ALICE@example.com","password":"azertyuiop"}`, first)
	expectStatus(t, w, http.StatusOK)
	second := sessionCookie(t, w)
	if second.Value == first.Value {
		t.Fatal("une connexion doit créer un nouveau jeton (pas de fixation de session)")
	}
	if _, ok := api.store.sessions[hashToken(first.Value)]; ok {
		t.Fatal("la session précédente doit être invalidée à la connexion")
	}
	expectStatus(t, api.do(http.MethodGet, "/auth/me", "", second), http.StatusOK)
}

func TestLogin_WrongCredentials(t *testing.T) {
	api := newTestAPI(t)
	api.registerAlice()
	for _, body := range []string{
		`{"email":"alice@example.com","password":"mauvais-mdp"}`,
		`{"email":"inconnu@example.com","password":"azertyuiop"}`,
	} {
		w := api.do(http.MethodPost, "/auth/login", body)
		expectStatus(t, w, http.StatusUnauthorized)
		if !strings.Contains(w.Body.String(), "invalid email or password") {
			t.Fatalf("le message doit être identique que l'e-mail existe ou non : %s", w.Body.String())
		}
	}
}

func TestLogin_InvalidData(t *testing.T) {
	api := newTestAPI(t)
	expectStatus(t, api.do(http.MethodPost, "/auth/login", `{"email":"a@b.fr"}`), http.StatusBadRequest)
	long := `{"email":"a@b.fr","password":"` + strings.Repeat("a", 73) + `"}`
	expectStatus(t, api.do(http.MethodPost, "/auth/login", long), http.StatusBadRequest)
}

func TestLogin_BruteForceIsThrottled(t *testing.T) {
	api := newTestAPI(t)
	api.registerAlice()
	wrong := `{"email":"alice@example.com","password":"mauvais-mdp"}`
	for range maxLoginFailures {
		expectStatus(t, api.do(http.MethodPost, "/auth/login", wrong), http.StatusUnauthorized)
	}
	right := `{"email":"alice@example.com","password":"azertyuiop"}`
	expectStatus(t, api.do(http.MethodPost, "/auth/login", right), http.StatusTooManyRequests)

	api.h.now = func() time.Time { return time.Now().Add(loginFailureWindow + time.Minute) }
	expectStatus(t, api.do(http.MethodPost, "/auth/login", right), http.StatusOK)
}

func TestMe(t *testing.T) {
	api := newTestAPI(t)
	cookie := api.registerAlice()
	w := api.do(http.MethodGet, "/auth/me", "", cookie)
	expectStatus(t, w, http.StatusOK)
	if !strings.Contains(w.Body.String(), aliceEmail) {
		t.Fatalf("/auth/me doit renvoyer l'utilisateur connecté : %s", w.Body.String())
	}
}

func TestMe_UserDeleted(t *testing.T) {
	api := newTestAPI(t)
	cookie := api.registerAlice()
	api.store.users = map[string]domain.User{}
	expectStatus(t, api.do(http.MethodGet, "/auth/me", "", cookie), http.StatusUnauthorized)
}

func TestRequireAuth(t *testing.T) {
	api := newTestAPI(t)
	cookie := api.registerAlice()

	w := api.do(http.MethodGet, "/private", "", cookie)
	expectStatus(t, w, http.StatusOK)
	if w.Body.String() == "" {
		t.Fatal("UserID doit être disponible pour les handlers protégés")
	}

	expectStatus(t, api.do(http.MethodGet, "/private", ""), http.StatusUnauthorized)
	forged := &http.Cookie{Name: CookieName, Value: "jeton-invente"}
	expectStatus(t, api.do(http.MethodGet, "/private", "", forged), http.StatusUnauthorized)

	api.h.now = func() time.Time { return time.Now().Add(defaultSessionTTL + time.Second) }
	expectStatus(t, api.do(http.MethodGet, "/private", "", cookie), http.StatusUnauthorized)
}

func TestLogout(t *testing.T) {
	api := newTestAPI(t)
	cookie := api.registerAlice()

	w := api.do(http.MethodPost, "/auth/logout", "", cookie)
	expectStatus(t, w, http.StatusNoContent)
	if cleared := sessionCookie(t, w); cleared.MaxAge >= 0 || cleared.Value != "" {
		t.Fatalf("le cookie doit être effacé : %+v", cleared)
	}
	expectStatus(t, api.do(http.MethodGet, "/auth/me", "", cookie), http.StatusUnauthorized)

	expectStatus(t, api.do(http.MethodPost, "/auth/logout", ""), http.StatusNoContent)
}

func TestStoreFailure(t *testing.T) {
	api := newTestAPI(t)
	cookie := api.registerAlice()
	api.store.err = errBoom
	cases := []struct{ method, path, body string }{
		{http.MethodPost, "/auth/register", strings.Replace(aliceBody, "Alice@", "bob@", 1)},
		{http.MethodPost, "/auth/login", `{"email":"alice@example.com","password":"azertyuiop"}`},
		{http.MethodPost, "/auth/logout", ""},
		{http.MethodGet, "/auth/me", ""},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			w := api.do(tc.method, tc.path, tc.body, cookie)
			expectStatus(t, w, http.StatusInternalServerError)
			if strings.Contains(w.Body.String(), errBoom.Error()) {
				t.Fatal("le détail de l'erreur interne ne doit pas fuiter")
			}
		})
	}
}

func TestSessionToken(t *testing.T) {
	token, tokenHash, err := newSessionToken()
	if err != nil || len(token) < 43 || tokenHash != hashToken(token) || tokenHash == token {
		t.Fatalf("jeton inattendu : %q %q %v", token, tokenHash, err)
	}
	other, _, _ := newSessionToken()
	if other == token {
		t.Fatal("deux jetons ne doivent jamais être identiques")
	}
}

func TestLoginLimiter_Purge(t *testing.T) {
	l := newLoginLimiter(1, time.Minute)
	start := time.Now()
	for i := range maxTrackedEmails {
		l.fail(strings.Repeat("x", i%7)+string(rune('a'+i%26))+time.Duration(i).String(), start)
	}
	l.fail("dernier", start.Add(2*time.Minute))
	if len(l.failures) != 1 {
		t.Fatalf("les entrées expirées doivent être purgées, reste %d", len(l.failures))
	}
}
