package handlers

import (
	"encoding/json"
	"net/http"
	"user-auth-service/internal/models"
	"user-auth-service/internal/services"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if !services.ValidateUser(req.Userid, req.Password) {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	resp := models.LoginResponse{
		Token: "dummy-jwt-token",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
