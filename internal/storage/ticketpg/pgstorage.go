package ticketpg

import (
	"context"
	"errors"

	"github.com/Masterminds/squirrel"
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

const ticketColumns = "id, order_id, user_id, event_id, seat_id, qr_uuid, used_at"

func (storage *PGstorage) Issue(ctx context.Context, event models.OrderPaid) error {
	query := squirrel.Insert("tickets").Columns("order_id", "user_id", "event_id", "seat_id").
		Values(event.OrderID, event.UserID, event.EventID, event.SeatID).
		Suffix("ON CONFLICT (order_id) DO NOTHING").PlaceholderFormat(squirrel.Dollar)
	queryText, args, err := query.ToSql()
	if err != nil {
		return err
	}
	_, err = storage.db.Exec(ctx, queryText, args...)
	return err
}

func (storage *PGstorage) List(ctx context.Context, userID int64) ([]models.Ticket, error) {
	query := squirrel.Select(ticketColumns).From("tickets").Where(squirrel.Eq{"user_id": userID}).
		OrderBy("order_id").PlaceholderFormat(squirrel.Dollar)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tickets := make([]models.Ticket, 0)
	for rows.Next() {
		ticket, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, ticket)
	}
	return tickets, rows.Err()
}

func (storage *PGstorage) Get(ctx context.Context, userID int64, id string) (models.Ticket, error) {
	return scanTicket(storage.db.QueryRow(ctx, "SELECT "+ticketColumns+" FROM tickets WHERE id = $1 AND user_id = $2", id, userID))
}

func (storage *PGstorage) Verify(ctx context.Context, eventID int64, qrUUID string) (models.Ticket, error) {
	ticket, err := scanTicket(storage.db.QueryRow(ctx, `UPDATE tickets SET used_at = clock_timestamp()
		WHERE event_id = $1 AND qr_uuid = $2 AND used_at IS NULL RETURNING `+ticketColumns, eventID, qrUUID))
	if !errors.Is(err, models.ErrTicketNotFound) {
		return ticket, err
	}
	var exists bool
	err = storage.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM tickets WHERE event_id = $1 AND qr_uuid = $2)", eventID, qrUUID).Scan(&exists)
	if err != nil {
		return models.Ticket{}, err
	}
	if exists {
		return models.Ticket{}, models.ErrTicketUsed
	}
	return models.Ticket{}, models.ErrTicketNotFound
}

func scanTicket(row pgx.Row) (models.Ticket, error) {
	var ticket models.Ticket
	err := row.Scan(&ticket.ID, &ticket.OrderID, &ticket.UserID, &ticket.EventID,
		&ticket.SeatID, &ticket.QRUUID, &ticket.UsedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Ticket{}, models.ErrTicketNotFound
	}
	return ticket, err
}
