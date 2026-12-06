package domain

import "time"

// Reservation is a room booking.
type Reservation struct {
	ID              int64
	RoomID          int64
	ClientID        int64
	CheckIn         string
	CheckOut        string
	Nights          int
	TotalPriceCents int64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}