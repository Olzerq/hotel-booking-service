package service

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"hotelBook/internal/repository"
	"time"
)

var (
	ErrBookingConflict     = errors.New("booking dates are not available")
	ErrInvalidBookingDates = errors.New("invalid booking dates")
)

type BookingWithStatus struct {
	ID      int64     `json:"id"`
	HotelID int64     `json:"hotel_id"`
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
	Status  string    `json:"status"`
}

type BookingService struct {
	bookings     *repository.BookingRepository
	availability *repository.AvailabilityRepository
}

func NewBookingService(
	bookings *repository.BookingRepository,
	availability *repository.AvailabilityRepository,
) *BookingService {
	return &BookingService{
		bookings:     bookings,
		availability: availability,
	}
}

func (s *BookingService) Create(
	ctx context.Context,
	userID, hotelID int64,
	from, to time.Time,
) error {

	if !from.Before(to) {
		return ErrInvalidBookingDates
	}

	return s.bookings.WithTx(ctx, func(tx pgx.Tx) error {
		// проверяем availability
		ranges, err := s.availability.ListByHotel(ctx, hotelID)
		if err != nil {
			return err
		}

		allowed := false
		for _, r := range ranges {
			if !from.Before(r.DateFrom) && !to.After(r.DateTo) {
				allowed = true
				break
			}
		}

		if !allowed {
			return ErrBookingConflict
		}

		// проверяем пересечения
		hasOverlap, err := s.bookings.HasOverlapsTx(
			ctx,
			tx,
			hotelID,
			from.Format("2006-01-02"),
			to.Format("2006-01-02"),
		)
		if err != nil {
			return err
		}

		if hasOverlap {
			return ErrBookingConflict
		}

		// создаём бронь
		return s.bookings.CreateTx(
			ctx,
			tx,
			userID,
			hotelID,
			from.Format("2006-01-02"),
			to.Format("2006-01-02"),
		)
	})
}

func (s *BookingService) GetUserBookings(
	ctx context.Context,
	userID int64,
) ([]BookingWithStatus, error) {

	bookings, err := s.bookings.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	var res []BookingWithStatus

	for _, b := range bookings {
		status := "future"
		if now.After(b.DateFrom) && now.Before(b.DateTo) {
			status = "active"
		} else if now.After(b.DateTo) {
			status = "past"
		}

		res = append(res, BookingWithStatus{
			ID:      b.ID,
			HotelID: b.HotelID,
			From:    b.DateFrom,
			To:      b.DateTo,
			Status:  status,
		})
	}

	return res, nil
}
