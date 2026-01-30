package service

import (
	"context"
	"hotelBook/internal/model"
	"hotelBook/internal/repository"
)

type HotelService struct {
	repo *repository.HotelRepository
}

func NewHotelService(repo *repository.HotelRepository) *HotelService {
	return &HotelService{repo: repo}
}

func (s *HotelService) Create(
	ctx context.Context,
	name, city, description string,
) (*model.Hotel, error) {
	return s.repo.Create(ctx, name, city, description)
}

func (s *HotelService) ListActive(ctx context.Context) ([]model.Hotel, error) {
	return s.repo.ListActive(ctx)
}

func (s *HotelService) Deactivate(ctx context.Context, id int64) error {
	return s.repo.Deactivate(ctx, id)
}
