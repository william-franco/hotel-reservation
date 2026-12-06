package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/william-franco/hotel-reservation/internal/common/database"
	"github.com/william-franco/hotel-reservation/internal/features/auth/model"
)

// Repository persists admins and clients.
type Repository struct {
	db *database.DB
}

// New returns a Repository.
func New(db *database.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateAdmin(ctx context.Context, name, email, passwordHash string, now time.Time) (*model.Admin, error) {
	ts := now.UTC().Format(time.RFC3339)
	email = strings.ToLower(strings.TrimSpace(email))
	res, err := r.db.SQL.ExecContext(ctx,
		`INSERT INTO admins (name, email, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, email, passwordHash, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, database.ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &model.Admin{ID: id, Name: name, Email: email, PasswordHash: passwordHash, CreatedAt: now, UpdatedAt: now}, nil
}

func (r *Repository) AdminByEmail(ctx context.Context, email string) (*model.Admin, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM admins WHERE email = ?`,
		strings.ToLower(strings.TrimSpace(email)),
	)
	return scanAdmin(row)
}

func (r *Repository) AdminByID(ctx context.Context, id int64) (*model.Admin, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, created_at, updated_at FROM admins WHERE id = ?`, id,
	)
	return scanAdmin(row)
}

func scanAdmin(row *sql.Row) (*model.Admin, error) {
	var a model.Admin
	var created, updated string
	if err := row.Scan(&a.ID, &a.Name, &a.Email, &a.PasswordHash, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, database.ErrNotFound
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

func (r *Repository) CreateClient(ctx context.Context, c *model.Client) (*model.Client, error) {
	ts := c.CreatedAt.UTC().Format(time.RFC3339)
	res, err := r.db.SQL.ExecContext(ctx,
		`INSERT INTO clients (name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Name, strings.ToLower(strings.TrimSpace(c.Email)), c.PasswordHash,
		c.Phone, c.CEP, c.Street, c.Number, database.NullIfEmpty(c.Complement),
		c.Neighborhood, c.City, c.State, ts, ts,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, database.ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	out := *c
	out.ID = id
	return &out, nil
}

func (r *Repository) ClientByEmail(ctx context.Context, email string) (*model.Client, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at
		 FROM clients WHERE email = ?`, strings.ToLower(strings.TrimSpace(email)),
	)
	return scanClient(row)
}

func (r *Repository) ClientByID(ctx context.Context, id int64) (*model.Client, error) {
	row := r.db.SQL.QueryRowContext(ctx,
		`SELECT id, name, email, password_hash, phone, cep, street, number, complement, neighborhood, city, state, created_at, updated_at
		 FROM clients WHERE id = ?`, id,
	)
	return scanClient(row)
}

func scanClient(scanner database.RowScanner) (*model.Client, error) {
	var c model.Client
	var comp sql.NullString
	var created, updated string
	if err := scanner.Scan(&c.ID, &c.Name, &c.Email, &c.PasswordHash, &c.Phone, &c.CEP, &c.Street, &c.Number,
		&comp, &c.Neighborhood, &c.City, &c.State, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, database.ErrNotFound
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
