package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/william-franco/hotel-reservation/internal/domain"
	"github.com/william-franco/hotel-reservation/internal/dto"
	"github.com/william-franco/hotel-reservation/internal/integration/viacep"
	"github.com/william-franco/hotel-reservation/internal/store"
)

// ClientStore for client auth.
type ClientStore interface {
	CreateClient(ctx context.Context, c *domain.Client) (*domain.Client, error)
	ClientByEmail(ctx context.Context, email string) (*domain.Client, error)
}

// CEPResolver looks up addresses.
type CEPResolver interface {
	Lookup(cep string) (*viacep.Address, error)
}

// ClientAuthService handles client register/login.
type ClientAuthService struct {
	clients ClientStore
	cep     CEPResolver
	now     func() time.Time
}

// NewClientAuthService returns ClientAuthService.
func NewClientAuthService(clients ClientStore, cep CEPResolver) *ClientAuthService {
	if cep == nil {
		cep = viacep.NewClient()
	}
	return &ClientAuthService{clients: clients, cep: cep, now: time.Now}
}

func (s *ClientAuthService) Register(ctx context.Context, req dto.ClientRegisterRequest) (*dto.AuthResponse, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(req.Email)
	phone := strings.TrimSpace(req.Phone)
	number := strings.TrimSpace(req.Number)
	if name == "" || email == "" || len(req.Password) < 6 || phone == "" || number == "" || req.CEP == "" {
		return nil, ErrInvalidInput
	}
	addr, err := s.cep.Lookup(req.CEP)
	if err != nil {
		if errors.Is(err, viacep.ErrNotFound) {
			return nil, ErrInvalidInput
		}
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	now := s.now()
	c := &domain.Client{
		Name: name, Email: email, PasswordHash: string(hash),
		Phone: phone, CEP: addr.CEP, Street: addr.Street, Number: number,
		Complement: strings.TrimSpace(req.Complement),
		Neighborhood: addr.Neighborhood, City: addr.City, State: addr.State,
		CreatedAt: now, UpdatedAt: now,
	}
	client, err := s.clients.CreateClient(ctx, c)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return nil, store.ErrConflict
		}
		return nil, err
	}
	token, err := issueToken(client.ID, RoleClient, now)
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{Token: token, Role: RoleClient, User: clientProfile(client)}, nil
}

func (s *ClientAuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	email := strings.TrimSpace(req.Email)
	if email == "" || req.Password == "" {
		return nil, ErrInvalidInput
	}
	client, err := s.clients.ClientByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(client.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	token, err := issueToken(client.ID, RoleClient, s.now())
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{Token: token, Role: RoleClient, User: clientProfile(client)}, nil
}

func clientProfile(c *domain.Client) dto.UserProfile {
	return dto.UserProfile{ID: c.ID, Name: c.Name, Email: c.Email, CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339)}
}