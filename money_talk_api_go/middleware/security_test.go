package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const frontOrigin = "https://front.example"

func newRouter(handlers ...gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(handlers...)
	echo := func(c *gin.Context) {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.String(http.StatusOK, string(body))
	}
	r.GET("/ping", echo)
	r.POST("/ping", echo)
	r.DELETE("/ping", echo)
	return r
}

func serve(r http.Handler, method, origin, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/ping", strings.NewReader(body))
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestSecurityHeaders(t *testing.T) {
	w := serve(newRouter(SecurityHeaders()), http.MethodGet, "", "", "")
	for header, want := range map[string]string{
		"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Referrer-Policy":         "no-referrer",
		"Cache-Control":           "no-store",
	} {
		if got := w.Header().Get(header); got != want {
			t.Errorf("%s : attendu %q, reçu %q", header, want, got)
		}
	}
	if w.Header().Get("Strict-Transport-Security") == "" {
		t.Error("Strict-Transport-Security manquant")
	}
}

func TestCORS_AllowedOrigin(t *testing.T) {
	w := serve(newRouter(CORS([]string{frontOrigin})), http.MethodGet, frontOrigin, "", "")
	if w.Code != http.StatusOK || w.Header().Get("Access-Control-Allow-Origin") != frontOrigin {
		t.Fatalf("origine autorisée refusée : %d %v", w.Code, w.Header())
	}
	if w.Header().Get("Vary") != "Origin" {
		t.Error("Vary: Origin manquant")
	}
}

func TestCORS_Preflight(t *testing.T) {
	w := serve(newRouter(CORS([]string{frontOrigin})), http.MethodOptions, frontOrigin, "", "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("preflight : attendu 204, reçu %d", w.Code)
	}
	if !strings.Contains(w.Header().Get("Access-Control-Allow-Methods"), http.MethodDelete) {
		t.Errorf("méthodes autorisées incomplètes : %q", w.Header().Get("Access-Control-Allow-Methods"))
	}
	if w.Header().Get("Access-Control-Max-Age") != "600" {
		t.Errorf("Max-Age inattendu : %q", w.Header().Get("Access-Control-Max-Age"))
	}
}

func TestCORS_UnknownOrigin(t *testing.T) {
	r := newRouter(CORS([]string{frontOrigin}))
	w := serve(r, http.MethodGet, "https://evil.example", "", "")
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("une origine inconnue ne doit recevoir aucun en-tête CORS")
	}
	if w := serve(r, http.MethodOptions, "https://evil.example", "", ""); w.Code != http.StatusForbidden {
		t.Fatalf("preflight d'une origine inconnue : attendu 403, reçu %d", w.Code)
	}
}

func TestCORS_SameOriginRequest(t *testing.T) {
	w := serve(newRouter(CORS([]string{frontOrigin})), http.MethodGet, "", "", "")
	if w.Code != http.StatusOK || w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("requête sans Origin : %d %v", w.Code, w.Header())
	}
}

func TestRequireJSON(t *testing.T) {
	r := newRouter(RequireJSON())
	cases := []struct {
		method, contentType string
		want                int
	}{
		{http.MethodPost, "application/json", http.StatusOK},
		{http.MethodPost, "application/json; charset=utf-8", http.StatusOK},
		{http.MethodPost, "application/x-www-form-urlencoded", http.StatusUnsupportedMediaType},
		{http.MethodPost, "text/plain", http.StatusUnsupportedMediaType},
		{http.MethodPost, "", http.StatusUnsupportedMediaType},
		{http.MethodGet, "", http.StatusOK},
		{http.MethodDelete, "", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.contentType, func(t *testing.T) {
			if w := serve(r, tc.method, "", tc.contentType, "{}"); w.Code != tc.want {
				t.Fatalf("attendu %d, reçu %d", tc.want, w.Code)
			}
		})
	}
}

func TestLimitBody(t *testing.T) {
	r := newRouter(LimitBody(8))
	if w := serve(r, http.MethodPost, "", "", "12345678"); w.Code != http.StatusOK {
		t.Fatalf("corps à la limite refusé : %d", w.Code)
	}
	if w := serve(r, http.MethodPost, "", "", "123456789"); w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("corps trop gros accepté : %d", w.Code)
	}

	// Corps sans Content-Length (chunked) : la lecture est coupée à la limite.
	req := httptest.NewRequest(http.MethodPost, "/ping", io.NopCloser(strings.NewReader("123456789")))
	req.ContentLength = -1
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("corps chunked trop gros accepté : %d", w.Code)
	}
}

func TestParseOrigins(t *testing.T) {
	got := ParseOrigins(" https://a.example/ ,, http://localhost:5173")
	want := []string{"https://a.example", "http://localhost:5173"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("attendu %v, reçu %v", want, got)
	}
	if ParseOrigins("") != nil {
		t.Fatal("une liste vide doit donner nil")
	}
}

func TestCheckOrigin(t *testing.T) {
	r := newRouter(CheckOrigin([]string{frontOrigin}))
	cases := []struct {
		name, method, origin, fetchSite string
		want                            int
	}{
		{"écriture depuis le front", http.MethodPost, frontOrigin, "same-origin", http.StatusOK},
		{"écriture depuis un autre site", http.MethodPost, "https://evil.example", "cross-site", http.StatusForbidden},
		{"suppression depuis un autre site", http.MethodDelete, "https://evil.example", "", http.StatusForbidden},
		{"Origin null (iframe sandbox)", http.MethodPost, "null", "", http.StatusForbidden},
		{"sans Origin mais cross-site", http.MethodPost, "", "cross-site", http.StatusForbidden},
		{"client non navigateur", http.MethodPost, "", "", http.StatusOK},
		{"même origine que l'API (Swagger UI)", http.MethodPost, "http://example.com", "same-origin", http.StatusOK},
		{"lecture depuis un autre site", http.MethodGet, "https://evil.example", "cross-site", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/ping", strings.NewReader(""))
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.fetchSite != "" {
				req.Header.Set("Sec-Fetch-Site", tc.fetchSite)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("attendu %d, reçu %d", tc.want, w.Code)
			}
		})
	}
}
