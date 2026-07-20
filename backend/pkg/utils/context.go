package utils

import (
	"fmt"
	"net/http"
)

// GetUserIDFromContext retrieves user ID from request context
func GetUserIDFromContext(r *http.Request) (int, error) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok {
		return 0, fmt.Errorf("user ID not found in context")
	}
	return userID, nil
}