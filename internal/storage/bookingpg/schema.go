package bookingpg

import (
	"context"

	"ticketOrderer/internal/storage/pgstorage"
)

func (storage *PGstorage) InitTables(ctx context.Context) error {
	return pgstorage.CreateTables(ctx, storage.db, `
CREATE TABLE IF NOT EXISTS orders (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL CHECK (user_id > 0),
    event_id BIGINT NOT NULL CHECK (event_id > 0),
    seat_id BIGINT NOT NULL CHECK (seat_id > 0),
    price_kopecks BIGINT NOT NULL CHECK (price_kopecks >= 0),
    status TEXT NOT NULL CHECK (status IN ('reserved', 'expired', 'paid')),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS orders_active_seat ON orders (event_id, seat_id)
    WHERE status IN ('reserved', 'paid');

CREATE TABLE IF NOT EXISTS outbox (
    order_id BIGINT PRIMARY KEY REFERENCES orders (id),
    payload JSONB NOT NULL,
    published BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS outbox_pending ON outbox (order_id) WHERE NOT published;
`)
}
