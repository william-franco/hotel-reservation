package handler

import (
	"encoding/json"
	"errors"
	"github.com/william-franco/hotel-reservation/internal/common/httputil"
	"net/http"

	"github.com/william-franco/hotel-reservation/internal/features/auth/dto"
	"github.com/william-franco/hotel-reservation/internal/features/auth/service"
)

// AdminAuthHandler serves admin login.
type AdminAuthHandler struct {
	svc *service.AdminAuthService
}

// NewAdminAuthHandler returns AdminAuthHandler.
func NewAdminAuthHandler(svc *service.AdminAuthService) *AdminAuthHandler {
	return &AdminAuthHandler{svc: svc}
}

// Login handles POST /api/v1/auth/admin/login.
//
// @Summary      Admin login
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body  dto.LoginRequest  true  "Credentials"
// @Success      200   {object}  dto.AuthResponse
// @Failure      401   {object}  httputil.ErrorResponse
// @Router       /auth/admin/login [post]
func (h *AdminAuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Login(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) || errors.Is(err, service.ErrInvalidInput) {
			httputil.WriteError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}
