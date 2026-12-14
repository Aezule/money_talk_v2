package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Suite de tests de sécurité de bout en bout : la vraie chaîne HTTP (middlewares,
// authentification, handlers) tourne avec des stores en mémoire. Chaque test cible une menace
// (références OWASP Top 10 2021 entre parenthèses).

const (
	allowedOrigin = defaultAllowedOrigins
	evilOrigin    = "https://evil.example"
	testPassword  = "azertyuiop"
	validTxBody   = `{"amount":1200,"type":"expense","date":"2026-10-29T12:00:00Z","description":"Courses"}`
	unknownTxID   = "6ae352026d8d526402e487ff"
)

// publicRoutes est la liste exhaustive des routes accessibles sans session.
var publicRoutes = map[string]bool{
	"POST /auth/register": true,
	"POST /auth/login":    true,
	"POST /auth/logout":   true,
	"GET /docs":           true,
	"GET /docs/init.js":   true,
	"GET /openapi.yaml":   true,
}

func newSecuredAPI(t *testing.T) (*memDB, *gin.Engine) {
	t.Helper()
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	db := newMemDB()
	return db, setupRouter(db, db)
}

// apiRequest construit une requête JSON émise par le front autorisé.
func apiRequest(method, path, body string, session *http.Cookie) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", allowedOrigin)
	if session != nil {
		req.AddCookie(session)
	}
	return req
}

func serveHTTP(r http.Handler, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func wantStatus(t *testing.T, w *httptest.ResponseRecorder, want int, context string) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("%s : attendu %d, reçu %d - body: %s", context, want, w.Code, w.Body.String())
	}
}

func sessionFrom(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == "mt_session" {
			return c
		}
	}
	t.Fatalf("aucun cookie de session dans la réponse : %v", w.Header())
	return nil
}

func registerUser(t *testing.T, r http.Handler, email string) *http.Cookie {
	t.Helper()
	body := `{"email":"` + email + `","password":"` + testPassword + `","firstName":"Test","lastName":"User"}`
	w := serveHTTP(r, apiRequest(http.MethodPost, "/auth/register", body, nil))
	wantStatus(t, w, http.StatusCreated, "inscription de "+email)
	return sessionFrom(t, w)
}

func createTransaction(t *testing.T, r http.Handler, session *http.Cookie, body string) map[string]any {
	t.Helper()
	w := serveHTTP(r, apiRequest(http.MethodPost, "/transactions", body, session))
	wantStatus(t, w, http.StatusCreated, "création de transaction")
	var tx map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &tx); err != nil {
		t.Fatal(err)
	}
	return tx
}

func currentUserID(t *testing.T, r http.Handler, session *http.Cookie) string {
	t.Helper()
	w := serveHTTP(r, apiRequest(http.MethodGet, "/auth/me", "", session))
	wantStatus(t, w, http.StatusOK, "/auth/me")
	var me map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	id, _ := me["id"].(string)
	return id
}

// (A01 Broken Access Control) Toute route non listée dans publicRoutes exige une session :
// une route ajoutée plus tard sans protection fait échouer ce test.
func TestSecurity_EveryNonPublicRouteRequiresSession(t *testing.T) {
	_, r := newSecuredAPI(t)
	protected := 0
	for _, route := range r.Routes() {
		key := route.Method + " " + route.Path
		if publicRoutes[key] {
			continue
		}
		protected++
		path := strings.ReplaceAll(route.Path, ":id", unknownTxID)
		w := serveHTTP(r, apiRequest(route.Method, path, validTxBody, nil))
		wantStatus(t, w, http.StatusUnauthorized, key+" sans session")
	}
	if protected < 7 {
		t.Fatalf("seulement %d routes protégées vérifiées", protected)
	}
}

