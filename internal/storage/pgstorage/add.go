package pgstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"ticketOrderer/internal/models"
)

func (storage *PGstorage) CreateEvent(ctx context.Context, event models.Event) (models.Event, error) {
	var created models.Event
	err := pgx.BeginFunc(ctx, storage.db, func(tx pgx.Tx) error {
		query := insertEventQuery(event)
		queryText, args, err := query.ToSql()
		if err != nil {
			return fmt.Errorf("build event insert: %w", err)
		}
		row := tx.QueryRow(ctx, queryText, args...)
		if err := row.Scan(&created.ID, &created.Name, &created.EventDate); err != nil {
			return fmt.Errorf("insert event: %w", err)
		}

		query = insertSeatsQuery(created.ID, event.Seats)
		queryText, args, err = query.ToSql()
		if err != nil {
			return fmt.Errorf("build seats insert: %w", err)
		}
		rows, err := tx.Query(ctx, queryText, args...)
		if err != nil {
			return fmt.Errorf("insert seats: %w", err)
		}
		created.Seats, err = scanSeats(rows)
		return err
	})
	if err != nil {
		return models.Event{}, fmt.Errorf("create event transaction: %w", err)
	}
	return created, nil
}

func insertEventQuery(event models.Event) squirrel.Sqlizer {
	return squirrel.Insert(eventsTable).
		Columns(nameColumn, eventDateColumn).
		Values(event.Name, event.EventDate).
		Suffix("RETURNING " + idColumn + ", " + nameColumn + ", " + eventDateColumn).
		PlaceholderFormat(squirrel.Dollar)
}

func insertSeatsQuery(eventID int64, seats []models.Seat) squirrel.Sqlizer {
	query := squirrel.Insert(seatsTable).
		Columns(eventIDColumn, sectorColumn, rowNumColumn, seatNumColumn, priceKopecksColumn).
		Suffix("RETURNING " + idColumn + ", " + sectorColumn + ", " + rowNumColumn + ", " + seatNumColumn + ", " + priceKopecksColumn).
		PlaceholderFormat(squirrel.Dollar)
	for _, seat := range seats {
		query = query.Values(eventID, seat.Sector, seat.RowNum, seat.SeatNum, seat.PriceKopecks)
	}
	return query
}
