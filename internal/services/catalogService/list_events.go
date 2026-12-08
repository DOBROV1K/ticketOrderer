package catalogService

import (
	"context"

	"ticketOrderer/internal/models"
)

func (service *CatalogService) ListEvents(ctx context.Context) ([]models.Event, error) {
	return service.catalogStorage.ListEvents(ctx)
}
