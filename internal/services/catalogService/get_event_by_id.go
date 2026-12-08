package catalogService

import (
	"context"
	"fmt"

	"ticketOrderer/internal/models"
)

func (service *CatalogService) GetEventByID(ctx context.Context, id int64) (models.Event, error) {
	if id <= 0 {
		return models.Event{}, fmt.Errorf("%w: id must be positive", ErrInvalidEvent)
	}
	return service.catalogStorage.GetEventByID(ctx, id)
}
