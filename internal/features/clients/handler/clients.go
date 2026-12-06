package handler

import (
	"net/http"
	"strconv"

	"github.com/william-franco/hotel-reservation/internal/common/httputil"
	appmiddleware "github.com/william-franco/hotel-reservation/internal/common/middleware"
	"github.com/william-franco/hotel-reservation/internal/features/clients/dto"
	clientsservice "github.com/william-franco/hotel-reservation/internal/features/clients/service"
	reservationsdto "github.com/william-franco/hotel-reservation/internal/features/reservations/dto"
	reservationsservice "github.com/william-franco/hotel-reservation/internal/features/reservations/service"
)

var (
	_ dto.ClientProfileResponse
	_ reservationsdto.ReservationListResponse
)

// ClientsHandler serves client profile and reservation history.
type ClientsHandler struct {
	clients      *clientsservice.ClientsService
	reservations *reservationsservice.ReservationsService
}

// NewClientsHandler returns ClientsHandler.
func NewClientsHandler(clients *clientsservice.ClientsService, reservations *reservationsservice.ReservationsService) *ClientsHandler {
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
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	resp, err := h.clients.Me(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// MyReservations handles GET /api/v1/clients/me/reservations.
//
// @Summary      Reservation history
// @Tags         clients
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  reservationsdto.ReservationListResponse
// @Router       /clients/me/reservations [get]
func (h *ClientsHandler) MyReservations(w http.ResponseWriter, r *http.Request) {
	id, ok := appmiddleware.ClientIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	resp, err := h.reservations.ListByClient(r.Context(), id, limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}
