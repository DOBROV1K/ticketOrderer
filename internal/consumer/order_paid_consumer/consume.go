package order_paid_consumer

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
	"ticketOrderer/internal/models"
)

type reader interface {
	FetchMessage(context.Context) (kafka.Message, error)
	CommitMessages(context.Context, ...kafka.Message) error
}

type Consumer struct {
	reader reader
	handle func(context.Context, []byte) error
}

func New(reader reader, handle func(context.Context, []byte) error) *Consumer {
	return &Consumer{reader: reader, handle: handle}
}

func (consumer *Consumer) Run(ctx context.Context) error {
	for ctx.Err() == nil {
		message, err := consumer.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() == nil {
				slog.WarnContext(ctx, "fetch OrderPaid", "error", err)
				wait(ctx)
			}
			continue
		}
		consumer.process(ctx, message)
	}
	return nil
}

func (consumer *Consumer) process(ctx context.Context, message kafka.Message) {
	for ctx.Err() == nil {
		queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := consumer.handle(queryCtx, message.Value)
		cancel()
		if err == nil {
			break
		}
		if errors.Is(err, models.ErrInvalidInput) {
			slog.ErrorContext(ctx, "skip invalid OrderPaid", "offset", message.Offset, "error", err)
			break
		}
		slog.WarnContext(ctx, "issue ticket", "error", err)
		wait(ctx)
	}
	for ctx.Err() == nil {
		commitCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := consumer.reader.CommitMessages(commitCtx, message)
		cancel()
		if err == nil {
			return
		}
		slog.WarnContext(ctx, "commit OrderPaid offset", "error", err)
		wait(ctx)
	}
}

func wait(ctx context.Context) {
	timer := time.NewTimer(500 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}
