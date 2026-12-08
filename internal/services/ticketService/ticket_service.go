package ticketService

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/skip2/go-qrcode"
	"ticketOrderer/internal/models"
)

type ticketStorage interface {
	Issue(ctx context.Context, event models.OrderPaid) error
	List(ctx context.Context, userID int64) ([]models.Ticket, error)
	Get(ctx context.Context, userID int64, id string) (models.Ticket, error)
	Verify(ctx context.Context, eventID int64, qrUUID string) (models.Ticket, error)
}

type TicketService struct {
	storage ticketStorage
}

func NewTicketService(storage ticketStorage) *TicketService {
	return &TicketService{storage: storage}
}

func (service *TicketService) HandleOrderPaid(ctx context.Context, payload []byte) error {
	var event models.OrderPaid
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("%w: %v", models.ErrInvalidInput, err)
	}
	if event.Type != models.OrderPaidType || event.OrderID <= 0 || event.UserID <= 0 || event.EventID <= 0 || event.SeatID <= 0 {
		return fmt.Errorf("%w: invalid OrderPaid", models.ErrInvalidInput)
	}
	return service.storage.Issue(ctx, event)
}

func (service *TicketService) List(ctx context.Context, userID int64) ([]models.Ticket, error) {
	return service.storage.List(ctx, userID)
}

func (service *TicketService) QR(ctx context.Context, userID int64, id string) ([]byte, error) {
	if !validUUID(id) {
		return nil, fmt.Errorf("%w: invalid ticket ID", models.ErrInvalidInput)
	}
	ticket, err := service.storage.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return qrcode.Encode(ticket.QRUUID, qrcode.Medium, 256)
}

func (service *TicketService) Verify(ctx context.Context, eventID int64, qrUUID string) (models.Ticket, error) {
	if eventID <= 0 || !validUUID(qrUUID) {
		return models.Ticket{}, fmt.Errorf("%w: event_id and qr_uuid are required", models.ErrInvalidInput)
	}
	return service.storage.Verify(ctx, eventID, qrUUID)
}

func validUUID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	plain := strings.ReplaceAll(value, "-", "")
	if len(plain) != 32 {
		return false
	}
	_, err := hex.DecodeString(plain)
	return err == nil
}
