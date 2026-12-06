package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	"github.com/william-franco/hotel-reservation/internal/features/rooms/model"
)

// Repository persists rooms.
type Repository struct {
	db *database.DB
}

// New returns a Repository.
func New(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateRoom(ctx context.Context, room *model.Room) (*model.Room, error) {
	ts := room.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := room.UpdatedAt.UTC().Format(time.RFC3339)
	res, err := r.db.SQL.ExecContext(ctx,
		`INSERT INTO rooms (room_number, bed_count, nightly_price_cents, description, created_by_admin_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		room.RoomNumber, room.BedCount, room.NightlyPriceCents, database.NullIfEmpty(room.Description),
		room.CreatedByAdminID, ts, tsUp,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, database.ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *room
	out.ID = id
	return &out, nil
}

func (r *Repository) UpdateRoom(ctx context.Context, room *model.Room) (*model.Room, error) {
	tsUp := room.UpdatedAt.UTC().Format(time.RFC3339)
	res, err := r.db.SQL.ExecContext(ctx,
		`UPDATE rooms SET room_number=?, bed_count=?, nightly_price_cents=?, description=?, updated_at=? WHERE id=?`,
		room.RoomNumber, room.BedCount, room.NightlyPriceCents, database.NullIfEmpty(room.Description), tsUp, room.ID,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, database.ErrConflict
		}
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, database.ErrNotFound
	}
	return r.RoomByID(ctx, room.ID)
}

func (r *Repository) DeleteRoom(ctx context.Context, id int64) error {
	var count int
	if err := r.db.SQL.QueryRowContext(ctx, `SELECT COUNT(1) FROM reservations WHERE room_id = ?`, id).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return database.ErrConflict
	}
	res, err := r.db.SQL.ExecContext(ctx, `DELETE FROM rooms WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return database.ErrNotFound
	}
	return nil
}

func (r *Repository) ListRooms(ctx context.Context, limit, offset int) ([]model.Room, error) {
	limit, offset = database.Paginate(limit, offset)
	rows, err := r.db.SQL.QueryContext(ctx,
		`SELECT id, room_number, bed_count, nightly_price_cents, description, created_by_admin_id, created_at, updated_at
		 FROM rooms ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Room
	for rows.Next() {
		rm, err := scanRoomRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *rm)
	}
	return list, rows.Err()
}

func (r *Repository) RoomByID(ctx context.Context, id int64) (*model.Room, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, room_number, bed_count, nightly_price_cents, description, created_by_admin_id, created_at, updated_at FROM rooms WHERE id=?`, id,
	)
	return scanRoomRow(row)
}

func scanRoomRow(scanner database.RowScanner) (*model.Room, error) {
	var rm model.Room
	var desc sql.NullString
	var created, updated string
	if err := scanner.Scan(&rm.ID, &rm.RoomNumber, &rm.BedCount, &rm.NightlyPriceCents, &desc,
		&rm.CreatedByAdminID, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	if desc.Valid {
		rm.Description = desc.String
	}
	var err error
	rm.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	rm.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &rm, nil
}
