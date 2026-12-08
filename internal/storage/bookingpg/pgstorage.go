package bookingpg

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"ticketOrderer/internal/models"
)

type PGstorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(db *pgxpool.Pool) *PGstorage {
	return &PGstorage{db: db}
}

const orderColumns = "id, user_id, event_id, seat_id, price_kopecks, status, expires_at"

func scanOrder(row pgx.Row) (models.Order, error) {
	var order models.Order
	err := row.Scan(&order.ID, &order.UserID, &order.EventID, &order.SeatID,
		&order.PriceKopecks, &order.Status, &order.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Order{}, models.ErrOrderNotFound
	}
	return order, err
}

func (storage *PGstorage) GetOrder(ctx context.Context, userID, orderID int64) (models.Order, error) {
	return getOrder(ctx, storage.db, userID, orderID)
}

type orderQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func getOrder(ctx context.Context, db orderQuerier, userID, orderID int64) (models.Order, error) {
	return scanOrder(db.QueryRow(ctx, `
		SELECT id, user_id, event_id, seat_id, price_kopecks,
			CASE WHEN status = 'reserved' AND expires_at <= clock_timestamp()
				THEN 'expired' ELSE status END, expires_at
		FROM orders WHERE id = $1 AND user_id = $2`, orderID, userID))
}

func (storage *PGstorage) OccupiedSeats(ctx context.Context, eventID int64) (map[int64]bool, error) {
	rows, err := storage.db.Query(ctx, `
		SELECT seat_id FROM orders WHERE event_id = $1
		AND (status = 'paid' OR (status = 'reserved' AND expires_at > clock_timestamp()))`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	occupied := make(map[int64]bool)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		occupied[id] = true
	}
	return occupied, rows.Err()
}
