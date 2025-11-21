package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"tugas-session-7/data"
	"tugas-session-7/dto"
	"tugas-session-7/model"
)

// TicketService handles ticket price logic.
type TicketService struct {
	destMap map[string]float64
}

// NewTicketService creates a new service and loads destination data.
func NewTicketService() (*TicketService, error) {
	var m map[string]float64
	if err := json.Unmarshal([]byte(data.Destinations), &m); err != nil {
		return nil, fmt.Errorf("failed parse destinations: %w", err)
	}
	return &TicketService{destMap: m}, nil
}

// CalculateTicket returns a Ticket for the request or an error if destination not found.
func (s *TicketService) CalculateTicket(req dto.Request) (model.Ticket, error) {
	if strings.TrimSpace(req.Name) == "" {
		return model.Ticket{}, errors.New("nama penumpang wajib diisi")
	}
	if strings.TrimSpace(req.Destination) == "" {
		return model.Ticket{}, errors.New("tujuan wajib diisi")
	}

	price, ok := s.destMap[req.Destination]
	if !ok {
		// Try to match case-insensitively
		for k, v := range s.destMap {
			if strings.EqualFold(k, req.Destination) {
				price = v
				ok = true
				break
			}
		}
	}
	if !ok {
		return model.Ticket{}, fmt.Errorf("tujuan '%s' tidak ditemukan", req.Destination)
	}

	return model.Ticket{
		Name:        req.Name,
		Destination: req.Destination,
		Price:       price,
	}, nil
}
