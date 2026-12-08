package catalog_service_api

import (
	"context"

	"ticketOrderer/internal/api/httpapi"
	pb "ticketOrderer/internal/pb/catalog_api"
)

func (api *CatalogServiceAPI) GetEvent(ctx context.Context, req *pb.GetEventRequest) (*pb.Event, error) {
	event, err := api.service.GetEventByID(ctx, req.GetId())
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	return mapEvent(event), nil
}
