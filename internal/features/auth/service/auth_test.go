package service

import (
	"context"
	"testing"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	"github.com/william-franco/hotel-reservation/internal/common/integration/viacep"
	authdto "github.com/william-franco/hotel-reservation/internal/features/auth/dto"
	authrepo "github.com/william-franco/hotel-reservation/internal/features/auth/repository"
)

type mockCEP struct{}

func (mockCEP) Lookup(string) (*viacep.Address, error) {
	return &viacep.Address{CEP: "01310100", Street: "Av Paulista", Neighborhood: "Bela Vista", City: "São Paulo", State: "SP"}, nil
}

func TestAdminLogin(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "admin@test.com")
	t.Setenv("ADMIN_PASSWORD", "admin123456")
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := authrepo.New(db)
	svc := NewAdminAuthService(repo)
	resp, err := svc.Login(context.Background(), authdto.LoginRequest{Email: "admin@test.com", Password: "admin123456"})
	if err != nil || resp.Role != RoleAdmin {
		t.Fatalf("err=%v role=%s", err, resp.Role)
	}
}

func TestClientRegisterLogin(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	db, _ := database.Open(":memory:")
	defer db.Close()
	repo := authrepo.New(db)
	svc := NewClientAuthService(repo, mockCEP{})
	ctx := context.Background()
	reg, err := svc.Register(ctx, authdto.ClientRegisterRequest{
		Name: "Ana", Email: "a@test.com", Password: "secret12", Phone: "11999999999",
		CEP: "01310100", Number: "100",
	})
	if err != nil {
		t.Fatal(err)
	}
	if reg.Role != RoleClient {
		t.Fatal(reg.Role)
	}
	_, err = svc.Login(ctx, authdto.LoginRequest{Email: "a@test.com", Password: "secret12"})
	if err != nil {
		t.Fatal(err)
	}
}
