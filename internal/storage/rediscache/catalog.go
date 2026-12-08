package rediscache

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"ticketOrderer/internal/models"
	"ticketOrderer/internal/services/catalogService"
)

type CatalogStorage struct {
	catalogService.CatalogStorage
	client *redis.Client
	ttl    time.Duration
}

func NewCatalogStorage(storage catalogService.CatalogStorage, client *redis.Client, ttl time.Duration) *CatalogStorage {
	return &CatalogStorage{CatalogStorage: storage, client: client, ttl: ttl}
}

func (storage *CatalogStorage) GetEventByID(ctx context.Context, id int64) (models.Event, error) {
	key := "catalog:event:v1:" + strconv.FormatInt(id, 10)
	cacheCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	data, err := storage.client.Get(cacheCtx, key).Bytes()
	cancel()

	var event models.Event
	if err == nil && json.Unmarshal(data, &event) == nil && event.ID == id {
		return event, nil
	}
	event, err = storage.CatalogStorage.GetEventByID(ctx, id)
	if err != nil {
		return models.Event{}, err
	}

	data, err = json.Marshal(event)
	if err == nil {
		cacheCtx, cancel = context.WithTimeout(ctx, 200*time.Millisecond)
		defer cancel()
		storage.client.Set(cacheCtx, key, data, storage.ttl)
	}
	return event, nil
}
