package model

import "time"

type Booking struct {
	ID        int64
	UserID    int64
	HotelID   int64
	DateFrom  time.Time
	DateTo    time.Time
	CreatedAt time.Time
}
