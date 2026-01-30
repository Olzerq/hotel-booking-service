package repository

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"hotelBook/internal/model"
)

type AvailabilityRepository struct {
	pool *pgxpool.Pool
}

func NewAvailabilityRepository(pool *pgxpool.Pool) *AvailabilityRepository {
	return &AvailabilityRepository{pool: pool}
}

func (r *AvailabilityRepository) Add(
	ctx context.Context,
	hotelID int64,
	from, to string,
) error {

	query := `
		INSERT INTO hotel_availability (hotel_id, date_from, date_to)
		VALUES ($1, $2, $3)
	`

	_, err := r.pool.Exec(ctx, query, hotelID, from, to)
	return err
}

func (r *AvailabilityRepository) ListByHotel(
	ctx context.Context,
	hotelID int64,
) ([]model.Availability, error) {

	query := `
		SELECT id, hotel_id, date_from, date_to
		FROM hotel_availability
		WHERE hotel_id = $1
		ORDER BY date_from
	`

	rows, err := r.pool.Query(ctx, query, hotelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []model.Availability

	for rows.Next() {
		var a model.Availability
		if err := rows.Scan(
			&a.ID,
			&a.HotelID,
			&a.DateFrom,
			&a.DateTo,
		); err != nil {
			return nil, err
		}
		res = append(res, a)
	}

	return res, nil
}
