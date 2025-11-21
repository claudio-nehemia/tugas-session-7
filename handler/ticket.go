package handler

import (
	"fmt"

	"tugas-session-7/dto"
	"tugas-session-7/service"
)

// TicketHandler orchestrates service -> response for CLI.
type TicketHandler struct {
	service *service.TicketService
}

// NewTicketHandler creates the handler.
func NewTicketHandler(s *service.TicketService) *TicketHandler {
	return &TicketHandler{service: s}
}

// ProcessRequest takes a dto.Request and returns dto.Response.
func (h *TicketHandler) ProcessRequest(req dto.Request) dto.Response {
	t, err := h.service.CalculateTicket(req)
	if err != nil {
		return dto.Response{
			Found: false,
			Error: err.Error(),
		}
	}

	return dto.Response{
		Penumpang: t.Name,
		Tujuan:    t.Destination,
		Harga:     t.Price,
		Found:     true,
	}
}

// FormatTicket prints the ticket info to console (used by main).
func FormatTicket(r dto.Response) string {
	if !r.Found {
		return fmt.Sprintf("Error: %s", r.Error)
	}
	return fmt.Sprintf(
		"=== Harga Tiket ===\nPenumpang : %s\nTujuan    : %s\nHarga     : Rp %.2f\n===================\n",
		r.Penumpang, r.Tujuan, r.Harga,
	)
}
