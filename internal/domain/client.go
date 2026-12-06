package domain

import "time"

// Client is a customer account.
type Client struct {
	ID           int64
	Name         string
	Email        string
	PasswordHash string
	Phone        string
	CEP          string
	Street       string
	Number       string
	Complement   string
	Neighborhood string
	City         string
	State        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}