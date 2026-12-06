package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/william-franco/hotel-reservation/internal/domain"
	"github.com/william-franco/hotel-reservation/internal/dto"
	"github.com/william-franco/hotel-reservation/internal/store"
)

type RoomStore interface {
	CreateRoom(ctx context.Context, room *domain.Room) (*domain.Room, error)
	UpdateRoom(ctx context.Context, room *domain.Room) (*domain.Room, error)
	DeleteRoom(ctx context.Context, id int64) error
	ListRooms(ctx context.Context, limit, offset int) ([]domain.Room, error)
	RoomByID(ctx context.Context, id int64) (*domain.Room, error)
}

type RoomsService struct {
	rooms RoomStore
	now   func() time.Time
}

func NewRoomsService(rooms RoomStore) *RoomsService {
	return &RoomsService{rooms: rooms, now: time.Now}
}

func (s *RoomsService) Create(ctx context.Context, adminID int64, req dto.CreateRoomRequest) (*dto.RoomResponse, error) {
	rm, err := validateRoomInput(req.RoomNumber, req.BedCount, req.NightlyPriceCents)
	if err != nil {
		return nil, err
	}
	now := s.now()
	rm.CreatedByAdminID = adminID
	rm.Description = strings.TrimSpace(req.Description)
	rm.CreatedAt = now
	rm.UpdatedAt = now
	created, err := s.rooms.CreateRoom(ctx, rm)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return nil, store.ErrConflict
		}
		return nil, err
	}
	resp := roomToDTO(created)
	return &resp, nil
}

func (s *RoomsService) Update(ctx context.Context, id int64, req dto.UpdateRoomRequest) (*dto.RoomResponse, error) {
	existing, err := s.rooms.RoomByID(ctx, id)
	if err != nil {
		return nil, err
	}
	rm, err := validateRoomInput(req.RoomNumber, req.BedCount, req.NightlyPriceCents)
	if err != nil {
		return nil, err
	}
	rm.ID = id
	rm.CreatedByAdminID = existing.CreatedByAdminID
	rm.CreatedAt = existing.CreatedAt
	rm.Description = strings.TrimSpace(req.Description)
	rm.UpdatedAt = s.now()
	updated, err := s.rooms.UpdateRoom(ctx, rm)
	if err != nil {
		if errors.Is(err, store.ErrConflict) {
			return nil, store.ErrConflict
		}
		return nil, err
	}
	resp := roomToDTO(updated)
	return &resp, nil
}

func (s *RoomsService) Delete(ctx context.Context, id int64) error {
	err := s.rooms.DeleteRoom(ctx, id)
	if errors.Is(err, store.ErrConflict) {
		return store.ErrConflict
	}
	return err
}

func validateRoomInput(number string, beds int, price int64) (*domain.Room, error) {
	number = strings.TrimSpace(number)
	if number == "" || beds <= 0 || price < 0 {
		return nil, ErrInvalidInput
	}
	return &domain.Room{RoomNumber: number, BedCount: beds, NightlyPriceCents: price}, nil
}

func (s *RoomsService) List(ctx context.Context, limit, offset int) (*dto.RoomListResponse, error) {
	items, err := s.rooms.ListRooms(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	out := make([]dto.RoomResponse, 0, len(items))
	for i := range items {
		out = append(out, roomToDTO(&items[i]))
	}
	return &dto.RoomListResponse{Items: out, Limit: limit, Offset: offset}, nil
}

func (s *RoomsService) GetByID(ctx context.Context, id int64) (*dto.RoomResponse, error) {
	rm, err := s.rooms.RoomByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}
	resp := roomToDTO(rm)
	return &resp, nil
}

func roomToDTO(rm *domain.Room) dto.RoomResponse {
	return dto.RoomResponse{
		ID: rm.ID, RoomNumber: rm.RoomNumber, BedCount: rm.BedCount,
		NightlyPriceCents: rm.NightlyPriceCents, Description: rm.Description,
		CreatedByAdminID: rm.CreatedByAdminID,
		CreatedAt:        rm.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        rm.UpdatedAt.UTC().Format(time.RFC3339),
	}
}