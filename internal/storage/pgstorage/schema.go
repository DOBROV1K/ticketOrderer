package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func (storage *PGstorage) initTables(ctx context.Context) error {
	return CreateTables(ctx, storage.db, `
CREATE TABLE IF NOT EXISTS events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(255) NOT NULL CHECK (btrim(name) <> ''),
    event_date TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS seats (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id BIGINT NOT NULL REFERENCES events (id),
    sector VARCHAR(50) NOT NULL CHECK (btrim(sector) <> ''),
    row_num INTEGER NOT NULL CHECK (row_num > 0),
    seat_num INTEGER NOT NULL CHECK (seat_num > 0),
    price_kopecks BIGINT NOT NULL CHECK (price_kopecks >= 0),
    UNIQUE (event_id, sector, row_num, seat_num)
);
`)
}

func CreateTables(ctx context.Context, db *pgxpool.Pool, schema string) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		// Serialize schema creation when two instances start on the same database.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(383371420)"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, schema, pgx.QueryExecModeSimpleProtocol)
		return err
	})
}
