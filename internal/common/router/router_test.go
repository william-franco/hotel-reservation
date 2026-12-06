package router

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	"github.com/william-franco/hotel-reservation/internal/common/integration/viacep"
	authdto "github.com/william-franco/hotel-reservation/internal/features/auth/dto"
	authrepo "github.com/william-franco/hotel-reservation/internal/features/auth/repository"
	authservice "github.com/william-franco/hotel-reservation/internal/features/auth/service"
	reservationsdto "github.com/william-franco/hotel-reservation/internal/features/reservations/dto"
	roomsdto "github.com/william-franco/hotel-reservation/internal/features/rooms/dto"
)

type mockCEP struct{}

func (mockCEP) Lookup(string) (*viacep.Address, error) {
	return &viacep.Address{CEP: "01310100", Street: "R", Neighborhood: "B", City: "SP", State: "SP"}, nil
}

func TestNew_Swagger_Development(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "a@b.com")
	t.Setenv("ADMIN_PASSWORD", "pass123456")
	db, _ := database.Open(":memory:")
	defer db.Close()
	r := New(db)
	req := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestReservations_CreateUnauthorized(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	db, _ := database.Open(":memory:")
	defer db.Close()
	r := New(db)
	body, _ := json.Marshal(reservationsdto.CreateReservationRequest{RoomID: 1, CheckIn: "2099-01-01", CheckOut: "2099-01-03"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/reservations", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("code %d", rec.Code)
	}
}

func TestReservations_AdminRoomClientBook(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("ADMIN_EMAIL", "admin@test.com")
	t.Setenv("ADMIN_PASSWORD", "admin123456")
	db, _ := database.Open(":memory:")
	defer db.Close()
	r := New(db)

	repo := authrepo.New(db)
	adminSvc := authservice.NewAdminAuthService(repo)
	adm, _ := adminSvc.Login(context.Background(), authdto.LoginRequest{Email: "admin@test.com", Password: "admin123456"})

	roomBody, _ := json.Marshal(roomsdto.CreateRoomRequest{RoomNumber: "501", BedCount: 1, NightlyPriceCents: 5000})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/rooms", bytes.NewReader(roomBody))
	req.Header.Set("Authorization", "Bearer "+adm.Token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("room %d %s", rec.Code, rec.Body.String())
	}

	clientSvc := authservice.NewClientAuthService(repo, mockCEP{})
	cli, _ := clientSvc.Register(context.Background(), authdto.ClientRegisterRequest{
		Name: "C", Email: "c@t.com", Password: "secret12", Phone: "11", CEP: "01310100", Number: "1",
	})

	in := time.Now().UTC().Add(48 * time.Hour).Format("2006-01-02")
	out := time.Now().UTC().Add(96 * time.Hour).Format("2006-01-02")
	resBody, _ := json.Marshal(reservationsdto.CreateReservationRequest{RoomID: 1, CheckIn: in, CheckOut: out})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/reservations", bytes.NewReader(resBody))
	req.Header.Set("Authorization", "Bearer "+cli.Token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("reservation %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/reservations", bytes.NewReader(resBody))
	req.Header.Set("Authorization", "Bearer "+adm.Token)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("admin book code %d", rec.Code)
	}
}
