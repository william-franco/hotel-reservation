package handler

import (
	"encoding/json"
	"errors"
	"github.com/william-franco/hotel-reservation/internal/common/httputil"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	appmiddleware "github.com/william-franco/hotel-reservation/internal/common/middleware"
	"github.com/william-franco/hotel-reservation/internal/features/reservations/dto"
	"github.com/william-franco/hotel-reservation/internal/features/reservations/service"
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
// @Failure      404  {object}  httputil.ErrorResponse
// @Router       /reservations/{id} [get]
func (h *ReservationsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	resp, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "reservation not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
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
// @Failure      409  {object}  httputil.ErrorResponse
// @Router       /reservations [post]
func (h *ReservationsHandler) Create(w http.ResponseWriter, r *http.Request) {
	clientID, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req dto.CreateReservationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Create(r.Context(), clientID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			httputil.WriteError(w, http.StatusBadRequest, "invalid input")
		case errors.Is(err, database.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "room not found")
		case errors.Is(err, database.ErrConflict):
			httputil.WriteError(w, http.StatusConflict, "dates unavailable")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, resp)
}
