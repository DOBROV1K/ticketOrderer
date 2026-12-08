package catalog_client

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ticketOrderer/internal/models"
	pb "ticketOrderer/internal/pb/catalog_api"
)

type Client struct {
	client pb.CatalogServiceClient
}

func New(client pb.CatalogServiceClient) *Client {
	return &Client{client: client}
}

func (client *Client) ListSeats(ctx context.Context, eventID int64) ([]models.Seat, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := client.client.ListSeats(ctx, &pb.ListSeatsRequest{EventId: eventID})
	if err != nil {
		return nil, mapError(err, models.ErrEventNotFound)
	}
	seats := make([]models.Seat, 0, len(response.GetSeats()))
	for _, seat := range response.GetSeats() {
		seats = append(seats, mapSeat(seat))
	}
	return seats, nil
}

func (client *Client) GetSeat(ctx context.Context, eventID, seatID int64) (models.Seat, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	seat, err := client.client.GetSeat(ctx, &pb.GetSeatRequest{EventId: eventID, SeatId: seatID})
	if err != nil {
		return models.Seat{}, mapError(err, models.ErrSeatNotFound)
	}
	return mapSeat(seat), nil
}

func mapSeat(seat *pb.Seat) models.Seat {
	return models.Seat{ID: seat.GetId(), Sector: seat.GetSector(), RowNum: seat.GetRowNum(),
		SeatNum: seat.GetSeatNum(), PriceKopecks: seat.GetPriceKopecks()}
}

func mapError(err, notFound error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return notFound
	case codes.InvalidArgument:
		return fmt.Errorf("%w: %s", models.ErrInvalidInput, status.Convert(err).Message())
	default:
		return fmt.Errorf("%w: %v", models.ErrUpstream, err)
	}
}
