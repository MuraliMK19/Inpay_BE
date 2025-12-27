package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"user-auth-service/internal/models"
)

// Define the response struct here
type BalanceResponse struct {
	Balance  float64 `json:"balance"`
	Currency string  `json:"currency"`
}

func GetBalance(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Ensure this variable matches what you use in the query below
		userID, ok := r.Context().Value("userid").(string)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		var b models.BalanceResponse

		// We JOIN users and accounts to find the balance by the login name (e.g. '1001')
		query := `
            SELECT a.balance, a.currency 
            FROM accounts a
            JOIN users u ON a.userid = u.id
            WHERE u.userid = $1
        `

		// Use 'userID' here
		err := db.QueryRow(query, userID).Scan(&b.Balance, &b.Currency)

		if err != nil {
			// This logs the actual error to your terminal for debugging
			log.Printf("Database error for user %s: %v", userID, err)
			http.Error(w, "Account not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(b)
	}
}
