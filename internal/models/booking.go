package models

import (
	"errors"
	"time"
)

var (
	ErrInvalidInput   = errors.New("invalid input")
	ErrSeatNotFound   = errors.New("seat not found")
	ErrSeatTaken      = errors.New("seat unavailable")
	ErrOrderNotFound  = errors.New("order not found")
	ErrOrderExpired   = errors.New("reservation expired")
	ErrUpstream       = errors.New("catalog unavailable")
	ErrTicketNotFound = errors.New("ticket not found")
	ErrTicketUsed     = errors.New("ticket already used")
)

const (
	OrderReserved   = "reserved"
	OrderStatusPaid = "paid"
	OrderExpired    = "expired"
	OrderPaidType   = "OrderPaid"
)

type Order struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	EventID      int64     `json:"event_id"`
	SeatID       int64     `json:"seat_id"`
	PriceKopecks int64     `json:"price_kopecks"`
	Status       string    `json:"status"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type OrderPaid struct {
	Type    string `json:"type"`
	OrderID int64  `json:"order_id"`
	UserID  int64  `json:"user_id"`
	EventID int64  `json:"event_id"`
	SeatID  int64  `json:"seat_id"`
}

type Availability struct {
	ID           int64  `json:"id"`
	Sector       string `json:"sector"`
	RowNum       int32  `json:"row_num"`
	SeatNum      int32  `json:"seat_num"`
	PriceKopecks int64  `json:"price_kopecks"`
	Available    bool   `json:"available"`
}

type Ticket struct {
	ID      string     `json:"id"`
	OrderID int64      `json:"order_id"`
	UserID  int64      `json:"user_id"`
	EventID int64      `json:"event_id"`
	SeatID  int64      `json:"seat_id"`
	QRUUID  string     `json:"qr_uuid"`
	UsedAt  *time.Time `json:"used_at"`
}
