// Package middleware regroupe les protections HTTP communes à toutes les routes de l'API.
package middleware

import (
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	allowedMethods = "GET, POST, PUT, DELETE, OPTIONS"
	allowedHeaders = "Content-Type, Authorization"
)

var preflightMaxAge = strconv.Itoa(int((10 * time.Minute).Seconds()))

// SecurityHeaders ajoute les en-têtes de durcissement. L'API ne sert que du JSON : la CSP
// interdit tout chargement de ressource et tout encadrement de la réponse.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Next()
	}
}

// CORS n'autorise que les origines listées (pas de joker). Une origine inconnue ne reçoit
// aucun en-tête CORS : le navigateur bloque alors la réponse.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[origin] = true
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		c.Writer.Header().Add("Vary", "Origin")
		if origin == "" || !allowed[origin] {
			if c.Request.Method == http.MethodOptions && origin != "" {
				c.AbortWithStatus(http.StatusForbidden)
				return
			}
			c.Next()
			return
		}
		h := c.Writer.Header()
		h.Set("Access-Control-Allow-Origin", origin)
		if c.Request.Method == http.MethodOptions {
			h.Set("Access-Control-Allow-Methods", allowedMethods)
			h.Set("Access-Control-Allow-Headers", allowedHeaders)
			h.Set("Access-Control-Max-Age", preflightMaxAge)
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// RequireJSON refuse (415) les écritures dont le corps n'est pas déclaré en JSON. Un
// formulaire HTML ne peut pas envoyer application/json : c'est une barrière CSRF, et une
// requête cross-origin en JSON déclenche obligatoirement un preflight CORS.
func RequireJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
			if err != nil || mediaType != "application/json" {
				c.AbortWithStatusJSON(http.StatusUnsupportedMediaType, gin.H{
					"statusCode": http.StatusUnsupportedMediaType,
					"message":    "content type must be application/json",
				})
				return
			}
		}
		c.Next()
	}
}

// CheckOrigin refuse (403) toute requête d'écriture émise depuis une page d'un autre site.
// Le navigateur envoie toujours l'en-tête Origin sur un POST/PUT/DELETE : seule une origine de
// la liste blanche (ou l'API elle-même, ex. Swagger UI) est admise. Sans Origin (client non navigateur), Sec-Fetch-Site sert de repli.
// C'est la défense CSRF en profondeur, en plus du cookie SameSite=Strict et de RequireJSON.
func CheckOrigin(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[origin] = true
	}
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		origin := c.GetHeader("Origin")
		crossSite := c.GetHeader("Sec-Fetch-Site") == "cross-site"
		if (origin != "" && !allowed[origin] && !sameHost(origin, c.Request.Host)) || (origin == "" && crossSite) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"statusCode": http.StatusForbidden,
				"message":    "cross-origin request refused",
			})
			return
		}
		c.Next()
	}
}

// sameHost indique si l'origine désigne l'hôte qui reçoit la requête (requête same-origin).
func sameHost(origin, host string) bool {
	u, err := url.Parse(origin)
	return err == nil && u.Host != "" && u.Host == host
}

// LimitBody plafonne la taille des corps de requête : 413 d'emblée si Content-Length dépasse
// la limite, et lecture coupée à maxBytes sinon (corps envoyé en chunked).
func LimitBody(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
				"statusCode": http.StatusRequestEntityTooLarge,
				"message":    "request body too large",
			})
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

// ParseOrigins découpe une liste d'origines séparées par des virgules.
func ParseOrigins(raw string) []string {
	var origins []string
	for _, origin := range strings.Split(raw, ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			origins = append(origins, strings.TrimSuffix(origin, "/"))
		}
	}
	return origins
}
