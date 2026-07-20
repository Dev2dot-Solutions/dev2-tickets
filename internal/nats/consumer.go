package nats

import (
	"context"
	"encoding/json"
	"log"
	"strings"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
	"github.com/Dev2dot-Solutions/dev2-tickets/internal/service"
	"github.com/nats-io/nats.go"
)

// consumerQueueGroup is the queue group for request-reply subscriptions, so
// multiple dev2-tickets replicas share the load.
const consumerQueueGroup = "dev2-tickets"

// Consumer serves NATS request-reply subjects for dev2-tickets.
type Consumer struct {
	nc        *nats.Conn
	repo      service.TicketCreator
	publisher *Publisher
}

// NewConsumer creates a Consumer. The publisher is used for lifecycle events
// and knowledge-graph linking so NATS-created tickets look identical to
// HTTP-created ones downstream.
func NewConsumer(nc *nats.Conn, repo service.TicketCreator, publisher *Publisher) *Consumer {
	return &Consumer{nc: nc, repo: repo, publisher: publisher}
}

// Subscribe registers all request-reply handlers.
func (c *Consumer) Subscribe() error {
	if _, err := c.nc.QueueSubscribe(SubjectTicketsCreate, consumerQueueGroup, c.onTicketsCreate); err != nil {
		return err
	}
	return nil
}

// onTicketsCreate replies to a tickets.create request message.
func (c *Consumer) onTicketsCreate(msg *nats.Msg) {
	if err := msg.Respond(c.handleCreate(msg.Data)); err != nil {
		log.Printf("[nats] Failed to reply on %s: %v", SubjectTicketsCreate, err)
	}
}

// handleCreate processes a tickets.create request payload and returns the
// reply bytes: the persisted ticket on success, {"error": "..."} on failure.
func (c *Consumer) handleCreate(data []byte) []byte {
	var req models.TicketCreateRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return errorReply("invalid request body")
	}

	description := strings.TrimSpace(req.Description)
	if description == "" {
		return errorReply("description is required")
	}

	// Contract: type is optional and defaults to "feature" for agent-created
	// tickets (the HTTP portal flow defaults to "task").
	ticketType := req.Type
	if ticketType == nil || strings.TrimSpace(*ticketType) == "" {
		def := string(models.TicketTypeFeature)
		ticketType = &def
	}

	sourceUserID := req.SourceUserID
	if strings.TrimSpace(sourceUserID) == "" {
		sourceUserID = req.UserID
	}
	sourceSessionID := req.SourceSessionID
	if strings.TrimSpace(sourceSessionID) == "" {
		sourceSessionID = req.SessionID
	}

	ticket, err := service.CreateTicket(context.Background(), c.repo, c.publisher, service.CreateTicketInput{
		CompanyID:       req.CompanyID,
		Title:           req.Title,
		Description:     &description,
		Type:            ticketType,
		Priority:        req.Priority,
		Origin:          req.Origin,
		SourceUserID:    sourceUserID,
		SourceSessionID: sourceSessionID,
		SourceProjectID: req.SourceProjectID,
	})
	if err != nil {
		log.Printf("[nats] %s error: %v", SubjectTicketsCreate, err)
		return errorReply(err.Error())
	}

	// Fire-and-forget: knowledge graph linking (same as the HTTP flow)
	go c.publisher.RequestKnowledgeLink(ticket.ID, ticket.Title, description, ticket.CompanyID)

	payload, err := json.Marshal(models.NewTicketResponse(ticket))
	if err != nil {
		log.Printf("[nats] Failed to marshal %s reply: %v", SubjectTicketsCreate, err)
		return errorReply("failed to create ticket")
	}
	return payload
}

// errorReply marshals the standard {"error": "..."} reply shape.
func errorReply(message string) []byte {
	data, err := json.Marshal(models.ErrorResponse{Error: message})
	if err != nil {
		return []byte(`{"error":"internal error"}`)
	}
	return data
}
