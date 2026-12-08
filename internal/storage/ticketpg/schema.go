package ticketpg

import (
	"context"

	"ticketOrderer/internal/storage/pgstorage"
)

func (storage *PGstorage) InitTables(ctx context.Context) error {
	return pgstorage.CreateTables(ctx, storage.db, `
CREATE TABLE IF NOT EXISTS tickets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id BIGINT NOT NULL UNIQUE CHECK (order_id > 0),
    user_id BIGINT NOT NULL CHECK (user_id > 0),
    event_id BIGINT NOT NULL CHECK (event_id > 0),
    seat_id BIGINT NOT NULL CHECK (seat_id > 0),
    qr_uuid UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    used_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS tickets_user_id ON tickets (user_id);
`)
}
