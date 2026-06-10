package model

type Guest struct {
	ID         string `db:"id"`
	FirstName  string `db:"first_name"`
	LastName   string `db:"last_name"`
	Email      string `db:"email"`
	Phone      string `db:"phone"`
	Nationality string `db:"nationality"`
	PassportNo string `db:"passport_no"`
	CreatedAt  string `db:"created_at"`
}

type GuestResponse struct {
	ID         string `json:"id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Email      string `json:"email"`
	Phone      string `json:"phone,omitempty"`
	Nationality string `json:"nationality,omitempty"`
	PassportNo string `json:"passport_no,omitempty"`
	CreatedAt  string `json:"created_at"`
}

type CreateGuestRequest struct {
	FirstName  string `json:"first_name" binding:"required"`
	LastName   string `json:"last_name" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	Phone      string `json:"phone"`
	Nationality string `json:"nationality"`
	PassportNo string `json:"passport_no"`
}

func (g *Guest) ToResponse() GuestResponse {
	return GuestResponse{
		ID:         g.ID,
		FirstName:  g.FirstName,
		LastName:   g.LastName,
		Email:      g.Email,
		Phone:      g.Phone,
		Nationality: g.Nationality,
		PassportNo: g.PassportNo,
		CreatedAt:  g.CreatedAt,
	}
}
