package model

import "time"

type Event struct {
	ID          int
	Title       string
	location    string
	Description string
	DateTime	time.Time
	Price	   float64
	Stock	   int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}