package middleware

import (
	"context"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"strings"
)

// AuthMiddleware validates the JWT and injects the user_id into the context
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Get the Authorization header (Format: Bearer <token>)
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header missing", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// 2. Parse and Validate the Token
		// Replace "your_secret_key" with the same key you used in LoginHandler
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte("my_super_secret_key"), nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// 3. Extract the User ID from claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Invalid token claims", http.StatusUnauthorized)
			return
		}

		// Note: In your DB it's an INT, so ensure your JWT stores it correctly
		userID := claims["userid"].(string)

		// 4. Inject into Context
		ctx := context.WithValue(r.Context(), "userid", userID)

		// 5. Move to the next handler (GetBalance)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