// (A01) Un utilisateur ne peut ni lire, ni modifier, ni supprimer les données d'un autre (IDOR).
func TestSecurity_UsersCannotAccessEachOthersTransactions(t *testing.T) {
	_, r := newSecuredAPI(t)
	alice := registerUser(t, r, "alice@example.com")
	bob := registerUser(t, r, "bob@example.com")
	tx := createTransaction(t, r, alice, validTxBody)
	path := "/transactions/" + tx["ID"].(string)

	wantStatus(t, serveHTTP(r, apiRequest(http.MethodGet, path, "", bob)), http.StatusNotFound, "lecture par Bob")
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodPut, path, validTxBody, bob)), http.StatusNotFound, "modification par Bob")
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodDelete, path, "", bob)), http.StatusNotFound, "suppression par Bob")
	for _, list := range []string{"/transactions", "/transactions/recurring"} {
		w := serveHTTP(r, apiRequest(http.MethodGet, list, "", bob))
		wantStatus(t, w, http.StatusOK, "liste de Bob")
		if strings.TrimSpace(w.Body.String()) != "[]" {
			t.Fatalf("%s : Bob voit des transactions d'Alice : %s", list, w.Body.String())
		}
	}
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodGet, path, "", alice)), http.StatusOK, "lecture par Alice")
}

// (A01/A08) Les champs contrôlés par le serveur ne peuvent pas être imposés par le client
// (mass assignment) : propriétaire, identifiant, dates, hash du mot de passe.
func TestSecurity_ServerControlledFieldsCannotBeForged(t *testing.T) {
	_, r := newSecuredAPI(t)
	forgedRegistration := `{"email":"eve@example.com","password":"` + testPassword +
		`","firstName":"Eve","lastName":"X","id":"admin","passwordHash":"x"}`
	w := serveHTTP(r, apiRequest(http.MethodPost, "/auth/register", forgedRegistration, nil))
	wantStatus(t, w, http.StatusCreated, "inscription avec champs forgés")
	eve := sessionFrom(t, w)
	eveID := currentUserID(t, r, eve)
	if eveID == "admin" {
		t.Fatal("l'identifiant du compte ne doit pas être choisi par le client")
	}
	login := `{"email":"eve@example.com","password":"` + testPassword + `"}`
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodPost, "/auth/login", login, nil)), http.StatusOK, "connexion")

	forgedTx := `{"amount":100,"type":"income","date":"2026-10-29T12:00:00Z","userId":"victim",` +
		`"ID":"` + unknownTxID + `","createdAt":"2000-01-01T00:00:00Z"}`
	tx := createTransaction(t, r, eve, forgedTx)
	if tx["userId"] != eveID || tx["ID"] == unknownTxID || strings.HasPrefix(tx["createdAt"].(string), "2000") {
		t.Fatalf("champs serveur forgés par le client : %v", tx)
	}
}

// (A07 Identification and Authentication Failures) Attributs du cookie de session.
func TestSecurity_SessionCookieIsHardened(t *testing.T) {
	_, r := newSecuredAPI(t)
	w := serveHTTP(r, apiRequest(http.MethodPost, "/auth/register",
		`{"email":"alice@example.com","password":"`+testPassword+`","firstName":"A","lastName":"M"}`, nil))
	wantStatus(t, w, http.StatusCreated, "inscription")
	c := sessionFrom(t, w)
	switch {
	case !c.HttpOnly:
		t.Fatal("cookie lisible en JavaScript (HttpOnly manquant)")
	case !c.Secure:
		t.Fatal("cookie envoyable en HTTP clair (Secure manquant)")
	case c.SameSite != http.SameSiteStrictMode:
		t.Fatal("cookie envoyé en cross-site (SameSite=Strict manquant)")
	case c.Domain != "" || c.Path != "/":
		t.Fatalf("portée du cookie trop large : domain=%q path=%q", c.Domain, c.Path)
	case len(c.Value) < 43:
		t.Fatalf("jeton trop court pour être imprévisible : %d caractères", len(c.Value))
	case strings.Contains(w.Body.String(), c.Value):
		t.Fatal("le jeton de session ne doit jamais apparaître dans le corps de la réponse")
	}
}

