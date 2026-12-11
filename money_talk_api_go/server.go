package main

import (
	mongoConnect "github.com/aezule/money_talk_Go/repository/mongo"
	"github.com/aezule/money_talk_Go/transactions"
)

const databaseName = "moneytalks"

func main() {
	client, err := mongoConnect.ConnectToMongoDB()
	if err != nil {
		panic(err)
	}
	store := transactions.NewMongoStore(client.Database(databaseName).Collection("transactions"))

	port := serverPort()
	println("Starting server on port " + port + " (routes : voir openapi.yaml)")
	if err := setupRouter(store).Run(":" + port); err != nil {
		panic(err)
	}
}
