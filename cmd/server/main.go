package main

import (
	"database/sql"
	"log"
	"net/http"
	"user-auth-service/internal/config"
	"user-auth-service/internal/handlers"
	"user-auth-service/internal/middleware" // Ensure your middleware is in a package

	"github.com/gorilla/mux" // Change this to gorilla mux
)

var db *sql.DB

func main() {
	// 1. Initialize Gorilla Mux
	r := mux.NewRouter()

	// 2. Connect DB
	config.ConnectDB()

	// 3. Public Routes
	r.HandleFunc("/api/login", handlers.LoginHandler).Methods("POST")

	// 4. Protected Routes (Authenticated)
	// Create a subrouter for protected paths
	api := r.PathPrefix("/api").Subrouter()

	// Apply your middleware to this subrouter only
	api.Use(middleware.AuthMiddleware)

	// Register handlers on the 'api' subrouter
	// Note: These will now be /api/balance and /api/transactions
	api.HandleFunc("/balance", handlers.GetBalance(config.DB)).Methods("GET")
	api.HandleFunc("/transactions", handlers.GetTransactions).Methods("GET")
	// api.HandleFunc("/transfer", handlers.SendMoney).Methods("POST")

	log.Println("Starting server on :8765")
	log.Fatal(http.ListenAndServe(":8765", r))
}
