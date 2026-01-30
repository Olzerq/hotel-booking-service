package model

import "time"

type Hotel struct {
	ID          int64
	Name        string
	City        string
	Description string
	IsActive    bool
	CreatedAt   time.Time
}
