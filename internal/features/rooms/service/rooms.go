package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	"github.com/william-franco/hotel-reservation/internal/features/rooms/dto"
	"github.com/william-franco/hotel-reservation/internal/features/rooms/model"
)

type roomStore interface {
	CreateRoom(ctx context.Context, room *model.Room) (*model.Room, error)
	UpdateRoom(ctx context.Context, room *model.Room) (*model.Room, error)
	DeleteRoom(ctx context.Context, id int64) error
	ListRooms(ctx context.Context, limit, offset int) ([]model.Room, error)
	RoomByID(ctx context.Context, id int64) (*model.Room, error)
}

// RoomsService handles room catalog use cases.
type RoomsService struct {
	rooms roomStore
	now   func() time.Time
}

// NewRoomsService returns RoomsService.
func NewRoomsService(rooms roomStore) *RoomsService {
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
		if errors.Is(err, database.ErrConflict) {
			return nil, database.ErrConflict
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
		if errors.Is(err, database.ErrConflict) {
			return nil, database.ErrConflict
		}
		return nil, err
	}
	resp := roomToDTO(updated)
	return &resp, nil
}

func (s *RoomsService) Delete(ctx context.Context, id int64) error {
	err := s.rooms.DeleteRoom(ctx, id)
	if errors.Is(err, database.ErrConflict) {
		return database.ErrConflict
	}
	return err
}

func validateRoomInput(number string, beds int, price int64) (*model.Room, error) {
	number = strings.TrimSpace(number)
	if number == "" || beds <= 0 || price < 0 {
		return nil, ErrInvalidInput
	}
	return &model.Room{RoomNumber: number, BedCount: beds, NightlyPriceCents: price}, nil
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
		if errors.Is(err, database.ErrNotFound) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	resp := roomToDTO(rm)
	return &resp, nil
}

func roomToDTO(rm *model.Room) dto.RoomResponse {
	return dto.RoomResponse{
		ID: rm.ID, RoomNumber: rm.RoomNumber, BedCount: rm.BedCount,
		NightlyPriceCents: rm.NightlyPriceCents, Description: rm.Description,
		CreatedByAdminID: rm.CreatedByAdminID,
		CreatedAt:        rm.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        rm.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
