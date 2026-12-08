package catalog_service_api

import (
	"time"

	"ticketOrderer/internal/models"
	pb "ticketOrderer/internal/pb/catalog_api"
)

func mapSeats(seats []models.Seat) []*pb.Seat {
	result := make([]*pb.Seat, 0, len(seats))
	for _, seat := range seats {
		result = append(result, mapSeat(seat))
	}
	return result
}

func mapEvent(event models.Event) *pb.Event {
	return &pb.Event{
		Id: event.ID, Name: event.Name,
		EventDate: event.EventDate.UTC().Format(time.RFC3339Nano),
		Seats:     mapSeats(event.Seats),
	}
}
