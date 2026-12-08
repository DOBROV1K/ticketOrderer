package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"

	"ticketOrderer/config"
	"ticketOrderer/internal/api/ticket_service_api"
	"ticketOrderer/internal/consumer/order_paid_consumer"
	pb "ticketOrderer/internal/pb/ticket_api"
	"ticketOrderer/internal/services/ticketService"
	"ticketOrderer/internal/storage/pgstorage"
	"ticketOrderer/internal/storage/ticketpg"
)

func RunTicket(ctx context.Context, cfg *config.Config) error {
	if cfg.HTTPAddr == "" || cfg.KafkaBroker == "" {
		return errors.New("ticket requires http_addr and kafka_broker")
	}
	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	pool, err := pgstorage.OpenPool(dbCtx, databaseURL(cfg))
	if err != nil {
		return err
	}
	defer pool.Close()
	storage := ticketpg.NewPGStorage(pool)
	if err := storage.InitTables(dbCtx); err != nil {
		return fmt.Errorf("init ticket schema: %w", err)
	}
	cancel()

	service := ticketService.NewTicketService(storage)
	api := ticket_service_api.NewTicketServiceAPI(service)
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{cfg.KafkaBroker}, GroupID: "ticket-order-paid-v1", Topic: orderEventsTopic,
		StartOffset: kafka.FirstOffset, MaxWait: 500 * time.Millisecond,
	})
	defer reader.Close()
	consumer := order_paid_consumer.New(reader, service.HandleOrderPaid)
	server := grpc.NewServer()
	pb.RegisterTicketServiceServer(server, api)
	return runGateway(ctx, cfg.HTTPAddr, "127.0.0.1:0", server, pb.RegisterTicketServiceHandler, 16<<10, consumer.Run)
}
