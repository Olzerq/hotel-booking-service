package repository

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"hotelBook/internal/model"
)

type HotelRepository struct {
	pool *pgxpool.Pool
}

func NewHotelRepository(pool *pgxpool.Pool) *HotelRepository {
	return &HotelRepository{pool: pool}
}

func (r *HotelRepository) Create(
	ctx context.Context,
	name, city, description string,
) (*model.Hotel, error) {

	query := `
		INSERT INTO hotels (name, city, description)
		VALUES ($1, $2, $3)
		RETURNING id, is_active, created_at
	`

	hotel := &model.Hotel{
		Name:        name,
		City:        city,
		Description: description,
	}

	err := r.pool.QueryRow(ctx, query, name, city, description).
		Scan(&hotel.ID, &hotel.IsActive, &hotel.CreatedAt)

	if err != nil {
		return nil, err
	}

	return hotel, nil
}

func (r *HotelRepository) ListActive(ctx context.Context) ([]model.Hotel, error) {
	query := `
		SELECT id, name, city, description, is_active, created_at
		FROM hotels
		WHERE is_active = true
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hotels []model.Hotel

	for rows.Next() {
		var h model.Hotel
		if err := rows.Scan(
			&h.ID,
			&h.Name,
			&h.City,
			&h.Description,
			&h.IsActive,
			&h.CreatedAt,
		); err != nil {
			return nil, err
		}
		hotels = append(hotels, h)
	}

	return hotels, nil
}

func (r *HotelRepository) Deactivate(ctx context.Context, id int64) error {
	query := `
		UPDATE hotels
		SET is_active = false
		WHERE id = $1
	`

	_, err := r.pool.Exec(ctx, query, id)
	return err
}
