package service

import (
	"context"
	"errors"
	"hotelBook/internal/model"
	"hotelBook/internal/repository"
	"time"
)

var ErrInvalidDateRange = errors.New("invalid date range")

type AvailabilityService struct {
	repo *repository.AvailabilityRepository
}

func NewAvailabilityService(repo *repository.AvailabilityRepository) *AvailabilityService {
	return &AvailabilityService{repo: repo}
}

func (s *AvailabilityService) Add(
	ctx context.Context,
	hotelID int64,
	from, to time.Time,
) error {

	if !from.Before(to) {
		return ErrInvalidDateRange
	}

	return s.repo.Add(ctx, hotelID, from.Format("2006-01-02"), to.Format("2006-01-02"))
}

func (s *AvailabilityService) ListByHotel(
	ctx context.Context,
	hotelID int64,
) ([]model.Availability, error) {
	return s.repo.ListByHotel(ctx, hotelID)
}
