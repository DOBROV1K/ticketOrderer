package catalog_service_api

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticketOrderer/internal/api/httpapi"
	"ticketOrderer/internal/models"
	pb "ticketOrderer/internal/pb/catalog_api"
)

func (api *CatalogServiceAPI) CreateEvent(ctx context.Context, request *pb.CreateEventRequest) (*pb.Event, error) {
	eventDate, err := time.Parse(time.RFC3339Nano, request.GetEventDate())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "event_date must be an RFC 3339 timestamp")
	}
	event := models.Event{
		Name: request.GetName(), EventDate: eventDate,
		Seats: make([]models.Seat, 0, len(request.GetSeats())),
	}
	for i, seat := range request.GetSeats() {
		if seat == nil || seat.PriceKopecks == nil {
			return nil, status.Errorf(codes.InvalidArgument, "seats[%d].price_kopecks is required", i)
		}
		event.Seats = append(event.Seats, models.Seat{
			Sector: seat.GetSector(), RowNum: seat.GetRowNum(),
			SeatNum: seat.GetSeatNum(), PriceKopecks: seat.GetPriceKopecks(),
		})
	}

	created, err := api.service.CreateEvent(ctx, event)
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	httpapi.Created(ctx, fmt.Sprintf("/events/%d", created.ID))
	return mapEvent(created), nil
}
