package service

import (
	"context"
	"errors"
	"time"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	"github.com/william-franco/hotel-reservation/internal/features/auth/model"
	clientsdto "github.com/william-franco/hotel-reservation/internal/features/clients/dto"
)

// ClientReader loads client accounts.
type ClientReader interface {
	ClientByID(ctx context.Context, id int64) (*model.Client, error)
}

// ClientsService exposes client profile.
type ClientsService struct {
	clients ClientReader
}

// NewClientsService returns ClientsService.
func NewClientsService(clients ClientReader) *ClientsService {
	return &ClientsService{clients: clients}
}

func (s *ClientsService) Me(ctx context.Context, clientID int64) (*clientsdto.ClientProfileResponse, error) {
	c, err := s.clients.ClientByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	return &clientsdto.ClientProfileResponse{
		ID: c.ID, Name: c.Name, Email: c.Email, Phone: c.Phone,
		CEP: c.CEP, Street: c.Street, Number: c.Number, Complement: c.Complement,
		Neighborhood: c.Neighborhood, City: c.City, State: c.State,
		CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339),
	}, nil
}
