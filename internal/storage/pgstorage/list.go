package pgstorage

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"

	"ticketOrderer/internal/models"
)

func (storage *PGstorage) ListEvents(ctx context.Context) ([]models.Event, error) {
	query := squirrel.Select(idColumn, nameColumn, eventDateColumn).
		From(eventsTable).OrderBy(eventDateColumn, idColumn)
	queryText, args, err := query.ToSql()
	if err != nil {
		return nil, fmt.Errorf("build events select: %w", err)
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, fmt.Errorf("query events: %w", err)
	}
	defer rows.Close()

	events := make([]models.Event, 0)
	for rows.Next() {
		var event models.Event
		if err := rows.Scan(&event.ID, &event.Name, &event.EventDate); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		events = append(events, event)
	}
	return events, rows.Err()
}
