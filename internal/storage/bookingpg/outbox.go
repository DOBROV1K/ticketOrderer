package bookingpg

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (storage *PGstorage) PublishNext(ctx context.Context, publish func(context.Context, int64, []byte) error) (bool, error) {
	var sent bool
	err := pgx.BeginFunc(ctx, storage.db, func(tx pgx.Tx) error {
		var id int64
		var payload []byte
		err := tx.QueryRow(ctx, `SELECT order_id, payload FROM outbox WHERE NOT published
			ORDER BY order_id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&id, &payload)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}

		if err := publish(ctx, id, payload); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE outbox SET published = TRUE WHERE order_id = $1", id)
		sent = err == nil
		return err
	})
	return sent && err == nil, err
}
