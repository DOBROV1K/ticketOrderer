package bootstrap

import (
	"ticketOrderer/internal/api/catalog_service_api"
	"ticketOrderer/internal/services/catalogService"
)

func InitCatalogServiceAPI(service *catalogService.CatalogService) *catalog_service_api.CatalogServiceAPI {
	return catalog_service_api.NewCatalogServiceAPI(service)
}
