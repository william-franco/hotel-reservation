package dto

type CreateRoomRequest struct {
	RoomNumber        string `json:"room_number" example:"101"`
	BedCount          int    `json:"bed_count" example:"2"`
	NightlyPriceCents int64  `json:"nightly_price_cents" example:"15000"`
	Description       string `json:"description,omitempty"`
}

type UpdateRoomRequest struct {
	RoomNumber        string `json:"room_number"`
	BedCount          int    `json:"bed_count"`
	NightlyPriceCents int64  `json:"nightly_price_cents"`
	Description       string `json:"description,omitempty"`
}

type RoomResponse struct {
	ID                int64  `json:"id"`
	RoomNumber        string `json:"room_number"`
	BedCount          int    `json:"bed_count"`
	NightlyPriceCents int64  `json:"nightly_price_cents"`
	Description       string `json:"description,omitempty"`
	CreatedByAdminID  int64  `json:"created_by_admin_id"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

type RoomListResponse struct {
	Items  []RoomResponse `json:"items"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}
