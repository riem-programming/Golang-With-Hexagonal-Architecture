package main

import (
	"log"
	"net/http"
)


func main() {
	// Composer
	// userAdapter := Compose()
	userAdapter := ComposeMock()

	// Create o router
	router := CreateRouter(userAdapter)

	// Start the server
	server := &http.Server{
		Addr: ":8080",
		Handler: router,
	}

	log.Println("Server listening on port 8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server error",err)
	}
}