package ticket_service_api

import (
	"context"
	"time"

	"google.golang.org/genproto/googleapis/api/httpbody"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"ticketOrderer/internal/api/httpapi"
	"ticketOrderer/internal/models"
	pb "ticketOrderer/internal/pb/ticket_api"
)

type ticketService interface {
	List(ctx context.Context, userID int64) ([]models.Ticket, error)
	QR(ctx context.Context, userID int64, id string) ([]byte, error)
	Verify(ctx context.Context, eventID int64, qrUUID string) (models.Ticket, error)
}

type TicketServiceAPI struct {
	pb.UnimplementedTicketServiceServer
	service ticketService
}

func NewTicketServiceAPI(service ticketService) *TicketServiceAPI {
	return &TicketServiceAPI{service: service}
}

func (api *TicketServiceAPI) ListTickets(ctx context.Context, _ *pb.ListTicketsRequest) (*pb.ListTicketsResponse, error) {
	userID, err := httpapi.UserID(ctx)
	if err != nil {
		return nil, err
	}
	tickets, err := api.service.List(ctx, userID)
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	response := &pb.ListTicketsResponse{Tickets: make([]*pb.Ticket, 0, len(tickets))}
	for _, ticket := range tickets {
		response.Tickets = append(response.Tickets, mapTicket(ticket))
	}
	return response, nil
}

func (api *TicketServiceAPI) GetQR(ctx context.Context, req *pb.GetQRRequest) (*httpbody.HttpBody, error) {
	userID, err := httpapi.UserID(ctx)
	if err != nil {
		return nil, err
	}
	png, err := api.service.QR(ctx, userID, req.GetId())
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	_ = grpc.SetHeader(ctx, metadata.Pairs("cache-control", "private, no-store"))
	return &httpbody.HttpBody{ContentType: "image/png", Data: png}, nil
}

func (api *TicketServiceAPI) Verify(ctx context.Context, req *pb.VerifyRequest) (*pb.Ticket, error) {
	if _, err := httpapi.UserID(ctx); err != nil {
		return nil, err
	}
	roles := metadata.ValueFromIncomingContext(ctx, "x-role")
	if len(roles) != 1 || roles[0] != "verifier" {
		return nil, status.Error(codes.PermissionDenied, "verifier role required")
	}
	ticket, err := api.service.Verify(ctx, req.GetEventId(), req.GetQrUuid())
	if err != nil {
		return nil, httpapi.ServiceError(ctx, err)
	}
	return mapTicket(ticket), nil
}

func mapTicket(ticket models.Ticket) *pb.Ticket {
	response := &pb.Ticket{
		Id: ticket.ID, OrderId: ticket.OrderID, UserId: ticket.UserID, EventId: ticket.EventID,
		SeatId: ticket.SeatID, QrUuid: ticket.QRUUID,
	}
	if ticket.UsedAt != nil {
		formatted := ticket.UsedAt.Format(time.RFC3339Nano)
		response.UsedAt = &formatted
	}
	return response
}
