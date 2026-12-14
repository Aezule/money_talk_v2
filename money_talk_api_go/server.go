package main

import (
	"context"
	"time"

	"github.com/aezule/money_talk_Go/auth"
	mongoConnect "github.com/aezule/money_talk_Go/repository/mongo"
	"github.com/aezule/money_talk_Go/transactions"
)

const databaseName = "moneytalks"

func main() {
	client, err := mongoConnect.ConnectToMongoDB()
	if err != nil {
		panic(err)
	}
	db := client.Database(databaseName)
	accounts := auth.NewMongoStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := accounts.EnsureIndexes(ctx); err != nil {
		println("warning: index creation failed: " + err.Error())
	}
	cancel()
	store := transactions.NewMongoStore(db.Collection("transactions"))

	port := serverPort()
	println("Starting server on port " + port + " (routes : voir openapi.yaml)")
	if err := setupRouter(store, accounts).Run(":" + port); err != nil {
		panic(err)
	}
}
