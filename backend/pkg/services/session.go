package services

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"socialNetwork/pkg/db"
)

// Keep cookie name "token" to be compatible with existing frontend & code.
const SessionCookieName = "token"

// generateToken returns a secure random hex string of n bytes.
func generateToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CreateSession creates a DB session row and sets cookie on response.
// duration: e.g. 7*24*time.Hour
func CreateSession(w http.ResponseWriter, r *http.Request, userID int, duration time.Duration) (string, error) {
	token, err := generateToken(32)
	if err != nil {
		return "", err
	}
	expiresAt := time.Now().Add(duration).Format(time.RFC3339)

	_, err = db.DB.Exec(
		`INSERT INTO sessions (token, user_id, expires_at, user_agent, ip_address) VALUES (?, ?, ?, ?, ?)`,
		token, userID, expiresAt, r.UserAgent(), r.RemoteAddr,
	)
	if err != nil {
		return "", err
	}

	isSecure := r.TLS != nil
	cookie := &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  time.Now().Add(duration),
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(duration.Seconds()),
	}
	http.SetCookie(w, cookie)
	return token, nil
}

// GetUserIDFromRequest reads the session cookie, validates it against the DB,
// deletes expired sessions and returns the userID if valid.
func GetUserIDFromRequest(r *http.Request) (int, error) {
	c, err := r.Cookie(SessionCookieName)
	if err != nil {
		return 0, errors.New("missing session cookie")
	}
	token := c.Value

	var userID int
	var expiresStr string
	err = db.DB.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE token = ?`, token).Scan(&userID, &expiresStr)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, errors.New("invalid session")
		}
		return 0, err
	}
	expiresAt, err := time.Parse(time.RFC3339, expiresStr)
	if err != nil {
		// malformed expiry stored — treat as invalid
		_, _ = db.DB.Exec(`DELETE FROM sessions WHERE token = ?`, token)
		return 0, errors.New("invalid session metadata")
	}
	if time.Now().After(expiresAt) {
		// expired — remove it
		_, _ = db.DB.Exec(`DELETE FROM sessions WHERE token = ?`, token)
		return 0, errors.New("session expired")
	}
	return userID, nil
}

// ValidateTokenString checks a token string directly and returns the userID.
// Useful if other code still passes token string (compatibility).
func ValidateTokenString(token string) (int, error) {
	if token == "" {
		return 0, errors.New("missing token")
	}
	var userID int
	var expiresStr string
	err := db.DB.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE token = ?`, token).Scan(&userID, &expiresStr)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, errors.New("invalid token")
		}
		return 0, err
	}
	expiresAt, err := time.Parse(time.RFC3339, expiresStr)
	if err != nil {
		return 0, errors.New("invalid token")
	}
	if time.Now().After(expiresAt) {
		_, _ = db.DB.Exec(`DELETE FROM sessions WHERE token = ?`, token)
		return 0, errors.New("token expired")
	}
	return userID, nil
}

// DeleteSessionByToken removes the session row (use on logout)
func DeleteSessionByToken(token string) error {
	_, err := db.DB.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}

// DeleteSessionsForUser deletes all sessions for a user (force logout everywhere)
func DeleteSessionsForUser(userID int) error {
	_, err := db.DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}
