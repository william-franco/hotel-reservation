package dto

type CreateReservationRequest struct {
	RoomID   int64  `json:"room_id" example:"1"`
	CheckIn  string `json:"check_in" example:"2026-12-10"`
	CheckOut string `json:"check_out" example:"2026-12-13"`
}

type ReservationResponse struct {
	ID              int64  `json:"id"`
	RoomID          int64  `json:"room_id"`
	ClientID        int64  `json:"client_id"`
	CheckIn         string `json:"check_in"`
	CheckOut        string `json:"check_out"`
	Nights          int    `json:"nights"`
	TotalPriceCents int64  `json:"total_price_cents"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type ReservationListResponse struct {
	Items  []ReservationResponse `json:"items"`
	Limit  int                   `json:"limit"`
	Offset int                   `json:"offset"`
}
