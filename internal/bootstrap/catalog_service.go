package bootstrap

import (
	"ticketOrderer/internal/services/catalogService"
)

func InitCatalogService(storage catalogService.CatalogStorage) *catalogService.CatalogService {
	return catalogService.NewCatalogService(storage)
}
