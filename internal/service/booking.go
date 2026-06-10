package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"hotel-api/internal/model"
	"hotel-api/internal/repository"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type BookingService struct {
	repo     repository.BookingRepository
	roomRepo repository.RoomRepository
	db       *sqlx.DB
}

func NewBookingService(repo repository.BookingRepository, roomRepo repository.RoomRepository, db *sqlx.DB) *BookingService {
	return &BookingService{repo: repo, roomRepo: roomRepo, db: db}
}

func (s *BookingService) CreateBooking(ctx context.Context, req model.CreateBookingRequest) (*model.Booking, error) {
	checkIn, err := time.Parse("2006-01-02", req.CheckIn)
	if err != nil {
		return nil, fmt.Errorf("invalid check_in date format: %w", err)
	}
	checkOut, err := time.Parse("2006-01-02", req.CheckOut)
	if err != nil {
		return nil, fmt.Errorf("invalid check_out date format: %w", err)
	}

	if !checkIn.Before(checkOut) {
		return nil, fmt.Errorf("check_in must be before check_out")
	}

	today := time.Now().Truncate(24 * time.Hour)
	if checkIn.Before(today) {
		return nil, fmt.Errorf("check_in cannot be in the past")
	}

	room, err := s.roomRepo.GetByID(ctx, req.RoomID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("room not found")
		}
		return nil, err
	}

	available, err := s.repo.CheckAvailability(ctx, req.RoomID, req.CheckIn, req.CheckOut)
	if err != nil {
		return nil, err
	}
	if !available {
		return nil, fmt.Errorf("room is not available for the selected dates")
	}

	nights := int(checkOut.Sub(checkIn).Hours() / 24)

	avail, _ := s.roomRepo.GetAvailability(ctx, req.RoomID, req.CheckIn, req.CheckOut)
	totalPrice := 0.0
	for _, a := range avail {
		if a.Price != nil {
			totalPrice += *a.Price
		} else {
			totalPrice += room.PricePerNight
		}
	}

	confirmNo, err := s.generateConfirmationNo(ctx)
	if err != nil {
		return nil, fmt.Errorf("generate confirmation: %w", err)
	}

	booking := &model.Booking{
		ID:              uuid.New().String(),
		HotelID:         room.HotelID,
		RoomID:          req.RoomID,
		GuestID:         req.GuestID,
		CheckIn:         req.CheckIn,
		CheckOut:        req.CheckOut,
		Nights:          nights,
		GuestsCount:     req.GuestsCount,
		TotalPrice:      totalPrice,
		Currency:        room.Currency,
		Status:          string(model.BookingStatusConfirmed),
		SpecialRequests: req.SpecialRequests,
		ConfirmationNo:  confirmNo,
	}

	if err := s.repo.Create(ctx, booking); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, booking.ID)
}

func (s *BookingService) GetBooking(ctx context.Context, id string) (*model.Booking, error) {
	booking, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return booking, nil
}

func (s *BookingService) GetBookingByConfirmation(ctx context.Context, confirmNo string) (*model.Booking, error) {
	booking, err := s.repo.GetByConfirmationNo(ctx, confirmNo)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return booking, nil
}

func (s *BookingService) CancelBooking(ctx context.Context, id string) (*model.Booking, error) {
	booking, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if booking.Status != string(model.BookingStatusConfirmed) && booking.Status != string(model.BookingStatusCheckedIn) {
		return nil, ErrConflict
	}

	if err := s.repo.Cancel(ctx, id); err != nil {
		return nil, err
	}

	return s.repo.GetByID(ctx, id)
}

func (s *BookingService) generateConfirmationNo(ctx context.Context) (string, error) {
	_, err := s.db.ExecContext(ctx, "INSERT INTO booking_sequence (placeholder) VALUES ('x')")
	if err != nil {
		return "", err
	}

	var seq int
	err = s.db.GetContext(ctx, &seq, "SELECT last_insert_rowid()")
	if err != nil {
		return "", err
	}

	year := time.Now().Year()
	return fmt.Sprintf("HTL-%d-%06d", year, seq), nil
}
