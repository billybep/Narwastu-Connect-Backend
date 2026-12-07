package auth

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AdminClaims struct {
	AdminID uint   `json:"admin_id"`
	Email   string `json:"email"`
	Role    string `json:"role"`
	jwt.RegisteredClaims
}

// ValidateJWTSecrets ensures required JWT signing secrets are configured at startup.
func ValidateJWTSecrets() error {
	if strings.TrimSpace(os.Getenv("JWT_SECRET")) == "" {
		return errors.New("JWT_SECRET environment variable is required")
	}
	if strings.TrimSpace(os.Getenv("JWT_ADMIN_SECRET")) == "" {
		return errors.New("JWT_ADMIN_SECRET environment variable is required")
	}
	return nil
}

func getAdminSecret() ([]byte, error) {
	secret := os.Getenv("JWT_ADMIN_SECRET")
	if strings.TrimSpace(secret) == "" {
		return nil, errors.New("JWT_ADMIN_SECRET is not configured")
	}
	return []byte(secret), nil
}

// ✅ Generate Token untuk Admin Dashboard
func GenerateAdminToken(id uint, email string, role string, ttl time.Duration) (string, error) {
	secret, err := getAdminSecret()
	if err != nil {
		return "", err
	}

	claims := AdminClaims{
		AdminID: id,
		Email:   email,
		Role:    role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			Subject:   "admin_dashboard",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

// ✅ Parse Token
func ParseAdminToken(tokenStr string) (*AdminClaims, error) {
	secret, err := getAdminSecret()
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(
		tokenStr,
		&AdminClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*AdminClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
