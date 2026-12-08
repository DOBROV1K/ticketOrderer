package catalog_service_api

import (
	"context"

	"ticketOrderer/internal/models"
	pb "ticketOrderer/internal/pb/catalog_api"
)

type catalogServiceAPI interface {
	ListEvents(ctx context.Context) ([]models.Event, error)
	CreateEvent(ctx context.Context, event models.Event) (models.Event, error)
	GetEventByID(ctx context.Context, id int64) (models.Event, error)
}

type CatalogServiceAPI struct {
	pb.UnimplementedCatalogServiceServer
	service catalogServiceAPI
}

func NewCatalogServiceAPI(service catalogServiceAPI) *CatalogServiceAPI {
	return &CatalogServiceAPI{service: service}
}
