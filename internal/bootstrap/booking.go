package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"ticketOrderer/config"
	"ticketOrderer/internal/api/booking_service_api"
	"ticketOrderer/internal/client/catalog_client"
	bookingpb "ticketOrderer/internal/pb/booking_api"
	pb "ticketOrderer/internal/pb/catalog_api"
	"ticketOrderer/internal/services/bookingService"
	"ticketOrderer/internal/services/processors/order_paid_publisher"
	"ticketOrderer/internal/storage/bookingpg"
	"ticketOrderer/internal/storage/pgstorage"
)

const orderEventsTopic = "order_events"

func RunBooking(ctx context.Context, cfg *config.Config) error {
	if cfg.HTTPAddr == "" || cfg.CatalogGRPCAddr == "" || cfg.KafkaBroker == "" ||
		cfg.BookingTTLSeconds <= 0 || cfg.BookingTTLSeconds > 86400 {
		return errors.New("booking requires http_addr, catalog_grpc_addr, kafka_broker and booking_ttl_seconds (1–86400)")
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pool, err := pgstorage.OpenPool(dbCtx, databaseURL(cfg))
	if err != nil {
		return err
	}
	defer pool.Close()
	storage := bookingpg.NewPGStorage(pool)
	if err := storage.InitTables(dbCtx); err != nil {
		return fmt.Errorf("init booking schema: %w", err)
	}
	cancel()

	conn, err := grpc.NewClient(cfg.CatalogGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	catalog := catalog_client.New(pb.NewCatalogServiceClient(conn))
	service := bookingService.NewBookingService(catalog, storage, time.Duration(cfg.BookingTTLSeconds)*time.Second)
	api := booking_service_api.NewBookingServiceAPI(service)

	writer := &kafka.Writer{
		Addr: kafka.TCP(cfg.KafkaBroker), Topic: orderEventsTopic, Balancer: &kafka.Hash{},
		RequiredAcks: kafka.RequireAll, MaxAttempts: 1, BatchTimeout: 10 * time.Millisecond,
		ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second,
	}
	defer writer.Close()
	publisher := order_paid_publisher.New(storage, writer)
	server := grpc.NewServer()
	bookingpb.RegisterBookingServiceServer(server, api)
	return runGateway(ctx, cfg.HTTPAddr, "127.0.0.1:0", server, bookingpb.RegisterBookingServiceHandler, 16<<10, publisher.Run)
}