// (A07) Déconnexion = révocation côté serveur : rejouer l'ancien cookie ne marche plus.
func TestSecurity_LogoutRevokesSessionServerSide(t *testing.T) {
	_, r := newSecuredAPI(t)
	session := registerUser(t, r, "alice@example.com")
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodPost, "/auth/logout", "", session)), http.StatusNoContent, "déconnexion")
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodGet, "/auth/me", "", session)), http.StatusUnauthorized, "cookie rejoué")
}

// (A07) Fixation de session : la connexion émet un nouveau jeton et invalide le précédent.
func TestSecurity_LoginRotatesSession(t *testing.T) {
	_, r := newSecuredAPI(t)
	before := registerUser(t, r, "alice@example.com")
	login := `{"email":"alice@example.com","password":"` + testPassword + `"}`
	w := serveHTTP(r, apiRequest(http.MethodPost, "/auth/login", login, before))
	wantStatus(t, w, http.StatusOK, "connexion")
	if after := sessionFrom(t, w); after.Value == before.Value {
		t.Fatal("le jeton doit changer à la connexion")
	}
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodGet, "/auth/me", "", before)), http.StatusUnauthorized, "ancien jeton")
}

// (A07) Un jeton modifié ou inventé n'ouvre aucune session.
func TestSecurity_TamperedTokenIsRejected(t *testing.T) {
	_, r := newSecuredAPI(t)
	session := registerUser(t, r, "alice@example.com")
	last := session.Value[len(session.Value)-1]
	flipped := byte('A')
	if last == 'A' {
		flipped = 'B'
	}
	for _, value := range []string{session.Value[:len(session.Value)-1] + string(flipped), "", "admin", strings.Repeat("A", 43)} {
		forged := &http.Cookie{Name: "mt_session", Value: value}
		wantStatus(t, serveHTTP(r, apiRequest(http.MethodGet, "/auth/me", "", forged)), http.StatusUnauthorized, "jeton "+value)
	}
}

// (A07) Pas d'énumération de comptes : même réponse pour un e-mail inconnu et un mauvais mot de passe.
func TestSecurity_LoginDoesNotRevealAccounts(t *testing.T) {
	_, r := newSecuredAPI(t)
	registerUser(t, r, "alice@example.com")
	wrongPassword := serveHTTP(r, apiRequest(http.MethodPost, "/auth/login", `{"email":"alice@example.com","password":"mauvais-mdp"}`, nil))
	unknownEmail := serveHTTP(r, apiRequest(http.MethodPost, "/auth/login", `{"email":"nobody@example.com","password":"mauvais-mdp"}`, nil))
	if wrongPassword.Code != unknownEmail.Code || wrongPassword.Body.String() != unknownEmail.Body.String() {
		t.Fatalf("réponses distinguables : %d %s / %d %s", wrongPassword.Code, wrongPassword.Body, unknownEmail.Code, unknownEmail.Body)
	}
}

// (A07) Bruteforce : l'e-mail est bloqué après 5 échecs, même avec le bon mot de passe ensuite.
func TestSecurity_BruteForceIsThrottled(t *testing.T) {
	_, r := newSecuredAPI(t)
	registerUser(t, r, "alice@example.com")
	for i := 0; i < 5; i++ {
		w := serveHTTP(r, apiRequest(http.MethodPost, "/auth/login", `{"email":"alice@example.com","password":"essai"}`, nil))
		wantStatus(t, w, http.StatusUnauthorized, "tentative")
	}
	right := `{"email":"alice@example.com","password":"` + testPassword + `"}`
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodPost, "/auth/login", right, nil)), http.StatusTooManyRequests, "après 5 échecs")
}

// (A07) Politique de mot de passe minimale.
func TestSecurity_WeakPasswordsAreRejected(t *testing.T) {
	_, r := newSecuredAPI(t)
	for _, password := range []string{"", "1234567", strings.Repeat("a", 73)} {
		body := `{"email":"a@example.com","password":"` + password + `","firstName":"A","lastName":"B"}`
		wantStatus(t, serveHTTP(r, apiRequest(http.MethodPost, "/auth/register", body, nil)), http.StatusBadRequest, "mot de passe")
	}
}

