package handler

import (
	"net/http"
	"strconv"

	appmiddleware "github.com/william-franco/hotel-reservation/internal/middleware"
	"github.com/william-franco/hotel-reservation/internal/dto"
	"github.com/william-franco/hotel-reservation/internal/service"
)

var _ dto.ClientProfileResponse
var _ dto.ReservationListResponse

type ClientsHandler struct {
	clients      *service.ClientsService
	reservations *service.ReservationsService
}

func NewClientsHandler(clients *service.ClientsService, reservations *service.ReservationsService) *ClientsHandler {
	return &ClientsHandler{clients: clients, reservations: reservations}
}

// Me handles GET /api/v1/clients/me.
//
// @Summary      Client profile
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.ClientProfileResponse
// @Router       /clients/me [get]
func (h *ClientsHandler) Me(w http.ResponseWriter, r *http.Request) {
	id, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	resp, err := h.clients.Me(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// MyReservations handles GET /api/v1/clients/me/reservations.
//
// @Summary      Reservation history
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.ReservationListResponse
// @Router       /clients/me/reservations [get]
func (h *ClientsHandler) MyReservations(w http.ResponseWriter, r *http.Request) {
	id, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	resp, err := h.reservations.ListByClient(r.Context(), id, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}