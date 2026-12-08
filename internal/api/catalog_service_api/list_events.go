package catalog_service_api

import (
	"context"
	"time"

	"ticketOrderer/internal/api/httpapi"
	pb "ticketOrderer/internal/pb/catalog_api"
)

func (api *CatalogServiceAPI) ListEvents(ctx context.Context, _ *pb.ListEventsRequest) (*pb.ListEventsResponse, error) {
	events, err := api.service.ListEvents(ctx)
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	response := &pb.ListEventsResponse{Events: make([]*pb.EventSummary, 0, len(events))}
	for _, event := range events {
		response.Events = append(response.Events, &pb.EventSummary{
			Id: event.ID, Name: event.Name, EventDate: event.EventDate.UTC().Format(time.RFC3339Nano),
		})
	}
	return response, nil
}
