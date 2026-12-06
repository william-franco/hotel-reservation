package config

import (
	"os"
	"strings"
)

// IsDevelopment reports whether APP_ENV is development.
func IsDevelopment() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "development")
}

// DBPath returns the SQLite file path.
func DBPath() string {
	if p := strings.TrimSpace(os.Getenv("DB_PATH")); p != "" {
		return p
	}
	return "./data/hotel-reservation.db"
}

// JWTSecret returns the signing secret (dev default only in development).
func JWTSecret() string {
	if s := strings.TrimSpace(os.Getenv("JWT_SECRET")); s != "" {
		return s
	}
	if IsDevelopment() {
		return "dev-jwt-secret-change-me"
	}
	return ""
}

// AdminEmail returns bootstrap admin email.
func AdminEmail() string {
	if s := strings.TrimSpace(os.Getenv("ADMIN_EMAIL")); s != "" {
		return s
	}
	if IsDevelopment() {
		return "admin@example.com"
	}
	return ""
}

// AdminPassword returns bootstrap admin password.
func AdminPassword() string {
	if s := os.Getenv("ADMIN_PASSWORD"); s != "" {
		return s
	}
	if IsDevelopment() {
		return "admin123456"
	}
	return ""
}
