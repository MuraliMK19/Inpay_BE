package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"user-auth-service/internal/config"
	"user-auth-service/internal/models"
)

var db *sql.DB

func GetTransactions(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userid").(string)

	// Querying the BIGINT amount
	rows, err := config.DB.Query(`
        SELECT id, sender_id, receiver_id, amount, type, description, created_at 
        FROM transactions 
        WHERE sender_id=$1 OR receiver_id=$1 
        ORDER BY created_at DESC`, userID)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var transactions []models.Transaction = []models.Transaction{} // Initialize as empty slice, not nil
	for rows.Next() {
		var t models.Transaction
		err := rows.Scan(&t.ID, &t.SenderID, &t.ReceiverID, &t.Amount, &t.Type, &t.Description, &t.CreatedAt)
		if err != nil {
			continue
		}
		transactions = append(transactions, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}