// (A01 / CSRF) Une page d'un autre site ne peut pas écrire avec la session de l'utilisateur.
func TestSecurity_CrossSiteWritesAreRefused(t *testing.T) {
	db, r := newSecuredAPI(t)
	session := registerUser(t, r, "alice@example.com")

	fromEvil := apiRequest(http.MethodPost, "/transactions", validTxBody, session)
	fromEvil.Header.Set("Origin", evilOrigin)
	wantStatus(t, serveHTTP(r, fromEvil), http.StatusForbidden, "POST depuis un autre site")

	noOrigin := apiRequest(http.MethodPost, "/transactions", validTxBody, session)
	noOrigin.Header.Del("Origin")
	noOrigin.Header.Set("Sec-Fetch-Site", "cross-site")
	wantStatus(t, serveHTTP(r, noOrigin), http.StatusForbidden, "POST cross-site sans Origin")

	for _, contentType := range []string{"application/x-www-form-urlencoded", "multipart/form-data; boundary=x", "text/plain"} {
		form := apiRequest(http.MethodPost, "/transactions", validTxBody, session)
		form.Header.Set("Content-Type", contentType)
		wantStatus(t, serveHTTP(r, form), http.StatusUnsupportedMediaType, "requête simple "+contentType)
	}

	logout := apiRequest(http.MethodPost, "/auth/logout", "", session)
	logout.Header.Set("Origin", evilOrigin)
	wantStatus(t, serveHTTP(r, logout), http.StatusForbidden, "déconnexion forcée depuis un autre site")

	if len(db.transactions) != 0 {
		t.Fatalf("une écriture cross-site a abouti : %v", db.transactions)
	}
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodGet, "/auth/me", "", session)), http.StatusOK, "session intacte")
}

// (SOP / CORS) Un autre site ne peut pas lire les réponses authentifiées.
func TestSecurity_CORSDoesNotExposeAuthenticatedData(t *testing.T) {
	_, r := newSecuredAPI(t)
	session := registerUser(t, r, "alice@example.com")

	read := apiRequest(http.MethodGet, "/auth/me", "", session)
	read.Header.Set("Origin", evilOrigin)
	w := serveHTTP(r, read)
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("la réponse ne doit pas être lisible par une autre origine")
	}

	preflight := httptest.NewRequest(http.MethodOptions, "/transactions", nil)
	preflight.Header.Set("Origin", evilOrigin)
	preflight.Header.Set("Access-Control-Request-Method", http.MethodDelete)
	w = serveHTTP(r, preflight)
	wantStatus(t, w, http.StatusForbidden, "preflight depuis un autre site")

	preflight.Header.Set("Origin", allowedOrigin)
	w = serveHTTP(r, preflight)
	wantStatus(t, w, http.StatusNoContent, "preflight du front")
	if w.Header().Get("Access-Control-Allow-Origin") == "*" || w.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatalf("CORS trop permissif : %v", w.Header())
	}
}

// (A03 Injection) Les opérateurs MongoDB envoyés à la place d'une chaîne sont refusés.
func TestSecurity_NoSQLInjectionIsRejected(t *testing.T) {
	_, r := newSecuredAPI(t)
	session := registerUser(t, r, "alice@example.com")
	for _, body := range []string{
		`{"email":{"$ne":null},"password":{"$ne":null}}`,
		`{"email":"alice@example.com","password":{"$gt":""}}`,
	} {
		wantStatus(t, serveHTTP(r, apiRequest(http.MethodPost, "/auth/login", body, nil)), http.StatusBadRequest, "login "+body)
	}
	injectedRegistration := `{"email":{"$gt":""},"password":"` + testPassword + `","firstName":"A","lastName":"B"}`
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodPost, "/auth/register", injectedRegistration, nil)), http.StatusBadRequest, "register")
	for _, id := range []string{"%7B%22%24ne%22%3Anull%7D", "6ae352026d8d526402e487b5%00", "6ae352026d8d526402e487b5'%20OR%201=1"} {
		w := serveHTTP(r, apiRequest(http.MethodGet, "/transactions/"+id, "", session))
		wantStatus(t, w, http.StatusBadRequest, "id "+id)
	}
}

