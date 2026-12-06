package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/william-franco/hotel-reservation/internal/dto"
	"github.com/william-franco/hotel-reservation/internal/integration/viacep"
	"github.com/william-franco/hotel-reservation/internal/service"
	"github.com/william-franco/hotel-reservation/internal/store"
)

type mockCEP struct{}

func (mockCEP) Lookup(string) (*viacep.Address, error) {
	return &viacep.Address{CEP: "01310100", Street: "R", Neighborhood: "B", City: "SP", State: "SP"}, nil
}

func TestReservations_CreateUnauthorized(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	st, _ := store.Open(":memory:")
	defer st.Close()
	r := NewRouter(st)
	body, _ := json.Marshal(dto.CreateReservationRequest{RoomID: 1, CheckIn: "2099-01-01", CheckOut: "2099-01-03"})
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
	st, _ := store.Open(":memory:")
	defer st.Close()
	r := NewRouter(st)

	adminSvc := service.NewAdminAuthService(st)
	adm, _ := adminSvc.Login(context.Background(), dto.LoginRequest{Email: "admin@test.com", Password: "admin123456"})

	roomBody, _ := json.Marshal(dto.CreateRoomRequest{RoomNumber: "501", BedCount: 1, NightlyPriceCents: 5000})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/rooms", bytes.NewReader(roomBody))
	req.Header.Set("Authorization", "Bearer "+adm.Token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("room %d %s", rec.Code, rec.Body.String())
	}

	clientSvc := service.NewClientAuthService(st, mockCEP{})
	cli, _ := clientSvc.Register(context.Background(), dto.ClientRegisterRequest{
		Name: "C", Email: "c@t.com", Password: "secret12", Phone: "11", CEP: "01310100", Number: "1",
	})

	in := time.Now().UTC().Add(48 * time.Hour).Format("2006-01-02")
	out := time.Now().UTC().Add(96 * time.Hour).Format("2006-01-02")
	resBody, _ := json.Marshal(dto.CreateReservationRequest{RoomID: 1, CheckIn: in, CheckOut: out})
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