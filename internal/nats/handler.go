package nats

import (
	"encoding/json"
	"log"
	"time"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
	"github.com/nats-io/nats.go"
)

const (
	SubjectTicketsCreate    = "tickets.create"
	SubjectTicketsCreated   = "tickets.created"
	SubjectTicketsUpdated   = "tickets.updated"
	SubjectTicketsDeleted   = "tickets.deleted"
	SubjectTicketsCommented = "tickets.commented"
	SubjectKnowledgeLink    = "knowledge.link"
)

// Publisher handles NATS event publishing for the ticket lifecycle.
type Publisher struct {
	nc  *nats.Conn
	enc *nats.EncodedConn
}

// NewPublisher creates a new NATS publisher. If nc is nil, all publishes are no-ops.
func NewPublisher(nc *nats.Conn) *Publisher {
	if nc == nil {
		return &Publisher{}
	}
	enc, err := nats.NewEncodedConn(nc, nats.JSON_ENCODER)
	if err != nil {
		log.Printf("[nats] Failed to create encoded connection: %v", err)
		return &Publisher{}
	}
	return &Publisher{nc: nc, enc: enc}
}

// PublishCreated publishes a ticket.created event.
func (p *Publisher) PublishCreated(ticket *models.Ticket) {
	p.PublishCreatedWithOrigin(ticket, "")
}

// PublishCreatedWithOrigin publishes a ticket.created event, recording the
// ticket's origin (e.g. "discord", "client", "developer") when known.
func (p *Publisher) PublishCreatedWithOrigin(ticket *models.Ticket, origin string) {
	if p.nc == nil {
		return
	}
	event := p.buildEvent("created", ticket, nil, nil, origin)
	p.publish(SubjectTicketsCreated, event)
}

// PublishUpdated publishes a ticket.updated event.
func (p *Publisher) PublishUpdated(ticket *models.Ticket, changes map[string]models.ChangeDetail) {
	if p.nc == nil {
		return
	}
	event := p.buildEvent("updated", ticket, changes, nil, "")
	p.publish(SubjectTicketsUpdated, event)
}

// PublishDeleted publishes a ticket.deleted event.
func (p *Publisher) PublishDeleted(ticket *models.Ticket) {
	if p.nc == nil {
		return
	}
	event := p.buildEvent("deleted", ticket, nil, nil, "")
	p.publish(SubjectTicketsDeleted, event)
}

// PublishCommented publishes a ticket.commented event.
func (p *Publisher) PublishCommented(ticket *models.Ticket, authorID, body string) {
	if p.nc == nil {
		return
	}
	event := p.buildEvent("commented", ticket, nil, &models.EventComment{
		AuthorID: authorID,
		Body:     body,
	}, "")
	p.publish(SubjectTicketsCommented, event)
}

// RequestKnowledgeLink sends a fire-and-forget request to link a ticket to the knowledge graph.
func (p *Publisher) RequestKnowledgeLink(ticketID, title, description, companyID string) {
	if p.nc == nil {
		log.Println("[nats] NATS not connected — skipping knowledge graph linking")
		return
	}
	req := models.KnowledgeLinkRequest{
		TicketID:    ticketID,
		Title:       title,
		Description: description,
		CompanyID:   companyID,
	}
	data, err := json.Marshal(req)
	if err != nil {
		log.Printf("[nats] Failed to marshal knowledge link request: %v", err)
		return
	}
	if err := p.nc.Publish(SubjectKnowledgeLink, data); err != nil {
		log.Printf("[nats] Failed to publish knowledge link request: %v", err)
	}
}

func (p *Publisher) buildEvent(action string, ticket *models.Ticket, changes map[string]models.ChangeDetail, comment *models.EventComment, origin string) models.TicketEvent {
	priority := ticket.Priority
	data := models.TicketEventData{
		Title:      ticket.Title,
		Status:     string(ticket.Status),
		Type:       string(ticket.Type),
		Priority:   &priority,
		CreatedBy:  ticket.CreatedBy,
		AssignedTo: ticket.AssignedTo,
	}
	if origin != "" {
		data.Origin = &origin
	}
	return models.TicketEvent{
		Action:    action,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		TicketID:  ticket.ID,
		CompanyID: ticket.CompanyID,
		Data:      data,
		Changes:   changes,
		Comment:   comment,
	}
}

func (p *Publisher) publish(subject string, event models.TicketEvent) {
	if p.enc == nil {
		return
	}
	if err := p.enc.Publish(subject, event); err != nil {
		log.Printf("[nats] Failed to publish %s: %v", subject, err)
	}
}

// Close drains the NATS connection.
func (p *Publisher) Close() {
	if p.nc != nil {
		p.nc.Drain()
	}
}
