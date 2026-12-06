package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/go-chi/cors"

	"github.com/william-franco/hotel-reservation/internal/common/config"
)

func parseOrigins(s string) []string {
	parts := strings.Split(s, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			origins = append(origins, p)
		}
	}
	return origins
}

// CORS returns Chi CORS middleware.
func CORS() func(http.Handler) http.Handler {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	headers := []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"}
	if config.IsDevelopment() {
		return cors.Handler(cors.Options{
			AllowedOrigins: []string{"*"}, AllowedMethods: methods, AllowedHeaders: headers,
			AllowCredentials: false, MaxAge: 300,
		})
	}
	return cors.Handler(cors.Options{
		AllowedOrigins: parseOrigins(os.Getenv("CORS_ALLOWED_ORIGINS")),
		AllowedMethods: methods, AllowedHeaders: headers,
		AllowCredentials: false, MaxAge: 300,
	})
}
