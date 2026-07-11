package repository

import (
	"context"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
)

// TicketRepository defines the interface for ticket data access.
type TicketRepository interface {
	List(ctx context.Context, companyID string, filter TicketFilter) (*models.TicketListResponse, error)
	GetByID(ctx context.Context, id string) (*models.Ticket, error)
	Create(ctx context.Context, ticket *models.Ticket) error
	Update(ctx context.Context, id string, updates map[string]any) (*models.Ticket, error)
	Delete(ctx context.Context, id string) error
	Stats(ctx context.Context, companyID string) (*models.TicketStats, error)
	CountByStatus(ctx context.Context, companyID string, status models.TicketStatus) (int64, error)
	Exists(ctx context.Context, id string) (bool, error)
	GetRecent(ctx context.Context, companyID string, limit int) ([]models.TicketListItem, error)
}

// ConversationRepository defines the interface for comment data access.
type ConversationRepository interface {
	ListByTicket(ctx context.Context, ticketID string) ([]models.TicketConversation, error)
	Create(ctx context.Context, conv *models.TicketConversation) error
	DeleteByTicket(ctx context.Context, ticketID string) error
}

// UserRepository defines the interface for user lookups (read-only cross-service).
type UserRepository interface {
	GetByID(ctx context.Context, id string) (*models.UserInfo, error)
	GetByIDs(ctx context.Context, ids []string) ([]models.UserInfo, error)
	GetCompanyOwners(ctx context.Context, companyID string) ([]models.UserInfo, error)
}

// TicketFilter carries all possible list query filters.
type TicketFilter struct {
	Status     *string
	Type       *string
	Priority   *int
	AssignedTo *string
	CreatedBy  *string
	Search     *string
	Tag        *string
	Sort       string
	Limit      int
	Offset     int
}
