package service

import (
	"context"
	"errors"
	"time"

	"github.com/william-franco/hotel-reservation/internal/dto"
	"github.com/william-franco/hotel-reservation/internal/store"
)

type ClientsService struct {
	store *store.Store
}

func NewClientsService(st *store.Store) *ClientsService {
	return &ClientsService{store: st}
}

func (s *ClientsService) Me(ctx context.Context, clientID int64) (*dto.ClientProfileResponse, error) {
	c, err := s.store.ClientByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	return &dto.ClientProfileResponse{
		ID: c.ID, Name: c.Name, Email: c.Email, Phone: c.Phone,
		CEP: c.CEP, Street: c.Street, Number: c.Number, Complement: c.Complement,
		Neighborhood: c.Neighborhood, City: c.City, State: c.State,
		CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339),
	}, nil
}