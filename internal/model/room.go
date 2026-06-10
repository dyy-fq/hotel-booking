package model

type RoomType string

const (
	RoomTypeSingle RoomType = "single"
	RoomTypeDouble RoomType = "double"
	RoomTypeSuite  RoomType = "suite"
	RoomTypeDeluxe RoomType = "deluxe"
)

type Room struct {
	ID            string  `db:"id"`
	HotelID       string  `db:"hotel_id"`
	RoomNumber    string  `db:"room_number"`
	Type          string  `db:"type"`
	Capacity      int     `db:"capacity"`
	PricePerNight float64 `db:"price_per_night"`
	Currency      string  `db:"currency"`
	Amenities     string  `db:"amenities"`
	Images        string  `db:"images"`
	Status        string  `db:"status"`
	CreatedAt     string  `db:"created_at"`
}

type RoomResponse struct {
	ID            string   `json:"id"`
	HotelID       string   `json:"hotel_id"`
	RoomNumber    string   `json:"room_number"`
	Type          string   `json:"type"`
	Capacity      int      `json:"capacity"`
	PricePerNight float64  `json:"price_per_night"`
	Currency      string   `json:"currency"`
	Amenities     []string `json:"amenities"`
	Images        []string `json:"images"`
	Status        string   `json:"status"`
	CreatedAt     string   `json:"created_at"`
}

func (r *Room) ToResponse() RoomResponse {
	return RoomResponse{
		ID:            r.ID,
		HotelID:       r.HotelID,
		RoomNumber:    r.RoomNumber,
		Type:          r.Type,
		Capacity:      r.Capacity,
		PricePerNight: r.PricePerNight,
		Currency:      r.Currency,
		Amenities:     parseJSONArray(r.Amenities),
		Images:        parseJSONArray(r.Images),
		Status:        r.Status,
		CreatedAt:     r.CreatedAt,
	}
}
