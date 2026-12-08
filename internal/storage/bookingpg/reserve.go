package bookingpg

import (
	"context"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"ticketOrderer/internal/models"
)

func (storage *PGstorage) Reserve(ctx context.Context, order models.Order, ttl time.Duration) (models.Order, error) {
	var saved models.Order
	err := pgx.BeginFunc(ctx, storage.db, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE orders SET status = 'expired'
			WHERE event_id = $1 AND seat_id = $2 AND status = 'reserved'
			AND expires_at <= clock_timestamp()`, order.EventID, order.SeatID)
		if err != nil {
			return err
		}

		query := squirrel.Insert("orders").
			Columns("user_id", "event_id", "seat_id", "price_kopecks", "status", "expires_at").
			Values(order.UserID, order.EventID, order.SeatID, order.PriceKopecks, models.OrderReserved,
				squirrel.Expr("clock_timestamp() + (?::bigint * interval '1 millisecond')", ttl.Milliseconds())).
			Suffix("ON CONFLICT (event_id, seat_id) WHERE status IN ('reserved', 'paid') DO NOTHING RETURNING " + orderColumns).
			PlaceholderFormat(squirrel.Dollar)
		queryText, args, err := query.ToSql()
		if err != nil {
			return err
		}

		saved, err = scanOrder(tx.QueryRow(ctx, queryText, args...))
		if errors.Is(err, models.ErrOrderNotFound) {
			return models.ErrSeatTaken
		}
		return err
	})
	return saved, err
}
