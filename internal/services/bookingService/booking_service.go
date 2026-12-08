package bookingService

import (
	"context"
	"fmt"
	"time"

	"ticketOrderer/internal/models"
)

type catalogClient interface {
	ListSeats(ctx context.Context, eventID int64) ([]models.Seat, error)
	GetSeat(ctx context.Context, eventID, seatID int64) (models.Seat, error)
}

type bookingStorage interface {
	Reserve(ctx context.Context, order models.Order, ttl time.Duration) (models.Order, error)
	GetOrder(ctx context.Context, userID, orderID int64) (models.Order, error)
	Pay(ctx context.Context, userID, orderID int64) (models.Order, error)
	OccupiedSeats(ctx context.Context, eventID int64) (map[int64]bool, error)
}

type BookingService struct {
	catalog catalogClient
	storage bookingStorage
	ttl     time.Duration
}

func NewBookingService(catalog catalogClient, storage bookingStorage, ttl time.Duration) *BookingService {
	return &BookingService{catalog: catalog, storage: storage, ttl: ttl}
}

func (service *BookingService) Reserve(ctx context.Context, userID, eventID, seatID int64) (models.Order, error) {
	if userID <= 0 || eventID <= 0 || seatID <= 0 {
		return models.Order{}, fmt.Errorf("%w: user_id, event_id and seat_id must be positive", models.ErrInvalidInput)
	}
	seat, err := service.catalog.GetSeat(ctx, eventID, seatID)
	if err != nil {
		return models.Order{}, err
	}
	order := models.Order{UserID: userID, EventID: eventID, SeatID: seatID, PriceKopecks: seat.PriceKopecks}
	return service.storage.Reserve(ctx, order, service.ttl)
}

func (service *BookingService) GetOrder(ctx context.Context, userID, orderID int64) (models.Order, error) {
	return service.storage.GetOrder(ctx, userID, orderID)
}

func (service *BookingService) Pay(ctx context.Context, userID, orderID int64) (models.Order, error) {
	return service.storage.Pay(ctx, userID, orderID)
}

func (service *BookingService) Availability(ctx context.Context, eventID int64) ([]models.Availability, error) {
	seats, err := service.catalog.ListSeats(ctx, eventID)
	if err != nil {
		return nil, err
	}
	occupied, err := service.storage.OccupiedSeats(ctx, eventID)
	if err != nil {
		return nil, err
	}
	result := make([]models.Availability, 0, len(seats))
	for _, seat := range seats {
		result = append(result, models.Availability{
			ID: seat.ID, Sector: seat.Sector, RowNum: seat.RowNum, SeatNum: seat.SeatNum,
			PriceKopecks: seat.PriceKopecks, Available: !occupied[seat.ID],
		})
	}
	return result, nil
}
