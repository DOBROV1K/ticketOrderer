package booking_service_api

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticketOrderer/internal/api/httpapi"
	"ticketOrderer/internal/models"
	pb "ticketOrderer/internal/pb/booking_api"
)

type bookingService interface {
	Reserve(ctx context.Context, userID, eventID, seatID int64) (models.Order, error)
	GetOrder(ctx context.Context, userID, orderID int64) (models.Order, error)
	Pay(ctx context.Context, userID, orderID int64) (models.Order, error)
	Availability(ctx context.Context, eventID int64) ([]models.Availability, error)
}

type BookingServiceAPI struct {
	pb.UnimplementedBookingServiceServer
	service bookingService
}

func NewBookingServiceAPI(service bookingService) *BookingServiceAPI {
	return &BookingServiceAPI{service: service}
}

func (api *BookingServiceAPI) Availability(ctx context.Context, req *pb.AvailabilityRequest) (*pb.AvailabilityResponse, error) {
	if req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id must be a positive integer")
	}
	seats, err := api.service.Availability(ctx, req.GetId())
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	response := &pb.AvailabilityResponse{Seats: make([]*pb.AvailableSeat, 0, len(seats))}
	for _, seat := range seats {
		response.Seats = append(response.Seats, &pb.AvailableSeat{
			Id: seat.ID, Sector: seat.Sector, RowNum: seat.RowNum, SeatNum: seat.SeatNum,
			PriceKopecks: &seat.PriceKopecks, Available: &seat.Available,
		})
	}
	return response, nil
}

func (api *BookingServiceAPI) Reserve(ctx context.Context, req *pb.ReserveRequest) (*pb.Order, error) {
	userID, err := httpapi.UserID(ctx)
	if err != nil {
		return nil, err
	}
	order, err := api.service.Reserve(ctx, userID, req.GetEventId(), req.GetSeatId())
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	httpapi.Created(ctx, fmt.Sprintf("/orders/%d", order.ID))
	return mapOrder(order), nil
}

func (api *BookingServiceAPI) GetOrder(ctx context.Context, req *pb.OrderRequest) (*pb.Order, error) {
	return orderResponse(ctx, req.GetId(), api.service.GetOrder)
}

func (api *BookingServiceAPI) Pay(ctx context.Context, req *pb.OrderRequest) (*pb.Order, error) {
	return orderResponse(ctx, req.GetId(), api.service.Pay)
}

func orderResponse(ctx context.Context, id int64, action func(context.Context, int64, int64) (models.Order, error)) (*pb.Order, error) {
	userID, err := httpapi.UserID(ctx)
	if err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id must be a positive integer")
	}
	order, err := action(ctx, userID, id)
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	return mapOrder(order), nil
}

func mapOrder(order models.Order) *pb.Order {
	return &pb.Order{
		Id: order.ID, UserId: order.UserID, EventId: order.EventID, SeatId: order.SeatID,
		PriceKopecks: &order.PriceKopecks, Status: order.Status, ExpiresAt: order.ExpiresAt.Format(time.RFC3339Nano),
	}
}
