package model

import "time"

type Availability struct {
	ID       int64
	HotelID  int64
	DateFrom time.Time
	DateTo   time.Time
}
