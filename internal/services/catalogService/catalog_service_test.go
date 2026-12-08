package catalogService

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"ticketOrderer/internal/models"
)

type storageStub struct {
	receivedEvent models.Event
	receivedID    int64
	called        bool
	result        models.Event
	err           error
}

func (storage *storageStub) ListEvents(_ context.Context) ([]models.Event, error) {
	return []models.Event{storage.result}, storage.err
}

func (storage *storageStub) CreateEvent(_ context.Context, event models.Event) (models.Event, error) {
	storage.called = true
	storage.receivedEvent = event
	return storage.result, storage.err
}

func (storage *storageStub) GetEventByID(_ context.Context, id int64) (models.Event, error) {
	storage.called = true
	storage.receivedID = id
	return storage.result, storage.err
}

func validEvent() models.Event {
	return models.Event{
		Name:      "Концерт",
		EventDate: time.Date(2027, 3, 20, 14, 0, 0, 0, time.UTC),
		Seats:     []models.Seat{{Sector: "A", RowNum: 1, SeatNum: 1, PriceKopecks: 150000}},
	}
}

func TestCreateEvent(t *testing.T) {
	ctx := context.Background()
	input := validEvent()
	saved := validEvent()
	saved.ID = 1
	saved.Seats[0].ID = 2
	storage := &storageStub{result: saved}
	service := NewCatalogService(storage)

	got, err := service.CreateEvent(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if !storage.called || !reflect.DeepEqual(storage.receivedEvent, input) || !reflect.DeepEqual(got, saved) {
		t.Fatalf("stored %+v, returned %+v, want input %+v and result %+v", storage.receivedEvent, got, input, saved)
	}

	storage.err = errors.New("database unavailable")
	if _, err := service.CreateEvent(ctx, input); !errors.Is(err, storage.err) {
		t.Fatalf("got error %v, want %v", err, storage.err)
	}
}

func TestCreateEventRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		change func(*models.Event)
	}{
		{"empty name", func(e *models.Event) { e.Name = " " }},
		{"long name", func(e *models.Event) { e.Name = strings.Repeat("я", 256) }},
		{"missing date", func(e *models.Event) { e.EventDate = time.Time{} }},
		{"missing seats", func(e *models.Event) { e.Seats = nil }},
		{"too many seats", func(e *models.Event) { e.Seats = make([]models.Seat, maxSeatsPerEvent+1) }},
		{"empty sector", func(e *models.Event) { e.Seats[0].Sector = "" }},
		{"zero row", func(e *models.Event) { e.Seats[0].RowNum = 0 }},
		{"negative seat number", func(e *models.Event) { e.Seats[0].SeatNum = -1 }},
		{"negative price", func(e *models.Event) { e.Seats[0].PriceKopecks = -1 }},
		{"duplicate seat position", func(e *models.Event) { e.Seats = append(e.Seats, e.Seats[0]) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := validEvent()
			tt.change(&event)
			storage := &storageStub{}

			_, err := NewCatalogService(storage).CreateEvent(context.Background(), event)
			if !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("got error %v, want %v", err, ErrInvalidEvent)
			}
			if storage.called {
				t.Fatal("invalid event reached storage")
			}
		})
	}
}

func TestGetEventByID(t *testing.T) {
	ctx := context.Background()
	event := validEvent()
	event.ID = 10
	storage := &storageStub{result: event}
	service := NewCatalogService(storage)

	if _, err := service.GetEventByID(ctx, 0); !errors.Is(err, ErrInvalidEvent) || storage.called {
		t.Fatalf("invalid id: error %v, storage called %t", err, storage.called)
	}

	got, err := service.GetEventByID(ctx, event.ID)
	if err != nil || storage.receivedID != event.ID || !reflect.DeepEqual(got, event) {
		t.Fatalf("got %+v, %v, storage received id %d", got, err, storage.receivedID)
	}

	storage.err = models.ErrEventNotFound
	if _, err := service.GetEventByID(ctx, 99); !errors.Is(err, models.ErrEventNotFound) {
		t.Fatalf("got error %v, want %v", err, models.ErrEventNotFound)
	}
}
