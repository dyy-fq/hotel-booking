package service

import (
	"context"
	"database/sql"
	"errors"

	"hotel-api/internal/model"
	"hotel-api/internal/repository"

	"github.com/google/uuid"
)

type GuestService struct {
	repo       repository.GuestRepository
	bookingRepo repository.BookingRepository
}

func NewGuestService(repo repository.GuestRepository, bookingRepo repository.BookingRepository) *GuestService {
	return &GuestService{repo: repo, bookingRepo: bookingRepo}
}

func (s *GuestService) CreateGuest(ctx context.Context, req model.CreateGuestRequest) (*model.Guest, error) {
	existing, err := s.repo.GetByEmail(ctx, req.Email)
	if err == nil && existing != nil {
		return nil, ErrConflict
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	guest := &model.Guest{
		ID:         uuid.New().String(),
		FirstName:  req.FirstName,
		LastName:   req.LastName,
		Email:      req.Email,
		Phone:      req.Phone,
		Nationality: req.Nationality,
		PassportNo: req.PassportNo,
	}

	if err := s.repo.Create(ctx, guest); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, guest.ID)
}

func (s *GuestService) GetGuest(ctx context.Context, id string) (*model.Guest, error) {
	guest, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return guest, nil
}

func (s *GuestService) GetGuestBookings(ctx context.Context, guestID string) ([]model.Booking, error) {
	_, err := s.repo.GetByID(ctx, guestID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return s.bookingRepo.GetByGuestID(ctx, guestID)
}
