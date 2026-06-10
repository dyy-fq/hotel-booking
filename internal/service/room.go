package service

import (
	"context"
	"database/sql"
	"errors"

	"hotel-api/internal/model"
	"hotel-api/internal/repository"
)

type RoomService struct {
	repo repository.RoomRepository
}

func NewRoomService(repo repository.RoomRepository) *RoomService {
	return &RoomService{repo: repo}
}

func (s *RoomService) GetRoom(ctx context.Context, id string) (*model.Room, error) {
	room, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return room, nil
}

func (s *RoomService) GetRoomAvailability(ctx context.Context, roomID, checkIn, checkOut string) ([]model.Availability, error) {
	_, err := s.repo.GetByID(ctx, roomID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s.repo.GetAvailability(ctx, roomID, checkIn, checkOut)
}
