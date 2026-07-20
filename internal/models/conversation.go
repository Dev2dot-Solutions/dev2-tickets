package models

import "time"

// TicketConversation represents a single message on a ticket.
type TicketConversation struct {
	ID        string    `bson:"_id" json:"id"`
	TicketID  string    `bson:"ticketId" json:"ticketId"`
	AuthorID  *string   `bson:"authorId,omitempty" json:"authorId,omitempty"`
	Body      string    `bson:"body" json:"body"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}

// ConversationInput is the request body for creating a comment.
type ConversationInput struct {
	AuthorID string `json:"authorId"`
	Body     string `json:"body"`
}

// ConversationResponse is the API response shape for a comment.
type ConversationResponse struct {
	ID         string  `json:"id"`
	TicketID   string  `json:"ticketId"`
	AuthorID   *string `json:"authorId"`
	AuthorName *string `json:"authorName,omitempty"`
	AuthorRole *string `json:"authorRole,omitempty"`
	Body       string  `json:"body"`
	CreatedAt  time.Time `json:"createdAt"`
}

// ConversationListResponse wraps a list of comments.
type ConversationListResponse struct {
	Comments []ConversationResponse `json:"comments"`
	Total    int                    `json:"total"`
}
