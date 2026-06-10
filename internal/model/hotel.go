package model

import "encoding/json"

type Hotel struct {
	ID          string `db:"id"`
	Name        string `db:"name"`
	Description string `db:"description"`
	Address     string `db:"address"`
	City        string `db:"city"`
	Country     string `db:"country"`
	StarRating  int    `db:"star_rating"`
	Amenities   string `db:"amenities"`
	Images      string `db:"images"`
	CreatedAt   string `db:"created_at"`
	UpdatedAt   string `db:"updated_at"`
}

type HotelResponse struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Address     string   `json:"address"`
	City        string   `json:"city"`
	Country     string   `json:"country"`
	StarRating  int      `json:"star_rating"`
	Amenities   []string `json:"amenities"`
	Images      []string `json:"images"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

func (h *Hotel) ToResponse() HotelResponse {
	return HotelResponse{
		ID:          h.ID,
		Name:        h.Name,
		Description: h.Description,
		Address:     h.Address,
		City:        h.City,
		Country:     h.Country,
		StarRating:  h.StarRating,
		Amenities:   parseJSONArray(h.Amenities),
		Images:      parseJSONArray(h.Images),
		CreatedAt:   h.CreatedAt,
		UpdatedAt:   h.UpdatedAt,
	}
}

func parseJSONArray(s string) []string {
	var arr []string
	if err := json.Unmarshal([]byte(s), &arr); err != nil {
		return []string{}
	}
	return arr
}

func ToJSONString(arr []string) string {
	b, _ := json.Marshal(arr)
	return string(b)
}
