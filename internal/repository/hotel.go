package repository

import (
	"context"
	"fmt"

	"hotel-api/internal/model"

	"github.com/jmoiron/sqlx"
)

type HotelRepository interface {
	GetAll(ctx context.Context, city, country string, starRating int) ([]model.Hotel, error)
	GetByID(ctx context.Context, id string) (*model.Hotel, error)
	GetRooms(ctx context.Context, hotelID string) ([]model.Room, error)
}

type sqlxHotelRepo struct {
	db *sqlx.DB
}

func NewHotelRepository(db *sqlx.DB) HotelRepository {
	return &sqlxHotelRepo{db: db}
}

func (r *sqlxHotelRepo) GetAll(ctx context.Context, city, country string, starRating int) ([]model.Hotel, error) {
	query := "SELECT * FROM hotels WHERE 1=1"
	args := []interface{}{}

	if city != "" {
		query += " AND city = ?"
		args = append(args, city)
	}
	if country != "" {
		query += " AND country = ?"
		args = append(args, country)
	}
	if starRating > 0 {
		query += " AND star_rating = ?"
		args = append(args, starRating)
	}

	query += " ORDER BY name"

	var hotels []model.Hotel
	err := r.db.SelectContext(ctx, &hotels, query, args...)
	if err != nil {
		return nil, fmt.Errorf("hotel GetAll: %w", err)
	}
	return hotels, nil
}

func (r *sqlxHotelRepo) GetByID(ctx context.Context, id string) (*model.Hotel, error) {
	var hotel model.Hotel
	err := r.db.GetContext(ctx, &hotel, "SELECT * FROM hotels WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &hotel, nil
}

func (r *sqlxHotelRepo) GetRooms(ctx context.Context, hotelID string) ([]model.Room, error) {
	var rooms []model.Room
	err := r.db.SelectContext(ctx, &rooms, "SELECT * FROM rooms WHERE hotel_id = ? AND status = 'active' ORDER BY room_number", hotelID)
	if err != nil {
		return nil, fmt.Errorf("hotel GetRooms: %w", err)
	}
	return rooms, nil
}
