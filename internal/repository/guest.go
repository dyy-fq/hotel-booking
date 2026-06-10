package repository

import (
	"context"

	"hotel-api/internal/model"

	"github.com/jmoiron/sqlx"
)

type GuestRepository interface {
	Create(ctx context.Context, guest *model.Guest) error
	GetByID(ctx context.Context, id string) (*model.Guest, error)
	GetByEmail(ctx context.Context, email string) (*model.Guest, error)
}

type sqlxGuestRepo struct {
	db *sqlx.DB
}

func NewGuestRepository(db *sqlx.DB) GuestRepository {
	return &sqlxGuestRepo{db: db}
}

func (r *sqlxGuestRepo) Create(ctx context.Context, guest *model.Guest) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO guests (id, first_name, last_name, email, phone, nationality, passport_no, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, datetime('now'))`,
		guest.ID, guest.FirstName, guest.LastName, guest.Email, guest.Phone, guest.Nationality, guest.PassportNo)
	return err
}

func (r *sqlxGuestRepo) GetByID(ctx context.Context, id string) (*model.Guest, error) {
	var guest model.Guest
	err := r.db.GetContext(ctx, &guest, "SELECT * FROM guests WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &guest, nil
}

func (r *sqlxGuestRepo) GetByEmail(ctx context.Context, email string) (*model.Guest, error) {
	var guest model.Guest
	err := r.db.GetContext(ctx, &guest, "SELECT * FROM guests WHERE email = ?", email)
	if err != nil {
		return nil, err
	}
	return &guest, nil
}
