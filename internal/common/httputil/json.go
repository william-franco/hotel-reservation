package httputil

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse is a generic API error body.
type ErrorResponse struct {
	Error string `json:"error" example:"invalid request"`
}

// WriteError sends a JSON error response.
func WriteError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(ErrorResponse{Error: msg})
}

// WriteJSON sends a JSON response.
func WriteJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
