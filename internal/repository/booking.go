package repository

import (
	"context"
	"fmt"

	"hotel-api/internal/model"

	"github.com/jmoiron/sqlx"
)

type BookingRepository interface {
	CheckAvailability(ctx context.Context, roomID, checkIn, checkOut string) (bool, error)
	Create(ctx context.Context, booking *model.Booking) error
	GetByID(ctx context.Context, id string) (*model.Booking, error)
	GetByConfirmationNo(ctx context.Context, confirmNo string) (*model.Booking, error)
	GetByGuestID(ctx context.Context, guestID string) ([]model.Booking, error)
	Cancel(ctx context.Context, id string) error
}

type sqlxBookingRepo struct {
	db *sqlx.DB
}

func NewBookingRepository(db *sqlx.DB) BookingRepository {
	return &sqlxBookingRepo{db: db}
}

func (r *sqlxBookingRepo) CheckAvailability(ctx context.Context, roomID, checkIn, checkOut string) (bool, error) {
	var unavailableCount int
	err := r.db.GetContext(ctx, &unavailableCount,
		`SELECT COUNT(*) FROM availability
		 WHERE room_id = ? AND date >= ? AND date < ? AND is_available = 0`,
		roomID, checkIn, checkOut)
	if err != nil {
		return false, fmt.Errorf("check availability: %w", err)
	}

	if unavailableCount > 0 {
		return false, nil
	}

	var totalDays int
	err = r.db.GetContext(ctx, &totalDays,
		`SELECT COUNT(*) FROM availability
		 WHERE room_id = ? AND date >= ? AND date < ?`,
		roomID, checkIn, checkOut)
	if err != nil {
		return false, fmt.Errorf("check availability dates: %w", err)
	}

	if totalDays == 0 {
		return false, nil
	}

	return true, nil
}

func (r *sqlxBookingRepo) Create(ctx context.Context, booking *model.Booking) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO bookings (id, hotel_id, room_id, guest_id, check_in, check_out, nights, guests_count, total_price, currency, status, special_requests, confirmation_no, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
		booking.ID, booking.HotelID, booking.RoomID, booking.GuestID,
		booking.CheckIn, booking.CheckOut, booking.Nights, booking.GuestsCount,
		booking.TotalPrice, booking.Currency, booking.Status,
		booking.SpecialRequests, booking.ConfirmationNo)
	if err != nil {
		return fmt.Errorf("insert booking: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE availability SET is_available = 0
		 WHERE room_id = ? AND date >= ? AND date < ?`,
		booking.RoomID, booking.CheckIn, booking.CheckOut)
	if err != nil {
		return fmt.Errorf("update availability: %w", err)
	}

	return tx.Commit()
}

func (r *sqlxBookingRepo) GetByID(ctx context.Context, id string) (*model.Booking, error) {
	var booking model.Booking
	err := r.db.GetContext(ctx, &booking, "SELECT * FROM bookings WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *sqlxBookingRepo) GetByConfirmationNo(ctx context.Context, confirmNo string) (*model.Booking, error) {
	var booking model.Booking
	err := r.db.GetContext(ctx, &booking, "SELECT * FROM bookings WHERE confirmation_no = ?", confirmNo)
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *sqlxBookingRepo) GetByGuestID(ctx context.Context, guestID string) ([]model.Booking, error) {
	var bookings []model.Booking
	err := r.db.SelectContext(ctx, &bookings, "SELECT * FROM bookings WHERE guest_id = ? ORDER BY created_at DESC", guestID)
	if err != nil {
		return nil, err
	}
	return bookings, nil
}

func (r *sqlxBookingRepo) Cancel(ctx context.Context, id string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	var booking model.Booking
	err = tx.GetContext(ctx, &booking, "SELECT * FROM bookings WHERE id = ?", id)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE bookings SET status = 'cancelled', cancelled_at = datetime('now'), updated_at = datetime('now') WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("cancel booking: %w", err)
	}

	_, err = tx.ExecContext(ctx,
		`UPDATE availability SET is_available = 1
		 WHERE room_id = ? AND date >= ? AND date < ?`,
		booking.RoomID, booking.CheckIn, booking.CheckOut)
	if err != nil {
		return fmt.Errorf("restore availability: %w", err)
	}

	return tx.Commit()
}
