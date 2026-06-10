package repository

import (
	"context"

	"hotel-api/internal/model"

	"github.com/jmoiron/sqlx"
)

type RoomRepository interface {
	GetByID(ctx context.Context, id string) (*model.Room, error)
	GetAvailability(ctx context.Context, roomID, checkIn, checkOut string) ([]model.Availability, error)
}

type sqlxRoomRepo struct {
	db *sqlx.DB
}

func NewRoomRepository(db *sqlx.DB) RoomRepository {
	return &sqlxRoomRepo{db: db}
}

func (r *sqlxRoomRepo) GetByID(ctx context.Context, id string) (*model.Room, error) {
	var room model.Room
	err := r.db.GetContext(ctx, &room, "SELECT * FROM rooms WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &room, nil
}

func (r *sqlxRoomRepo) GetAvailability(ctx context.Context, roomID, checkIn, checkOut string) ([]model.Availability, error) {
	var avail []model.Availability
	err := r.db.SelectContext(ctx, &avail,
		"SELECT * FROM availability WHERE room_id = ? AND date >= ? AND date < ? ORDER BY date",
		roomID, checkIn, checkOut)
	if err != nil {
		return nil, err
	}
	return avail, nil
}
