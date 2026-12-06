package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	"github.com/william-franco/hotel-reservation/internal/features/auth/model"
	authrepo "github.com/william-franco/hotel-reservation/internal/features/auth/repository"
	"github.com/william-franco/hotel-reservation/internal/features/reservations/dto"
	reservationsrepo "github.com/william-franco/hotel-reservation/internal/features/reservations/repository"
	roomsmodel "github.com/william-franco/hotel-reservation/internal/features/rooms/model"
	roomsrepo "github.com/william-franco/hotel-reservation/internal/features/rooms/repository"
)

func TestReservations_OverlapAndPricing(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	authRepository := authrepo.New(db)
	roomsRepository := roomsrepo.New(db)
	reservationsRepository := reservationsrepo.New(db)

	fixed := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	ctx := context.Background()
	client, _ := authRepository.CreateClient(ctx, &model.Client{
		Name: "A", Email: "a@t.com", PasswordHash: "h", Phone: "1", CEP: "01310100",
		Street: "S", Number: "1", Neighborhood: "N", City: "C", State: "SP",
		CreatedAt: fixed, UpdatedAt: fixed,
	})
	room, _ := roomsRepository.CreateRoom(ctx, &roomsmodel.Room{
		RoomNumber: "101", BedCount: 2, NightlyPriceCents: 10000,
		CreatedByAdminID: 1, CreatedAt: fixed, UpdatedAt: fixed,
	})

	svc := NewReservationsService(reservationsRepository, roomsRepository)
	svc.now = func() time.Time { return fixed }

	first, err := svc.Create(ctx, client.ID, dto.CreateReservationRequest{
		RoomID: room.ID, CheckIn: "2026-12-10", CheckOut: "2026-12-12",
	})
	if err != nil || first.Nights != 2 || first.TotalPriceCents != 20000 {
		t.Fatalf("first err=%v resp=%+v", err, first)
	}

	_, err = svc.Create(ctx, client.ID, dto.CreateReservationRequest{
		RoomID: room.ID, CheckIn: "2026-12-11", CheckOut: "2026-12-13",
	})
	if !errors.Is(err, database.ErrConflict) {
		t.Fatalf("overlap err=%v", err)
	}
}
