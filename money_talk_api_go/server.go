package main

func whenServerStarting(port string) {
	println("-----------------------------")
	println("Starting server on port " + port + "...")
	println("-----------------------------")

	println("Available endpoints:")
	println("GET /transactions - Get all transactions")
	println("GET /transactions/:id - Get a transaction by ID")
	println("-----------------------------")
}

func main() {
	r := setupRouter()
	port := serverPort()
	whenServerStarting(port)
	if err := r.Run(":" + port); err != nil {
		panic(err)
	}
}
