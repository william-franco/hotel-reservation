package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/william-franco/hotel-reservation/internal/domain"
	"github.com/william-franco/hotel-reservation/internal/dto"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidInput       = errors.New("invalid input")
)

// AdminStore for admin auth.
type AdminStore interface {
	AdminByEmail(ctx context.Context, email string) (*domain.Admin, error)
}

// AdminAuthService handles admin login.
type AdminAuthService struct {
	admins AdminStore
	now    func() time.Time
}

// NewAdminAuthService returns AdminAuthService.
func NewAdminAuthService(admins AdminStore) *AdminAuthService {
	return &AdminAuthService{admins: admins, now: time.Now}
}

func (s *AdminAuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	email := strings.TrimSpace(req.Email)
	if email == "" || req.Password == "" {
		return nil, ErrInvalidInput
	}
	admin, err := s.admins.AdminByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	token, err := issueToken(admin.ID, RoleAdmin, s.now())
	if err != nil {
		return nil, err
	}
	return &dto.AuthResponse{
		Token: token,
		Role:  RoleAdmin,
		User:  dto.UserProfile{ID: admin.ID, Name: admin.Name, Email: admin.Email},
	}, nil
}