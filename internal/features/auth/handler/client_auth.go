package handler

import (
	"encoding/json"
	"errors"
	"github.com/william-franco/hotel-reservation/internal/common/httputil"
	"net/http"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	"github.com/william-franco/hotel-reservation/internal/features/auth/dto"
	"github.com/william-franco/hotel-reservation/internal/features/auth/service"
)

// ClientAuthHandler serves client auth.
type ClientAuthHandler struct {
	svc *service.ClientAuthService
}

// NewClientAuthHandler returns ClientAuthHandler.
func NewClientAuthHandler(svc *service.ClientAuthService) *ClientAuthHandler {
	return &ClientAuthHandler{svc: svc}
}

// Register handles POST /api/v1/auth/client/register.
//
// @Summary      Client register
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body  dto.ClientRegisterRequest  true  "Registration"
// @Success      201   {object}  dto.AuthResponse
// @Router       /auth/client/register [post]
func (h *ClientAuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.ClientRegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Register(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			httputil.WriteError(w, http.StatusBadRequest, "invalid input")
		case errors.Is(err, database.ErrConflict):
			httputil.WriteError(w, http.StatusConflict, "email already registered")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, resp)
}

// Login handles POST /api/v1/auth/client/login.
//
// @Summary      Client login
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body  dto.LoginRequest  true  "Credentials"
// @Success      200   {object}  dto.AuthResponse
// @Router       /auth/client/login [post]
func (h *ClientAuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Login(r.Context(), req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			httputil.WriteError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}
