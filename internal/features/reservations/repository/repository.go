package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	"github.com/william-franco/hotel-reservation/internal/features/reservations/model"
)

// Repository persists reservations.
type Repository struct {
	db *database.DB
}

// New returns a Repository.
func New(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) HasReservationOverlap(ctx context.Context, roomID int64, checkIn, checkOut string) (bool, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT 1 FROM reservations WHERE room_id = ? AND check_in < ? AND check_out > ? LIMIT 1`,
		roomID, checkOut, checkIn,
	)
	var one int
	err := row.Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r *Repository) CreateReservation(ctx context.Context, res *model.Reservation) (*model.Reservation, error) {
	ts := res.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := res.UpdatedAt.UTC().Format(time.RFC3339)
	result, err := r.db.SQL.ExecContext(ctx,
		`INSERT INTO reservations (room_id, client_id, check_in, check_out, nights, total_price_cents, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		res.RoomID, res.ClientID, res.CheckIn, res.CheckOut, res.Nights, res.TotalPriceCents, ts, tsUp,
	)
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	out := *res
	out.ID = id
	return &out, nil
}

func (r *Repository) ReservationByID(ctx context.Context, id int64) (*model.Reservation, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, room_id, client_id, check_in, check_out, nights, total_price_cents, created_at, updated_at FROM reservations WHERE id=?`, id,
	)
	return scanReservationRow(row)
}

func (r *Repository) ListReservationsByClient(ctx context.Context, clientID int64, limit, offset int) ([]model.Reservation, error) {
	limit, offset = database.Paginate(limit, offset)
	rows, err := r.db.SQL.QueryContext(ctx,
		`SELECT id, room_id, client_id, check_in, check_out, nights, total_price_cents, created_at, updated_at
		 FROM reservations WHERE client_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		clientID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Reservation
	for rows.Next() {
		item, err := scanReservationRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *item)
	}
	return list, rows.Err()
}

func scanReservationRow(scanner database.RowScanner) (*model.Reservation, error) {
	var res model.Reservation
	var created, updated string
	if err := scanner.Scan(&res.ID, &res.RoomID, &res.ClientID, &res.CheckIn, &res.CheckOut, &res.Nights, &res.TotalPriceCents, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, database.ErrNotFound
		}
		return nil, err
	}
	var err error
	res.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	res.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &res, nil
}
