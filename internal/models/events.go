package models

// TicketEvent is published to NATS JetStream for ticket lifecycle events.
type TicketEvent struct {
	Action    string         `json:"action"`
	Timestamp string         `json:"timestamp"`
	TicketID  string         `json:"ticket_id"`
	CompanyID string         `json:"company_id"`
	Data      TicketEventData `json:"data"`
	Changes   map[string]ChangeDetail `json:"changes,omitempty"`
	Comment   *EventComment  `json:"comment,omitempty"`
}

// TicketEventData holds the core ticket fields for an event.
type TicketEventData struct {
	Title      string  `json:"title"`
	Status     string  `json:"status"`
	Type       string  `json:"type"`
	Priority   *int    `json:"priority"`
	CreatedBy  *string `json:"created_by,omitempty"`
	AssignedTo *string `json:"assigned_to,omitempty"`
}

// ChangeDetail records a field change for audit.
type ChangeDetail struct {
	From any `json:"from"`
	To   any `json:"to"`
}

// EventComment carries comment data in ticket events.
type EventComment struct {
	AuthorID string `json:"author_id"`
	Body     string `json:"body"`
}

// KnowledgeLinkRequest is the NATS request to link a ticket to the knowledge graph.
type KnowledgeLinkRequest struct {
	TicketID    string `json:"ticket_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CompanyID   string `json:"company_id"`
}
