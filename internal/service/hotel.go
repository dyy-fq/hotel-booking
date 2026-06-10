package service

import (
	"context"
	"database/sql"
	"errors"

	"hotel-api/internal/model"
	"hotel-api/internal/repository"
)

type HotelService struct {
	repo repository.HotelRepository
}

func NewHotelService(repo repository.HotelRepository) *HotelService {
	return &HotelService{repo: repo}
}

func (s *HotelService) ListHotels(ctx context.Context, city, country string, starRating int) ([]model.Hotel, error) {
	return s.repo.GetAll(ctx, city, country, starRating)
}

func (s *HotelService) GetHotel(ctx context.Context, id string) (*model.Hotel, error) {
	hotel, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return hotel, nil
}

func (s *HotelService) GetHotelRooms(ctx context.Context, hotelID string) ([]model.Room, error) {
	_, err := s.repo.GetByID(ctx, hotelID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s.repo.GetRooms(ctx, hotelID)
}
