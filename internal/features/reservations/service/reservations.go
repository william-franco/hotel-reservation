package service

import (
	"context"
	"errors"
	"time"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	"github.com/william-franco/hotel-reservation/internal/features/reservations/dto"
	"github.com/william-franco/hotel-reservation/internal/features/reservations/model"
	roomsmodel "github.com/william-franco/hotel-reservation/internal/features/rooms/model"
)

type reservationStore interface {
	HasReservationOverlap(ctx context.Context, roomID int64, checkIn, checkOut string) (bool, error)
	CreateReservation(ctx context.Context, res *model.Reservation) (*model.Reservation, error)
	ReservationByID(ctx context.Context, id int64) (*model.Reservation, error)
	ListReservationsByClient(ctx context.Context, clientID int64, limit, offset int) ([]model.Reservation, error)
}

type roomReader interface {
	RoomByID(ctx context.Context, id int64) (*roomsmodel.Room, error)
}

// ReservationsService handles booking use cases.
type ReservationsService struct {
	reservations reservationStore
	rooms        roomReader
	now          func() time.Time
}

// NewReservationsService returns ReservationsService.
func NewReservationsService(reservations reservationStore, rooms roomReader) *ReservationsService {
	return &ReservationsService{reservations: reservations, rooms: rooms, now: time.Now}
}

func (s *ReservationsService) Create(ctx context.Context, clientID int64, req dto.CreateReservationRequest) (*dto.ReservationResponse, error) {
	if req.RoomID <= 0 {
		return nil, ErrInvalidInput
	}
	checkIn, err := ParseDate(req.CheckIn)
	if err != nil {
		return nil, ErrInvalidInput
	}
	checkOut, err := ParseDate(req.CheckOut)
	if err != nil {
		return nil, ErrInvalidInput
	}
	if !checkOut.After(checkIn) {
		return nil, ErrInvalidInput
	}
	if checkIn.Before(dateOnlyUTC(s.now())) {
		return nil, ErrInvalidInput
	}
	nights := NightsBetween(checkIn, checkOut)
	if nights < 1 {
		return nil, ErrInvalidInput
	}
	room, err := s.rooms.RoomByID(ctx, req.RoomID)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	inStr := checkIn.Format("2006-01-02")
	outStr := checkOut.Format("2006-01-02")
	overlap, err := s.reservations.HasReservationOverlap(ctx, req.RoomID, inStr, outStr)
	if err != nil {
		return nil, err
	}
	if overlap {
		return nil, database.ErrConflict
	}
	now := s.now()
	total := int64(nights) * room.NightlyPriceCents
	res := &model.Reservation{
		RoomID: req.RoomID, ClientID: clientID,
		CheckIn: inStr, CheckOut: outStr, Nights: nights,
		TotalPriceCents: total, CreatedAt: now, UpdatedAt: now,
	}
	created, err := s.reservations.CreateReservation(ctx, res)
	if err != nil {
		return nil, err
	}
	resp := reservationToDTO(created)
	return &resp, nil
}

func (s *ReservationsService) GetByID(ctx context.Context, id int64) (*dto.ReservationResponse, error) {
	res, err := s.reservations.ReservationByID(ctx, id)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	resp := reservationToDTO(res)
	return &resp, nil
}

func (s *ReservationsService) ListByClient(ctx context.Context, clientID int64, limit, offset int) (*dto.ReservationListResponse, error) {
	items, err := s.reservations.ListReservationsByClient(ctx, clientID, limit, offset)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	out := make([]dto.ReservationResponse, 0, len(items))
	for i := range items {
		out = append(out, reservationToDTO(&items[i]))
	}
	return &dto.ReservationListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func reservationToDTO(r *model.Reservation) dto.ReservationResponse {
	return dto.ReservationResponse{
		ID: r.ID, RoomID: r.RoomID, ClientID: r.ClientID,
		CheckIn: r.CheckIn, CheckOut: r.CheckOut, Nights: r.Nights,
		TotalPriceCents: r.TotalPriceCents,
		CreatedAt:       r.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:       r.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
