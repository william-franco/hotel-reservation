package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/william-franco/hotel-reservation/internal/dto"
	"github.com/william-franco/hotel-reservation/internal/integration/viacep"
)

// AddressHandler serves CEP lookup.
type AddressHandler struct {
	cep *viacep.Client
}

// NewAddressHandler returns AddressHandler.
func NewAddressHandler() *AddressHandler {
	return &AddressHandler{cep: viacep.NewClient()}
}

// GetByCEP handles GET /api/v1/address/cep/{cep}.
//
// @Summary      Lookup address by CEP
// @Tags         address
// @Produce      json
// @Param        cep  path  string  true  "CEP"
// @Success      200  {object}  dto.AddressResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Router       /address/cep/{cep} [get]
func (h *AddressHandler) GetByCEP(w http.ResponseWriter, r *http.Request) {
	cep := chi.URLParam(r, "cep")
	addr, err := h.cep.Lookup(cep)
	if err != nil {
		if errors.Is(err, viacep.ErrNotFound) {
			writeError(w, http.StatusNotFound, "cep not found")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid cep")
		return
	}
	writeJSON(w, http.StatusOK, dto.AddressResponse{
		CEP: addr.CEP, Street: addr.Street, Neighborhood: addr.Neighborhood,
		City: addr.City, State: addr.State,
	})
}