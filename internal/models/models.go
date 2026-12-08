package models

import (
	"errors"
	"time"
)

var ErrEventNotFound = errors.New("event not found")

type Event struct {
	ID        int64
	Name      string
	EventDate time.Time
	Seats     []Seat
}

type Seat struct {
	ID           int64
	Sector       string
	RowNum       int32
	SeatNum      int32
	PriceKopecks int64
}
