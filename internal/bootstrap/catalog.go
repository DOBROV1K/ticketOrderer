package bootstrap

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"

	"ticketOrderer/config"
	pb "ticketOrderer/internal/pb/catalog_api"
	"ticketOrderer/internal/services/catalogService"
	"ticketOrderer/internal/storage/rediscache"
)

func RunCatalog(ctx context.Context, cfg *config.Config) error {
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	storage, err := InitPGStorage(dbCtx, cfg)
	cancel()
	if err != nil {
		return err
	}
	defer storage.Close()

	var catalogStorage catalogService.CatalogStorage = storage
	if cfg.RedisAddr != "" {
		cache := redis.NewClient(&redis.Options{
			Addr: cfg.RedisAddr, ContextTimeoutEnabled: true, MaxRetries: -1,
			DialTimeout: 200 * time.Millisecond, ReadTimeout: 200 * time.Millisecond, WriteTimeout: 200 * time.Millisecond,
		})
		defer cache.Close()
		catalogStorage = rediscache.NewCatalogStorage(storage, cache, 2*time.Minute)
	}
	service := InitCatalogService(catalogStorage)
	api := InitCatalogServiceAPI(service)

	grpcAddr := cfg.GRPCAddr
	if grpcAddr == "" {
		grpcAddr = "127.0.0.1:0"
	}
	server := grpc.NewServer()
	pb.RegisterCatalogServiceServer(server, api)
	return runGateway(ctx, cfg.HTTPAddr, grpcAddr, server, pb.RegisterCatalogServiceHandler, 2<<20)
}
