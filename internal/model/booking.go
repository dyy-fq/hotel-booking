package model

type BookingStatus string

const (
	BookingStatusConfirmed  BookingStatus = "confirmed"
	BookingStatusCancelled  BookingStatus = "cancelled"
	BookingStatusCheckedIn  BookingStatus = "checked_in"
	BookingStatusCheckedOut BookingStatus = "checked_out"
)

type Booking struct {
	ID              string  `db:"id"`
	HotelID         string  `db:"hotel_id"`
	RoomID          string  `db:"room_id"`
	GuestID         string  `db:"guest_id"`
	CheckIn         string  `db:"check_in"`
	CheckOut        string  `db:"check_out"`
	Nights          int     `db:"nights"`
	GuestsCount     int     `db:"guests_count"`
	TotalPrice      float64 `db:"total_price"`
	Currency        string  `db:"currency"`
	Status          string  `db:"status"`
	SpecialRequests string  `db:"special_requests"`
	ConfirmationNo  string  `db:"confirmation_no"`
	CreatedAt       string  `db:"created_at"`
	UpdatedAt       string  `db:"updated_at"`
	CancelledAt     *string `db:"cancelled_at"`
}

type BookingResponse struct {
	ID              string  `json:"id"`
	HotelID         string  `json:"hotel_id"`
	RoomID          string  `json:"room_id"`
	GuestID         string  `json:"guest_id"`
	CheckIn         string  `json:"check_in"`
	CheckOut        string  `json:"check_out"`
	Nights          int     `json:"nights"`
	GuestsCount     int     `json:"guests_count"`
	TotalPrice      float64 `json:"total_price"`
	Currency        string  `json:"currency"`
	Status          string  `json:"status"`
	SpecialRequests string  `json:"special_requests,omitempty"`
	ConfirmationNo  string  `json:"confirmation_no"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
	CancelledAt     *string `json:"cancelled_at,omitempty"`
}

type CreateBookingRequest struct {
	RoomID          string `json:"room_id" binding:"required"`
	GuestID         string `json:"guest_id" binding:"required"`
	CheckIn         string `json:"check_in" binding:"required"`
	CheckOut        string `json:"check_out" binding:"required"`
	GuestsCount     int    `json:"guests_count" binding:"required,min=1"`
	SpecialRequests string `json:"special_requests"`
}

func (b *Booking) ToResponse() BookingResponse {
	return BookingResponse{
		ID:              b.ID,
		HotelID:         b.HotelID,
		RoomID:          b.RoomID,
		GuestID:         b.GuestID,
		CheckIn:         b.CheckIn,
		CheckOut:        b.CheckOut,
		Nights:          b.Nights,
		GuestsCount:     b.GuestsCount,
		TotalPrice:      b.TotalPrice,
		Currency:        b.Currency,
		Status:          b.Status,
		SpecialRequests: b.SpecialRequests,
		ConfirmationNo:  b.ConfirmationNo,
		CreatedAt:       b.CreatedAt,
		UpdatedAt:       b.UpdatedAt,
		CancelledAt:     b.CancelledAt,
	}
}
