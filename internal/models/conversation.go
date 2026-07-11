package models

import "time"

// TicketConversation represents a single message on a ticket.
type TicketConversation struct {
	ID        string    `bson:"_id" json:"id"`
	TicketID  string    `bson:"ticket_id" json:"ticket_id"`
	AuthorID  *string   `bson:"author_id,omitempty" json:"author_id,omitempty"`
	Body      string    `bson:"body" json:"body"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

// ConversationInput is the request body for creating a comment.
type ConversationInput struct {
	AuthorID string `json:"author_id"`
	Body     string `json:"body"`
}

// ConversationResponse is the API response shape for a comment.
type ConversationResponse struct {
	ID         string  `json:"id"`
	TicketID   string  `json:"ticket_id"`
	AuthorID   *string `json:"author_id"`
	AuthorName *string `json:"author_name,omitempty"`
	AuthorRole *string `json:"author_role,omitempty"`
	Body       string  `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
}

// ConversationListResponse wraps a list of comments.
type ConversationListResponse struct {
	Comments []ConversationResponse `json:"comments"`
	Total    int                    `json:"total"`
}
