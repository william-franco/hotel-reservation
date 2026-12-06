package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/william-franco/hotel-reservation/internal/config"
	"github.com/william-franco/hotel-reservation/internal/dto"
	"github.com/william-franco/hotel-reservation/internal/service"
)

type contextKey int

const (
	principalIDKey  contextKey = 1
	principalRoleKey contextKey = 2
)

// PrincipalIDFromContext returns JWT subject id.
func PrincipalIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(principalIDKey).(int64)
	return id, ok
}

// AdminIDFromContext returns admin id when role is admin.
func AdminIDFromContext(ctx context.Context) (int64, bool) {
	if role, ok := ctx.Value(principalRoleKey).(string); !ok || role != service.RoleAdmin {
		return 0, false
	}
	return PrincipalIDFromContext(ctx)
}

// ClientIDFromContext returns client id when role is client.
func ClientIDFromContext(ctx context.Context) (int64, bool) {
	if role, ok := ctx.Value(principalRoleKey).(string); !ok || role != service.RoleClient {
		return 0, false
	}
	return PrincipalIDFromContext(ctx)
}

// RequireRole validates Bearer token and role claim.
func RequireRole(wantRole string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, role, err := parseBearer(r)
			if err != nil {
				writeAuthError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			if role != wantRole {
				writeAuthError(w, http.StatusForbidden, "forbidden")
				return
			}
			ctx := context.WithValue(r.Context(), principalIDKey, id)
			ctx = context.WithValue(ctx, principalRoleKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAdmin validates admin JWT.
func RequireAdmin() func(http.Handler) http.Handler {
	return RequireRole(service.RoleAdmin)
}

// RequireClient validates client JWT.
func RequireClient() func(http.Handler) http.Handler {
	return RequireRole(service.RoleClient)
}

func parseBearer(r *http.Request) (int64, string, error) {
	secret := config.JWTSecret()
	if secret == "" {
		return 0, "", fmt.Errorf("no secret")
	}
	auth := r.Header.Get("Authorization")
	if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
		return 0, "", fmt.Errorf("no bearer")
	}
	tokenStr := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return 0, "", err
	}
	sub, _ := claims.GetSubject()
	var id int64
	if _, err := fmt.Sscan(sub, &id); err != nil || id <= 0 {
		return 0, "", fmt.Errorf("bad sub")
	}
	role, _ := claims["role"].(string)
	if role == "" {
		return 0, "", fmt.Errorf("no role")
	}
	return id, role, nil
}

func writeAuthError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(dto.ErrorResponse{Error: msg})
}