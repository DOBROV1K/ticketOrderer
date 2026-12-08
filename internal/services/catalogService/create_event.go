package catalogService

import (
	"context"

	"ticketOrderer/internal/models"
)

func (service *CatalogService) CreateEvent(ctx context.Context, event models.Event) (models.Event, error) {
	if err := validateEvent(event); err != nil {
		return models.Event{}, err
	}
	return service.catalogStorage.CreateEvent(ctx, event)
}
