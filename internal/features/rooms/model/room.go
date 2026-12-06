package model

import "time"

// Room is an individual hotel room.
type Room struct {
	ID                int64
	RoomNumber        string
	BedCount          int
	NightlyPriceCents int64
	Description       string
	CreatedByAdminID  int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
