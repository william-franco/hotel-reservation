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
	"github.com/william-franco/hotel-reservation/internal/features/rooms/dto"
	"github.com/william-franco/hotel-reservation/internal/features/rooms/service"
)

type RoomsHandler struct {
	svc *service.RoomsService
}

func NewRoomsHandler(svc *service.RoomsService) *RoomsHandler {
	return &RoomsHandler{svc: svc}
}

// List handles GET /api/v1/rooms.
//
// @Summary      List rooms
// @Description  Public room catalog
// @Tags         rooms
// @Produce      json
// @Param        limit   query  int  false  "Limit"   default(20)
// @Param        offset  query  int  false  "Offset"  default(0)
// @Success      200  {object}  dto.RoomListResponse
// @Router       /rooms [get]
func (h *RoomsHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	resp, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// GetByID handles GET /api/v1/rooms/{id}.
//
// @Summary      Get room by ID
// @Tags         rooms
// @Produce      json
// @Param        id   path  int  true  "Room ID"
// @Success      200  {object}  dto.RoomResponse
// @Failure      404  {object}  httputil.ErrorResponse
// @Router       /rooms/{id} [get]
func (h *RoomsHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	resp, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "room not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// Create handles POST /api/v1/rooms.
//
// @Summary      Create room
// @Description  Requires admin JWT
// @Tags         rooms
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body  dto.CreateRoomRequest  true  "Room"
// @Success      201  {object}  dto.RoomResponse
// @Failure      409  {object}  httputil.ErrorResponse
// @Router       /rooms [post]
func (h *RoomsHandler) Create(w http.ResponseWriter, r *http.Request) {
	adminID, ok := appmiddleware.AdminIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req dto.CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Create(r.Context(), adminID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			httputil.WriteError(w, http.StatusBadRequest, "invalid input")
		case errors.Is(err, database.ErrConflict):
			httputil.WriteError(w, http.StatusConflict, "room number exists")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, resp)
}

// Update handles PUT /api/v1/rooms/{id}.
//
// @Summary      Update room
// @Tags         rooms
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path  int  true  "Room ID"
// @Param        body  body  dto.UpdateRoomRequest  true  "Room"
// @Success      200  {object}  dto.RoomResponse
// @Router       /rooms/{id} [put]
func (h *RoomsHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.UpdateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid json")
		return
	}
	resp, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		switch {
		case errors.Is(err, database.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "room not found")
		case errors.Is(err, database.ErrConflict):
			httputil.WriteError(w, http.StatusConflict, "room number exists")
		case errors.Is(err, service.ErrInvalidInput):
			httputil.WriteError(w, http.StatusBadRequest, "invalid input")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// Delete handles DELETE /api/v1/rooms/{id}.
//
// @Summary      Delete room
// @Tags         rooms
// @Security     BearerAuth
// @Param        id  path  int  true  "Room ID"
// @Success      204
// @Failure      409  {object}  httputil.ErrorResponse
// @Router       /rooms/{id} [delete]
func (h *RoomsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		switch {
		case errors.Is(err, database.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "room not found")
		case errors.Is(err, database.ErrConflict):
			httputil.WriteError(w, http.StatusConflict, "room has reservations")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
