package main

import (
	"os"

	"github.com/aezule/money_talk_Go/auth"
	"github.com/aezule/money_talk_Go/middleware"
	"github.com/aezule/money_talk_Go/transactions"
	"github.com/gin-gonic/gin"
)

const (
	defaultPort           = "8080"
	defaultAllowedOrigins = "http://localhost:5173"
	maxBodyBytes          = 1 << 20
)

// envOr renvoie la variable d'environnement name, ou fallback si elle est vide.
func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// serverPort renvoie le port d'écoute (variable PORT, 8080 par défaut).
func serverPort() string {
	return envOr("PORT", defaultPort)
}

// allowedOrigins renvoie les origines CORS autorisées (CORS_ALLOWED_ORIGINS, séparées par des virgules).
func allowedOrigins() []string {
	return middleware.ParseOrigins(envOr("CORS_ALLOWED_ORIGINS", defaultAllowedOrigins))
}

// setupRouter déclare toutes les routes de l'API derrière les protections HTTP communes.
// Seuls /docs, /openapi.yaml et /auth/register|login|logout sont publics : le reste exige
// une session (auth.RequireAuth).
func setupRouter(store transactions.Store, accounts auth.Store) *gin.Engine {
	origins := allowedOrigins()
	r := gin.New()
	if err := r.SetTrustedProxies(nil); err != nil {
		panic(err)
	}
	r.Use(
		gin.Logger(),
		gin.Recovery(),
		middleware.SecurityHeaders(),
		middleware.CORS(origins),
		middleware.CheckOrigin(origins),
		middleware.RequireJSON(),
		middleware.LimitBody(maxBodyBytes),
	)
	registerDocs(r)

	authHandler := auth.NewHandler(accounts, auth.Config{})
	protected := r.Group("/", authHandler.RequireAuth())
	authHandler.Register(r, protected)
	transactions.NewHandler(store).Register(protected)
	return r
}
