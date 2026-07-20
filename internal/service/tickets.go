// Package service holds transport-independent business logic shared by the
// HTTP handlers and the NATS consumers.
package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// ValidationError describes an invalid ticket creation request. Callers use
// it to distinguish client errors from internal (persistence) failures.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// TicketCreator is the persistence the creation flow needs.
type TicketCreator interface {
	Create(ctx context.Context, ticket *models.Ticket) error
}

// CreatedEventPublisher announces a newly created ticket.
type CreatedEventPublisher interface {
	PublishCreated(ticket *models.Ticket)
}

// CreateTicketInput carries everything needed to create a ticket, regardless
// of transport (HTTP body or NATS tickets.create request).
type CreateTicketInput struct {
	CompanyID   string
	Title       string
	Description *string
	Type        *string
	Priority    *int
	CreatedBy   string
	// RequireCreatedBy enforces a valid createdBy user UUID (HTTP portal
	// flow). Agent-created tickets via NATS leave CreatedBy empty instead.
	RequireCreatedBy bool
	AssignedTo       *string
	Origin           string
	SourceUserID     string
	SourceSessionID  string
	SourceProjectID  string
}

// CreateTicket validates, persists and announces a new ticket. It is the
// single creation path used by both POST /tickets and the NATS
// tickets.create consumer, so tickets look identical downstream regardless
// of how they were created.
func CreateTicket(ctx context.Context, repo TicketCreator, pub CreatedEventPublisher, in CreateTicketInput) (*models.Ticket, error) {
	if !uuidRegex.MatchString(in.CompanyID) {
		return nil, &ValidationError{Message: "missing or invalid companyId"}
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return nil, &ValidationError{Message: "title is required"}
	}
	if in.RequireCreatedBy || in.CreatedBy != "" {
		if !uuidRegex.MatchString(in.CreatedBy) {
			return nil, &ValidationError{Message: "missing or invalid createdBy"}
		}
	}

	// Validate type
	ticketType := models.TicketTypeTask
	if in.Type != nil {
		switch *in.Type {
		case "bug", "feature", "task", "improvement", "request":
			ticketType = models.TicketType(*in.Type)
		default:
			ticketType = models.TicketTypeTask
		}
	}

	// Validate and clamp priority
	priority := 3
	if in.Priority != nil {
		priority = clampInt(*in.Priority, 1, 5)
	}

	// Validate assignedTo if provided
	assignedTo := in.AssignedTo
	if assignedTo != nil && *assignedTo != "" {
		if !uuidRegex.MatchString(*assignedTo) {
			return nil, &ValidationError{Message: "invalid assignedTo"}
		}
	} else {
		assignedTo = nil
	}

	origin := strings.TrimSpace(in.Origin)
	if origin != "" {
		switch models.TicketOrigin(origin) {
		case models.TicketOriginDiscord, models.TicketOriginClient, models.TicketOriginDeveloper:
		default:
			return nil, &ValidationError{Message: "invalid origin"}
		}
	}

	ticket := &models.Ticket{
		CompanyID:   in.CompanyID,
		Title:       title,
		Description: in.Description,
		Type:        ticketType,
		Status:      models.TicketStatusOpen,
		Priority:    priority,
		AssignedTo:  assignedTo,
		Tags:        []string{},
	}
	if origin != "" {
		value := models.TicketOrigin(origin)
		ticket.Origin = &value
	}
	ticket.SourceUserID = optionalString(in.SourceUserID)
	ticket.SourceSessionID = optionalString(in.SourceSessionID)
	ticket.SourceProjectID = optionalString(in.SourceProjectID)
	if in.CreatedBy != "" {
		createdBy := in.CreatedBy
		ticket.CreatedBy = &createdBy
	}

	if err := repo.Create(ctx, ticket); err != nil {
		return nil, fmt.Errorf("failed to create ticket: %w", err)
	}

	if pub != nil {
		pub.PublishCreated(ticket)
	}

	return ticket, nil
}

func optionalString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

// clampInt restricts a value to [min, max].
func clampInt(val, min, max int) int {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}
