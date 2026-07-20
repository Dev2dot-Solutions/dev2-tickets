package models

// TicketEvent is published to NATS JetStream for ticket lifecycle events.
type TicketEvent struct {
	Action    string         `json:"action"`
	Timestamp string         `json:"timestamp"`
	TicketID  string         `json:"ticketId"`
	CompanyID string         `json:"companyId"`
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
	CreatedBy  *string `json:"createdBy,omitempty"`
	AssignedTo *string `json:"assignedTo,omitempty"`
	// Origin records where the ticket originated (e.g. "discord", "client",
	// "developer") when created via the tickets.create request-reply subject.
	Origin *string `json:"origin,omitempty"`
}

// ChangeDetail records a field change for audit.
type ChangeDetail struct {
	From any `json:"from"`
	To   any `json:"to"`
}

// EventComment carries comment data in ticket events.
type EventComment struct {
	AuthorID string `json:"authorId"`
	Body     string `json:"body"`
}

// KnowledgeLinkRequest is the NATS request to link a ticket to the knowledge graph.
type KnowledgeLinkRequest struct {
	TicketID    string `json:"ticketId"`
	Title       string `json:"title"`
	Description string `json:"description"`
	CompanyID   string `json:"companyId"`
}

// TicketCreateRequest is the request payload for the tickets.create
// request-reply subject, used by agents (e.g. dev2-llm-service) to create
// real, persisted tickets.
type TicketCreateRequest struct {
	CompanyID   string  `json:"companyId"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Priority    *int    `json:"priority,omitempty"`
	Type        *string `json:"type,omitempty"`
	Origin      string  `json:"origin,omitempty"`
}

// ErrorResponse is the standard error reply shape for request-reply subjects.
type ErrorResponse struct {
	Error string `json:"error"`
}
