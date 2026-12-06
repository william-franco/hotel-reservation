package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	appmiddleware "github.com/william-franco/hotel-reservation/internal/middleware"
	"github.com/william-franco/hotel-reservation/internal/dto"
	"github.com/william-franco/hotel-reservation/internal/service"
	"github.com/william-franco/hotel-reservation/internal/store"
)

type ReservationsHandler struct {
	svc *service.ReservationsService
}

func NewReservationsHandler(svc *service.ReservationsService) *ReservationsHandler {
	return &ReservationsHandler{svc: svc}
}

// GetByID handles GET /api/v1/reservations/{id}.
//
// @Summary      Get reservation by ID
// @Tags         reservations
// @Produce      json
// @Param        id   path  int  true  "Reservation ID"
// @Success      200  {object}  dto.ReservationResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Router       /reservations/{id} [get]
func (h *ReservationsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	resp, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "reservation not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// Create handles POST /api/v1/reservations.
//
// @Summary      Book a room
// @Description  Requires client JWT; check_out is exclusive
// @Tags         reservations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body  dto.CreateReservationRequest  true  "Reservation"
// @Success      201  {object}  dto.ReservationResponse
// @Failure      409  {object}  dto.ErrorResponse
// @Router       /reservations [post]
func (h *ReservationsHandler) Create(w http.ResponseWriter, r *http.Request) {
	clientID, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req dto.CreateReservationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Create(r.Context(), clientID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, "invalid input")
		case errors.Is(err, store.ErrNotFound):
			writeError(w, http.StatusNotFound, "room not found")
		case errors.Is(err, store.ErrConflict):
			writeError(w, http.StatusConflict, "dates unavailable")
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}