package model

type Availability struct {
	ID          string   `db:"id"`
	RoomID      string   `db:"room_id"`
	Date        string   `db:"date"`
	IsAvailable int      `db:"is_available"`
	Price       *float64 `db:"price"`
}

type AvailabilityResponse struct {
	ID          string   `json:"id"`
	RoomID      string   `json:"room_id"`
	Date        string   `json:"date"`
	IsAvailable bool     `json:"is_available"`
	Price       *float64 `json:"price,omitempty"`
}

func (a *Availability) ToResponse() AvailabilityResponse {
	return AvailabilityResponse{
		ID:          a.ID,
		RoomID:      a.RoomID,
		Date:        a.Date,
		IsAvailable: a.IsAvailable == 1,
		Price:       a.Price,
	}
}
