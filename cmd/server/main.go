package main

import (
	"log"
	"net/http"
	"user-auth-service/internal/config"
	"user-auth-service/internal/handlers"
)

func main() {
	mux := http.NewServeMux()
	config.ConnectDB()
	mux.HandleFunc("/login", handlers.LoginHandler)

	log.Println("Starting server on :8765")
	log.Fatal(http.ListenAndServe(":8765", mux))
}
