package order_paid_publisher

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"
)

type outbox interface {
	PublishNext(context.Context, func(context.Context, int64, []byte) error) (bool, error)
}

type writer interface {
	WriteMessages(context.Context, ...kafka.Message) error
}

type Publisher struct {
	outbox outbox
	writer writer
}

func New(outbox outbox, writer writer) *Publisher {
	return &Publisher{outbox: outbox, writer: writer}
}

func (publisher *Publisher) Run(ctx context.Context) error {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for ctx.Err() == nil {
		sent, err := publisher.outbox.PublishNext(ctx, publisher.publish)
		if err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "publish OrderPaid", "error", err)
		}
		if sent && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
	return nil
}

func (publisher *Publisher) publish(ctx context.Context, id int64, payload []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return publisher.writer.WriteMessages(ctx, kafka.Message{
		Key: []byte(strconv.FormatInt(id, 10)), Value: payload,
	})
}
