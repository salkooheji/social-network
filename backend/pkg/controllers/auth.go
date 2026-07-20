package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"socialNetwork/pkg/models"
	"socialNetwork/pkg/services"
	"strings"
	"time"
)

// Register handles the user registration
func Register(w http.ResponseWriter, r *http.Request) {
	var user models.User
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&user); err != nil {
		http.Error(w, fmt.Sprintf("Error decoding request body: %s", err.Error()), http.StatusBadRequest)
		return
	}

	// Optional: trim inputs
	user.Email = strings.TrimSpace(user.Email)
	user.FirstName = strings.TrimSpace(user.FirstName)
	user.LastName = strings.TrimSpace(user.LastName)

	if err := services.RegisterUser(&user); err != nil {
		http.Error(w, fmt.Sprintf("Error registering user: %s", err.Error()), http.StatusBadRequest)
		return
	}

	// create a session for the user (7 days)
	_, err := services.CreateSession(w, r, user.ID, 7*24*time.Hour)
	if err != nil {
		http.Error(w, "Could not create session", http.StatusInternalServerError)
		return
	}

	// Maintain compatibility (SetCurrentToken can write sessions if needed)
	_ = services.SetCurrentToken(user.ID, "")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"user": map[string]interface{}{
			"id":        user.ID,
			"email":     user.Email,
			"firstName": user.FirstName,
			"lastName":  user.LastName,
		},
		"message": "User registered and logged in",
	})
}

// Login authenticates and creates a session cookie
func Login(w http.ResponseWriter, r *http.Request) {
	var creds struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&creds); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request format: %s", err.Error()), http.StatusBadRequest)
		return
	}

	// Authenticate user (services.Login should return *models.User or error)
	user, err := services.Login(creds.Email, creds.Password)
	if err != nil {
		http.Error(w, fmt.Sprintf("Authentication failed: %s", err.Error()), http.StatusUnauthorized)
		return
	}

	// 🚨 Delete all old sessions for this user
	_ = services.DeleteSessionsForUser(user.ID)

	// Create server-side session (cookie set)
	sessionToken, err := services.CreateSession(w, r, user.ID, 7*24*time.Hour)
	if err != nil {
		http.Error(w, "could not create session", http.StatusInternalServerError)
		return
	}

	// Compatibility: optionally persist as current_token in users table if other code reads it
	_ = services.SetCurrentToken(user.ID, sessionToken)

	// Return the complete profile so the client has avatar, dob, bio, etc.
	fullUser, ferr := services.GetUserByID(user.ID)
	if ferr != nil {
		fullUser = user
	}
	fullUser.Password = ""

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user":    fullUser,
		"message": "Login successful",
	})
}


// Logout handles user logout by removing the session cookie and deleting session from DB
func Logout(w http.ResponseWriter, r *http.Request) {
	// Try to read cookie (may be absent)
	c, err := r.Cookie(services.SessionCookieName)
	if err == nil {
		_ = services.DeleteSessionByToken(c.Value)
		// expire cookie
		http.SetCookie(w, &http.Cookie{
			Name:     services.SessionCookieName,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   r.TLS != nil,
			SameSite: http.SameSiteLaxMode,
		})
	}

	// Also clear SetCurrentToken compatibility (if stored)
	userID, _ := r.Context().Value("userID").(int)
	if userID != 0 {
		_ = services.SetCurrentToken(userID, "")
		// optional: remove all user sessions
		_ = services.DeleteSessionsForUser(userID)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Logged out successfully",
	})
}

// GetCurrentUser retrieves the details of the currently authenticated user
func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("userID").(int)
	if !ok || userID == 0 {
		http.Error(w, "Could not retrieve user ID", http.StatusUnauthorized)
		return
	}

	user, err := services.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
