package service

import (
	"context"
	"errors"
	"time"

	"github.com/william-franco/hotel-reservation/internal/domain"
	"github.com/william-franco/hotel-reservation/internal/dto"
	"github.com/william-franco/hotel-reservation/internal/store"
)

type ReservationStore interface {
	HasReservationOverlap(ctx context.Context, roomID int64, checkIn, checkOut string) (bool, error)
	CreateReservation(ctx context.Context, res *domain.Reservation) (*domain.Reservation, error)
	ReservationByID(ctx context.Context, id int64) (*domain.Reservation, error)
	ListReservationsByClient(ctx context.Context, clientID int64, limit, offset int) ([]domain.Reservation, error)
	RoomByID(ctx context.Context, id int64) (*domain.Room, error)
}

type ReservationsService struct {
	store ReservationStore
	now   func() time.Time
}

func NewReservationsService(st ReservationStore) *ReservationsService {
	return &ReservationsService{store: st, now: time.Now}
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
	room, err := s.store.RoomByID(ctx, req.RoomID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	inStr := checkIn.Format("2006-01-02")
	outStr := checkOut.Format("2006-01-02")
	overlap, err := s.store.HasReservationOverlap(ctx, req.RoomID, inStr, outStr)
	if err != nil {
		return nil, err
	}
	if overlap {
		return nil, store.ErrConflict
	}
	now := s.now()
	total := int64(nights) * room.NightlyPriceCents
	res := &domain.Reservation{
		RoomID: req.RoomID, ClientID: clientID,
		CheckIn: inStr, CheckOut: outStr, Nights: nights,
		TotalPriceCents: total, CreatedAt: now, UpdatedAt: now,
	}
	created, err := s.store.CreateReservation(ctx, res)
	if err != nil {
		return nil, err
	}
	resp := reservationToDTO(created)
	return &resp, nil
}

func (s *ReservationsService) GetByID(ctx context.Context, id int64) (*dto.ReservationResponse, error) {
	res, err := s.store.ReservationByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	resp := reservationToDTO(res)
	return &resp, nil
}

func (s *ReservationsService) ListByClient(ctx context.Context, clientID int64, limit, offset int) (*dto.ReservationListResponse, error) {
	items, err := s.store.ListReservationsByClient(ctx, clientID, limit, offset)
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

func reservationToDTO(r *domain.Reservation) dto.ReservationResponse {
	return dto.ReservationResponse{
		ID: r.ID, RoomID: r.RoomID, ClientID: r.ClientID,
		CheckIn: r.CheckIn, CheckOut: r.CheckOut, Nights: r.Nights,
		TotalPriceCents: r.TotalPriceCents,
		CreatedAt:       r.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:       r.UpdatedAt.UTC().Format(time.RFC3339),
	}
}