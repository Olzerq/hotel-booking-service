package repository

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"hotelBook/internal/model"
)

type BookingRepository struct {
	pool *pgxpool.Pool
}

func NewBookingRepository(pool *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{pool: pool}
}

func (r *BookingRepository) WithTx(
	ctx context.Context,
	fn func(tx pgx.Tx) error,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *BookingRepository) CreateTx(
	ctx context.Context,
	tx pgx.Tx,
	userID, hotelID int64,
	from, to string,
) error {

	query := `
		INSERT INTO bookings (user_id, hotel_id, date_from, date_to)
		VALUES ($1, $2, $3, $4)
	`

	_, err := tx.Exec(ctx, query, userID, hotelID, from, to)
	return err
}

func (r *BookingRepository) HasOverlapsTx(
	ctx context.Context,
	tx pgx.Tx,
	hotelID int64,
	from, to string,
) (bool, error) {

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM bookings
			WHERE hotel_id = $1
			  AND date_from < $3
			  AND date_to > $2
		)
	`

	var exists bool
	err := tx.QueryRow(ctx, query, hotelID, from, to).Scan(&exists)
	return exists, err
}

func (r *BookingRepository) ListByUser(
	ctx context.Context,
	userID int64,
) ([]model.Booking, error) {

	query := `
		SELECT id, user_id, hotel_id, date_from, date_to, created_at
		FROM bookings
		WHERE user_id = $1
		ORDER BY date_from DESC
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []model.Booking

	for rows.Next() {
		var b model.Booking
		if err := rows.Scan(
			&b.ID,
			&b.UserID,
			&b.HotelID,
			&b.DateFrom,
			&b.DateTo,
			&b.CreatedAt,
		); err != nil {
			return nil, err
		}
		res = append(res, b)
	}

	return res, nil
}
