package catalogService

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"ticketOrderer/internal/models"
)

const maxSeatsPerEvent = 10000

type seatPosition struct {
	sector  string
	rowNum  int32
	seatNum int32
}

func validateEvent(event models.Event) error {
	if !validLabel(event.Name, 255) {
		return fmt.Errorf("%w: name must have 1 to 255 characters", ErrInvalidEvent)
	}
	year := event.EventDate.UTC().Year()
	if event.EventDate.IsZero() || year < 1 || year > 9999 {
		return fmt.Errorf("%w: event_date must be a valid timestamp", ErrInvalidEvent)
	}
	if len(event.Seats) == 0 || len(event.Seats) > maxSeatsPerEvent {
		return fmt.Errorf("%w: seats must contain 1 to %d entries", ErrInvalidEvent, maxSeatsPerEvent)
	}

	positions := make(map[seatPosition]bool, len(event.Seats))
	for i, seat := range event.Seats {
		if err := validateSeat(seat); err != nil {
			return fmt.Errorf("seats[%d]: %w", i, err)
		}
		position := seatPosition{sector: seat.Sector, rowNum: seat.RowNum, seatNum: seat.SeatNum}
		if positions[position] {
			return fmt.Errorf("%w: duplicate position at seats[%d]", ErrInvalidEvent, i)
		}
		positions[position] = true
	}
	return nil
}

func validateSeat(seat models.Seat) error {
	if !validLabel(seat.Sector, 50) {
		return fmt.Errorf("%w: sector must have 1 to 50 characters", ErrInvalidEvent)
	}
	if seat.RowNum <= 0 || seat.SeatNum <= 0 {
		return fmt.Errorf("%w: row_num and seat_num must be positive", ErrInvalidEvent)
	}
	if seat.PriceKopecks < 0 {
		return fmt.Errorf("%w: price_kopecks must be nonnegative", ErrInvalidEvent)
	}
	return nil
}

func validLabel(value string, maxLength int) bool {
	return strings.TrimSpace(value) != "" && !strings.ContainsRune(value, 0) &&
		utf8.RuneCountInString(value) <= maxLength
}
