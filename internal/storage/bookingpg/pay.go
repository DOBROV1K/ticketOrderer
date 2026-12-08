package bookingpg

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"ticketOrderer/internal/models"
)

func (storage *PGstorage) Pay(ctx context.Context, userID, orderID int64) (models.Order, error) {
	var order models.Order
	err := pgx.BeginFunc(ctx, storage.db, func(tx pgx.Tx) error {
		var err error
		order, err = scanOrder(tx.QueryRow(ctx, `UPDATE orders SET status = 'paid'
			WHERE id = $1 AND user_id = $2 AND status = 'reserved' AND expires_at > clock_timestamp()
			RETURNING `+orderColumns, orderID, userID))
		if errors.Is(err, models.ErrOrderNotFound) {
			order, err = getOrder(ctx, tx, userID, orderID)
			if err != nil {
				return err
			}
			if order.Status == models.OrderStatusPaid {
				return nil
			}
			return models.ErrOrderExpired
		}
		if err != nil {
			return err
		}

		event := models.OrderPaid{Type: models.OrderPaidType, OrderID: order.ID, UserID: order.UserID,
			EventID: order.EventID, SeatID: order.SeatID}
		payload, err := json.Marshal(event)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "INSERT INTO outbox (order_id, payload) VALUES ($1, $2)", order.ID, payload)
		return err
	})
	return order, err
}
