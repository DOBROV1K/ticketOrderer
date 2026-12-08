package catalog_service_api

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticketOrderer/internal/api/httpapi"
	"ticketOrderer/internal/models"
	pb "ticketOrderer/internal/pb/catalog_api"
)

func (api *CatalogServiceAPI) ListSeats(ctx context.Context, req *pb.ListSeatsRequest) (*pb.ListSeatsResponse, error) {
	event, err := api.service.GetEventByID(ctx, req.GetEventId())
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	return &pb.ListSeatsResponse{Seats: mapSeats(event.Seats)}, nil
}

func (api *CatalogServiceAPI) GetSeat(ctx context.Context, req *pb.GetSeatRequest) (*pb.Seat, error) {
	if req.GetSeatId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "seat_id must be positive")
	}
	event, err := api.service.GetEventByID(ctx, req.GetEventId())
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	for _, seat := range event.Seats {
		if seat.ID == req.GetSeatId() {
			return mapSeat(seat), nil
		}
	}
	return nil, status.Error(codes.NotFound, "seat not found")
}

func mapSeat(seat models.Seat) *pb.Seat {
	return &pb.Seat{Id: seat.ID, Sector: seat.Sector, RowNum: seat.RowNum, SeatNum: seat.SeatNum, PriceKopecks: &seat.PriceKopecks}
}
