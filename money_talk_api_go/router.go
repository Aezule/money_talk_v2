package main

import (
	"os"

	"github.com/aezule/money_talk_Go/transactions"
	"github.com/gin-gonic/gin"
)

const defaultPort = "8080"

// serverPort renvoie le port d'écoute (variable PORT, 8080 par défaut).
func serverPort() string {
	if port := os.Getenv("PORT"); port != "" {
		return port
	}
	return defaultPort
}

// setupRouter déclare toutes les routes de l'API.
func setupRouter() *gin.Engine {
	r := gin.Default()
	r.GET("/transactions", transactions.GetTransactions)
	r.GET("/transactions/:id", transactions.GetTransactionByID)
	return r
}
