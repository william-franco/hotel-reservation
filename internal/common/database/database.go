package database

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/william-franco/hotel-reservation/internal/common/config"
	"golang.org/x/crypto/bcrypt"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

// DB wraps the SQLite connection pool.
type DB struct {
	SQL *sql.DB
}

// Open opens or creates the database at path, runs migrations, and seeds the admin user.
func Open(path string) (*DB, error) {
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1)
	db := &DB{SQL: conn}
	if err := db.Migrate(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := db.SeedAdmin(context.Background()); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return db, nil
}

// Close closes the underlying connection.
func (db *DB) Close() error {
	return db.SQL.Close()
}

// Migrate applies schema.sql.
func (db *DB) Migrate() error {
	_, err := db.SQL.Exec(schemaSQL)
	return err
}

// SeedAdmin creates the bootstrap admin from env when missing.
func (db *DB) SeedAdmin(ctx context.Context) error {
	email := config.AdminEmail()
	pass := config.AdminPassword()
	if email == "" || pass == "" {
		return nil
	}
	email = strings.ToLower(strings.TrimSpace(email))
	var id int64
	err := db.SQL.QueryRowContext(ctx, `SELECT id FROM admins WHERE email = ?`, email).Scan(&id)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = db.SQL.ExecContext(ctx,
		`INSERT INTO admins (name, email, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		"Admin", email, string(hash), now, now,
	)
	return err
}
