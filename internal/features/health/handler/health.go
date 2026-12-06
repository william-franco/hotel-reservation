package handler

import (
	"net/http"

	"github.com/william-franco/hotel-reservation/internal/common/httputil"
	"github.com/william-franco/hotel-reservation/internal/features/health/dto"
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
	httputil.WriteJSON(w, http.StatusOK, dto.HealthResponse{Status: "ok"})
}
