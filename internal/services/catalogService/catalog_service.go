package catalogService

import (
	"context"
	"errors"

	"ticketOrderer/internal/models"
)

var ErrInvalidEvent = errors.New("invalid event")

type CatalogStorage interface {
	ListEvents(ctx context.Context) ([]models.Event, error)
	CreateEvent(ctx context.Context, event models.Event) (models.Event, error)
	GetEventByID(ctx context.Context, id int64) (models.Event, error)
}

type CatalogService struct {
	catalogStorage CatalogStorage
}

func NewCatalogService(catalogStorage CatalogStorage) *CatalogService {
	return &CatalogService{catalogStorage: catalogStorage}
}
