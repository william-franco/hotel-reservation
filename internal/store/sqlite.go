package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/william-franco/hotel-reservation/internal/config"
	"github.com/william-franco/hotel-reservation/internal/domain"
	"golang.org/x/crypto/bcrypt"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

// Store wraps SQLite persistence.
type Store struct {
	db *sql.DB
}

// Open opens or creates the database at path and runs migrations.
func Open(path string) (*Store, error) {
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.Migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.SeedAdmin(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// Migrate applies schema.sql.
func (s *Store) Migrate() error {
	_, err := s.db.Exec(schemaSQL)
	return err
}

// SeedAdmin creates admin from env when missing.
func (s *Store) SeedAdmin(ctx context.Context) error {
	email := config.AdminEmail()
	pass := config.AdminPassword()
	if email == "" || pass == "" {
		return nil
	}
	_, err := s.AdminByEmail(ctx, email)
	if err == nil {
		return nil
	}
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err = s.CreateAdmin(ctx, "Admin", email, string(hash), now)
	return err
}

func (s *Store) CreateAdmin(ctx context.Context, name, email, passwordHash string, now time.Time) (*domain.Admin, error) {
	ts := now.UTC().Format(time.RFC3339)
	email = strings.ToLower(strings.TrimSpace(email))
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO admins (name, email, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, email, passwordHash, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &domain.Admin{ID: id, Name: name, Email: email, PasswordHash: passwordHash, CreatedAt: now, UpdatedAt: now}, nil
}

func (s *Store) AdminByEmail(ctx context.Context, email string) (*domain.Admin, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM admins WHERE email = ?`,
		strings.ToLower(strings.TrimSpace(email)),
	)
	return scanAdmin(row)
}

func (s *Store) AdminByID(ctx context.Context, id int64) (*domain.Admin, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM admins WHERE id = ?`, id,
	)
	return scanAdmin(row)
}

func scanAdmin(row *sql.Row) (*domain.Admin, error) {
	var a domain.Admin
	var created, updated string
	if err := row.Scan(&a.ID, &a.Name, &a.Email, &a.PasswordHash, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var err error
	a.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	a.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) CreateClient(ctx context.Context, c *domain.Client) (*domain.Client, error) {
	ts := c.CreatedAt.UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO clients (name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, strings.ToLower(strings.TrimSpace(c.Email)), c.PasswordHash,
		c.Phone, c.CEP, c.Street, c.Number, nullIfEmpty(c.Complement),
		c.Neighborhood, c.City, c.State, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *c
	out.ID = id
	return &out, nil
}

func (s *Store) ClientByEmail(ctx context.Context, email string) (*domain.Client, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at
		 FROM clients WHERE email = ?`, strings.ToLower(strings.TrimSpace(email)),
	)
	return scanClient(row)
}

func (s *Store) ClientByID(ctx context.Context, id int64) (*domain.Client, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at
		 FROM clients WHERE id = ?`, id,
	)
	return scanClient(row)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanClient(scanner rowScanner) (*domain.Client, error) {
	var c domain.Client
	var comp sql.NullString
	var created, updated string
	if err := scanner.Scan(&c.ID, &c.Name, &c.Email, &c.PasswordHash, &c.Phone, &c.CEP, &c.Street, &c.Number,
		&comp, &c.Neighborhood, &c.City, &c.State, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if comp.Valid {
		c.Complement = comp.String
	}
	var err error
	c.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	c.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func (s *Store) CreateRoom(ctx context.Context, room *domain.Room) (*domain.Room, error) {
	ts := room.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := room.UpdatedAt.UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO rooms (room_number, bed_count, nightly_price_cents, description, created_by_admin_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		room.RoomNumber, room.BedCount, room.NightlyPriceCents, nullIfEmpty(room.Description),
		room.CreatedByAdminID, ts, tsUp,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *room
	out.ID = id
	return &out, nil
}

func (s *Store) UpdateRoom(ctx context.Context, room *domain.Room) (*domain.Room, error) {
	tsUp := room.UpdatedAt.UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`UPDATE rooms SET room_number=?, bed_count=?, nightly_price_cents=?, description=?, updated_at=? WHERE id=?`,
		room.RoomNumber, room.BedCount, room.NightlyPriceCents, nullIfEmpty(room.Description), tsUp, room.ID,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, ErrConflict
		}
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.RoomByID(ctx, room.ID)
}

func (s *Store) DeleteRoom(ctx context.Context, id int64) error {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM reservations WHERE room_id = ?`, id).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return ErrConflict
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM rooms WHERE id=?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListRooms(ctx context.Context, limit, offset int) ([]domain.Room, error) {
	limit, offset = paginate(limit, offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, room_number, bed_count, nightly_price_cents, description, created_by_admin_id, created_at, updated_at
		 FROM rooms ORDER BY created_at DESC LIMIT ? OFFSET ?`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Room
	for rows.Next() {
		rm, err := scanRoomRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *rm)
	}
	return list, rows.Err()
}

func (s *Store) RoomByID(ctx context.Context, id int64) (*domain.Room, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, room_number, bed_count, nightly_price_cents, description, created_by_admin_id, created_at, updated_at FROM rooms WHERE id=?`, id,
	)
	return scanRoomRow(row)
}

func scanRoomRow(scanner rowScanner) (*domain.Room, error) {
	var rm domain.Room
	var desc sql.NullString
	var created, updated string
	if err := scanner.Scan(&rm.ID, &rm.RoomNumber, &rm.BedCount, &rm.NightlyPriceCents, &desc,
		&rm.CreatedByAdminID, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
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

func (s *Store) HasReservationOverlap(ctx context.Context, roomID int64, checkIn, checkOut string) (bool, error) {
	row := s.db.QueryRowContext(ctx,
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

func (s *Store) CreateReservation(ctx context.Context, res *domain.Reservation) (*domain.Reservation, error) {
	ts := res.CreatedAt.UTC().Format(time.RFC3339)
	tsUp := res.UpdatedAt.UTC().Format(time.RFC3339)
	r, err := s.db.ExecContext(ctx,
		`INSERT INTO reservations (room_id, client_id, check_in, check_out, nights, total_price_cents, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		res.RoomID, res.ClientID, res.CheckIn, res.CheckOut, res.Nights, res.TotalPriceCents, ts, tsUp,
	)
	if err != nil {
		return nil, err
	}
	id, _ := r.LastInsertId()
	out := *res
	out.ID = id
	return &out, nil
}

func (s *Store) ReservationByID(ctx context.Context, id int64) (*domain.Reservation, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, room_id, client_id, check_in, check_out, nights, total_price_cents, created_at, updated_at FROM reservations WHERE id=?`, id,
	)
	return scanReservationRow(row)
}

func (s *Store) ListReservationsByClient(ctx context.Context, clientID int64, limit, offset int) ([]domain.Reservation, error) {
	limit, offset = paginate(limit, offset)
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, room_id, client_id, check_in, check_out, nights, total_price_cents, created_at, updated_at
		 FROM reservations WHERE client_id = ? ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		clientID, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []domain.Reservation
	for rows.Next() {
		item, err := scanReservationRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *item)
	}
	return list, rows.Err()
}

func scanReservationRow(scanner rowScanner) (*domain.Reservation, error) {
	var r domain.Reservation
	var created, updated string
	if err := scanner.Scan(&r.ID, &r.RoomID, &r.ClientID, &r.CheckIn, &r.CheckOut, &r.Nights, &r.TotalPriceCents, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var err error
	r.CreatedAt, err = time.Parse(time.RFC3339, created)
	if err != nil {
		return nil, err
	}
	r.UpdatedAt, err = time.Parse(time.RFC3339, updated)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func paginate(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
