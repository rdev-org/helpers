package jwt

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"log"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtKey []byte

func SetJWTKey(key string) {
	jwtKey = []byte(key)
}

func GenerateToken(userID uuid.UUID) (string, error) {
	if userID == uuid.Nil() {
		return "", fmt.Errorf("user id is empty")
	}

	if jwtKey == nil {
		return "", fmt.Errorf("JWT KEY is empty")
	}

	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}

func ComparePassword(inputPassword, savedPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(savedPassword), []byte(inputPassword))
}

func HashPassword(password string) string {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[HashPassword]: failed to encrypt password: %v", err)
		return ""
	}

	return string(passwordHash)
}

func GenerateSecureToken() (string, string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", "", err
	}
	rawToken := hex.EncodeToString(bytes)

	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])

	return rawToken, tokenHash, nil
}

func VerifyToken(rawToken string, storedTokenHash string) bool {
	hash := sha256.Sum256([]byte(rawToken))
	computedHash := hex.EncodeToString(hash[:])

	return subtle.ConstantTimeCompare([]byte(computedHash), []byte(storedTokenHash)) == 1
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	return tokenHash
}
