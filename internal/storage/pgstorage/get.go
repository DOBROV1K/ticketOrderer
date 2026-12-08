package pgstorage

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"

	"ticketOrderer/internal/models"
)

func (storage *PGstorage) GetEventByID(ctx context.Context, id int64) (models.Event, error) {
	query := getEventQuery(id)
	queryText, args, err := query.ToSql()
	if err != nil {
		return models.Event{}, fmt.Errorf("build event select: %w", err)
	}

	var event models.Event
	row := storage.db.QueryRow(ctx, queryText, args...)
	err = row.Scan(&event.ID, &event.Name, &event.EventDate)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Event{}, models.ErrEventNotFound
	}
	if err != nil {
		return models.Event{}, fmt.Errorf("read event: %w", err)
	}

	query = getSeatsQuery(id)
	queryText, args, err = query.ToSql()
	if err != nil {
		return models.Event{}, fmt.Errorf("build seats select: %w", err)
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return models.Event{}, fmt.Errorf("query seats: %w", err)
	}
	event.Seats, err = scanSeats(rows)
	if err != nil {
		return models.Event{}, err
	}
	return event, nil
}

func getEventQuery(id int64) squirrel.Sqlizer {
	return squirrel.Select(idColumn, nameColumn, eventDateColumn).
		From(eventsTable).Where(squirrel.Eq{idColumn: id}).PlaceholderFormat(squirrel.Dollar)
}

func getSeatsQuery(eventID int64) squirrel.Sqlizer {
	return squirrel.Select(idColumn, sectorColumn, rowNumColumn, seatNumColumn, priceKopecksColumn).
		From(seatsTable).Where(squirrel.Eq{eventIDColumn: eventID}).
		OrderBy(idColumn).PlaceholderFormat(squirrel.Dollar)
}

func scanSeats(rows pgx.Rows) ([]models.Seat, error) {
	defer rows.Close()

	var seats []models.Seat
	for rows.Next() {
		var seat models.Seat
		err := rows.Scan(&seat.ID, &seat.Sector, &seat.RowNum, &seat.SeatNum, &seat.PriceKopecks)
		if err != nil {
			return nil, fmt.Errorf("scan seat: %w", err)
		}
		seats = append(seats, seat)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read seats: %w", err)
	}
	return seats, nil
}