// (A03 XSS stockée) Un contenu HTML est stocké tel quel mais toujours servi en JSON échappé,
// jamais interprétable comme une page.
func TestSecurity_StoredHTMLIsServedAsEscapedJSON(t *testing.T) {
	_, r := newSecuredAPI(t)
	session := registerUser(t, r, "alice@example.com")
	payload := `<script>alert(document.cookie)</script><img src=x onerror=alert(1)>`
	body, _ := json.Marshal(map[string]any{"amount": 100, "type": "expense", "date": "2026-10-29T12:00:00Z", "description": payload})
	createTransaction(t, r, session, string(body))

	w := serveHTTP(r, apiRequest(http.MethodGet, "/transactions", "", session))
	wantStatus(t, w, http.StatusOK, "liste")
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type inattendu : %q", ct)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("nosniff manquant : le navigateur pourrait interpréter la réponse comme du HTML")
	}
	if strings.Contains(w.Body.String(), "<script>") || strings.Contains(w.Body.String(), "<img") {
		t.Fatalf("balises non échappées dans la réponse : %s", w.Body.String())
	}
	var items []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil || len(items) != 1 || items[0]["description"] != payload {
		t.Fatalf("le contenu doit être restitué à l'identique une fois décodé : %v (err %v)", items, err)
	}
}

// (A05 Security Misconfiguration) Les en-têtes de durcissement sont présents sur toutes les
// réponses, y compris les erreurs.
func TestSecurity_HardeningHeadersOnEveryResponse(t *testing.T) {
	_, r := newSecuredAPI(t)
	evil := apiRequest(http.MethodPost, "/transactions", validTxBody, nil)
	evil.Header.Set("Origin", evilOrigin)
	form := apiRequest(http.MethodPost, "/auth/login", "a=b", nil)
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	requests := map[string]*http.Request{
		"contrat (200)":          apiRequest(http.MethodGet, "/openapi.yaml", "", nil),
		"documentation (200)":    apiRequest(http.MethodGet, "/docs", "", nil),
		"sans session (401)":     apiRequest(http.MethodGet, "/transactions", "", nil),
		"route inconnue (404)":   apiRequest(http.MethodGet, "/admin", "", nil),
		"cross-site (403)":       evil,
		"formulaire (415)":       form,
		"corps invalide (400)":   apiRequest(http.MethodPost, "/auth/login", "{", nil),
		"identifiants (401)":     apiRequest(http.MethodPost, "/auth/login", `{"email":"x@y.fr","password":"z"}`, nil),
		"inscription vide (400)": apiRequest(http.MethodPost, "/auth/register", "{}", nil),
	}
	for name, req := range requests {
		t.Run(name, func(t *testing.T) {
			h := serveHTTP(r, req).Header()
			csp := h.Get("Content-Security-Policy")
			if !strings.Contains(csp, "frame-ancestors 'none'") || strings.Contains(csp, "unsafe-eval") {
				t.Errorf("CSP insuffisante : %q", csp)
			}
			for header, want := range map[string]string{
				"X-Content-Type-Options": "nosniff",
				"X-Frame-Options":        "DENY",
				"Referrer-Policy":        "no-referrer",
			} {
				if got := h.Get(header); got != want {
					t.Errorf("%s : attendu %q, reçu %q", header, want, got)
				}
			}
			if h.Get("Server") != "" || h.Get("X-Powered-By") != "" {
				t.Errorf("l'API ne doit pas annoncer sa technologie : %v", h)
			}
		})
	}
}

// (A04 Insecure Design / DoS) Les corps de requête sont plafonnés.
func TestSecurity_OversizedBodiesAreRejected(t *testing.T) {
	_, r := newSecuredAPI(t)
	huge := `{"email":"a@example.com","password":"` + strings.Repeat("a", maxBodyBytes) + `"}`
	wantStatus(t, serveHTTP(r, apiRequest(http.MethodPost, "/auth/login", huge, nil)), http.StatusRequestEntityTooLarge, "corps de 1 Mo+")
}
