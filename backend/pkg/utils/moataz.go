package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

var jwtKey = []byte(os.Getenv("JWT_SECRET"))

type Claims struct {
	UserID int `json:"userId"`
	ExpiresAt int64 `json:"expiresAt"`
}

func GenerateToken(userID int) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour).Unix()
	data := strconv.Itoa(userID) + ":" + strconv.FormatInt(expirationTime, 10)
	hmacSig := computeHMAC(data, jwtKey)

	token := data + ":" + hmacSig
	return token, nil
}

func ValidateToken(tokenString string) (*Claims, error) {
	parts := strings.Split(tokenString, ":")
	if len(parts) != 3 {
		return nil, errors.New("invalid token format")
	}

	userIDStr := parts[0]
	expiresAtStr := parts[1]
	signature := parts[2]

	data := userIDStr + ":" + expiresAtStr
	expectedSig := computeHMAC(data, jwtKey)

	if !hmac.Equal([]byte(signature), []byte(expectedSig)) {
		return nil, errors.New("invalid token signature")
	}

	expiresAt, err := strconv.ParseInt(expiresAtStr, 10, 64)
	if err != nil {
		return nil, errors.New("invalid expiration timestamp")
	}

	if time.Now().Unix() > expiresAt {
		return nil, errors.New("token expired")
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return nil, errors.New("invalid user ID in token")
	}

	return &Claims{
		UserID: userID,
		ExpiresAt: expiresAt,
	}, nil
}

func computeHMAC(data string, key []byte) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}
