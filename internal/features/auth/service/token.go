package service

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/william-franco/hotel-reservation/internal/common/config"
)

const (
	RoleAdmin  = "admin"
	RoleClient = "client"
)

func issueToken(id int64, role string, now time.Time) (string, error) {
	secret := config.JWTSecret()
	if secret == "" {
		return "", fmt.Errorf("jwt secret not set")
	}
	claims := jwt.MapClaims{
		"sub":  fmt.Sprintf("%d", id),
		"role": role,
		"exp":  now.Add(24 * time.Hour).Unix(),
		"iat":  now.Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}
