package handler

import (
	"encoding/json"
	"net/http"

	"github.com/william-franco/hotel-reservation/internal/dto"
)

// HealthHandler serves liveness checks.
type HealthHandler struct{}

// Get handles GET /health.
//
// @Summary      Liveness check
// @Description  Returns API health status
// @Tags         health
// @Produce      json
// @Success      200  {object}  dto.HealthResponse
// @Router       /health [get]
func (h *HealthHandler) Get(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(dto.HealthResponse{Status: "ok"})
}