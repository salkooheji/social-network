package middleware

import (
	"context"
	"net/http"

	"socialNetwork/pkg/services"
)

// Note: use the raw string key "userID" to stay compatible with existing code
// that reads r.Context().Value("userID").
const userIDContextKey = "userID"

// AuthMiddleware checks for a valid server-side session and injects userID into context.
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := services.GetUserIDFromRequest(r)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), userIDContextKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// ValidateToken is retained to support call sites that pass a token string.
// It checks the sessions table for the token and returns userID (or error).
func ValidateToken(tokenString string) (int, error) {
	return services.ValidateTokenString(tokenString)
}
