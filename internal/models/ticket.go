package models

import "time"

// TicketStatus represents the lifecycle state of a ticket.
type TicketStatus string

const (
	TicketStatusOpen       TicketStatus = "open"
	TicketStatusInProgress TicketStatus = "in_progress"
	TicketStatusResolved   TicketStatus = "resolved"
	TicketStatusClosed     TicketStatus = "closed"
)

// TicketType categorises the nature of a ticket.
type TicketType string

const (
	TicketTypeBug         TicketType = "bug"
	TicketTypeFeature     TicketType = "feature"
	TicketTypeTask        TicketType = "task"
	TicketTypeImprovement TicketType = "improvement"
	TicketTypeRequest     TicketType = "request"
)

// TicketOrigin identifies the channel that created a ticket.
type TicketOrigin string

const (
	TicketOriginDiscord   TicketOrigin = "discord"
	TicketOriginClient    TicketOrigin = "client"
	TicketOriginDeveloper TicketOrigin = "developer"
)

// RequirementWorkflowStatus tracks the requirements intake workflow.
type RequirementWorkflowStatus string

const (
	ReqNotStarted            RequirementWorkflowStatus = "not_started"
	ReqClarificationRequested RequirementWorkflowStatus = "clarification_requested"
	ReqClientInput           RequirementWorkflowStatus = "client_input"
	ReqReadyForDevelopment   RequirementWorkflowStatus = "ready_for_development"
	ReqSynthesized           RequirementWorkflowStatus = "synthesized"
)

// RequirementQuestion represents a single Q&A in the requirements intake.
type RequirementQuestion struct {
	ID         string                      `bson:"id" json:"id"`
	Question   string                      `bson:"question" json:"question"`
	Category   string                      `bson:"category,omitempty" json:"category,omitempty"`
	Context    string                      `bson:"context,omitempty" json:"context,omitempty"`
	Answer     *string                     `bson:"answer,omitempty" json:"answer,omitempty"`
	AskedAt    time.Time                   `bson:"askedAt" json:"askedAt"`
	AnsweredAt *time.Time                  `bson:"answeredAt,omitempty" json:"answeredAt,omitempty"`
	AskedBy    string                      `bson:"askedBy" json:"askedBy"`
}

// TicketRequirements holds the requirements intake state for a ticket.
type TicketRequirements struct {
	WorkflowStatus RequirementWorkflowStatus `bson:"workflowStatus" json:"workflowStatus"`
	Questions      []RequirementQuestion     `bson:"questions,omitempty" json:"questions,omitempty"`
	PTItemKey      *string                   `bson:"ptItemKey,omitempty" json:"ptItemKey,omitempty"`
	SynthesizedAt  *time.Time                `bson:"synthesizedAt,omitempty" json:"synthesizedAt,omitempty"`
}

// Ticket is the core helpdesk entity.
type Ticket struct {
	ID           string              `bson:"_id" json:"id"`
	CompanyID    string              `bson:"companyId" json:"companyId"`
	Title        string              `bson:"title" json:"title"`
	Description  *string             `bson:"description,omitempty" json:"description,omitempty"`
	Type         TicketType          `bson:"type" json:"type"`
	Status       TicketStatus        `bson:"status" json:"status"`
	Priority     int                 `bson:"priority" json:"priority"`
	CreatedBy    *string             `bson:"createdBy,omitempty" json:"createdBy,omitempty"`
	AssignedTo   *string             `bson:"assignedTo,omitempty" json:"assignedTo,omitempty"`
	Origin          *TicketOrigin       `bson:"origin,omitempty" json:"origin,omitempty"`
	SourceUserID    *string             `bson:"sourceUserId,omitempty" json:"sourceUserId,omitempty"`
	SourceSessionID *string             `bson:"sourceSessionId,omitempty" json:"sourceSessionId,omitempty"`
	SourceProjectID *string             `bson:"sourceProjectId,omitempty" json:"sourceProjectId,omitempty"`
	Requirements *TicketRequirements `bson:"requirements,omitempty" json:"requirements,omitempty"`
	Tags         []string            `bson:"tags,omitempty" json:"tags,omitempty"`
	CreatedAt    time.Time           `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time           `bson:"updatedAt" json:"updatedAt"`
}

// TicketInput is the request body for creating a ticket.
type TicketInput struct {
	CompanyID   string     `json:"companyId"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Type        *string    `json:"type,omitempty"`
	Priority    *int       `json:"priority,omitempty"`
	CreatedBy   string     `json:"createdBy"`
	AssignedTo  *string    `json:"assignedTo,omitempty"`
}

// TicketUpdate is the request body for partial updates.
type TicketUpdate struct {
	Status      *string `json:"status,omitempty"`
	AssignedTo  *string `json:"assignedTo,omitempty"`
	Priority    *int    `json:"priority,omitempty"`
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
}

// TicketResponse is the API response shape for a single ticket.
type TicketResponse struct {
	ID                string             `json:"id"`
	CompanyID         string             `json:"companyId"`
	Title             string             `json:"title"`
	Description       *string            `json:"description"`
	Type              TicketType         `json:"type"`
	Status            TicketStatus       `json:"status"`
	Priority          int                `json:"priority"`
	CreatedBy         *string            `json:"createdBy"`
	AssignedTo        *string            `json:"assignedTo"`
	Origin            *TicketOrigin          `json:"origin,omitempty"`
	SourceUserID      *string                `json:"sourceUserId,omitempty"`
	SourceSessionID   *string                `json:"sourceSessionId,omitempty"`
	SourceProjectID   *string                `json:"sourceProjectId,omitempty"`
	Requirements      *TicketRequirements `json:"requirements,omitempty"`
	Tags              []string           `json:"tags"`
	CreatorName       *string            `json:"creatorName,omitempty"`
	AssigneeName      *string            `json:"assigneeName,omitempty"`
	Conversations     []ConversationResponse `json:"conversations,omitempty"`
	LinkedEntities    []LinkedEntity     `json:"linkedEntities,omitempty"`
	LinkedEntityCount int                `json:"linkedEntityCount,omitempty"`
	CreatedAt         time.Time          `json:"createdAt"`
	UpdatedAt         time.Time          `json:"updatedAt"`
}

// NewTicketResponse maps a persisted Ticket to its API/NATS response shape.
func NewTicketResponse(t *Ticket) TicketResponse {
	return TicketResponse{
		ID:           t.ID,
		CompanyID:    t.CompanyID,
		Title:        t.Title,
		Description:  t.Description,
		Type:         t.Type,
		Status:       t.Status,
		Priority:     t.Priority,
		CreatedBy:    t.CreatedBy,
		AssignedTo:   t.AssignedTo,
		Origin:          t.Origin,
		SourceUserID:    t.SourceUserID,
		SourceSessionID: t.SourceSessionID,
		SourceProjectID: t.SourceProjectID,
		Requirements: t.Requirements,
		Tags:         t.Tags,
		CreatedAt:    t.CreatedAt,
		UpdatedAt:    t.UpdatedAt,
	}
}

// LinkedEntity represents a knowledge graph entity linked to a ticket.
type LinkedEntity struct {
	RelationshipID   string  `json:"relationshipId"`
	RelationshipType string  `json:"relationshipType"`
	EntityType       string  `json:"entityType"`
	EntityID         string  `json:"entityId"`
	EntityName       *string `json:"entityName,omitempty"`
}

// TicketListItem is a summary for list endpoints.
type TicketListItem struct {
	ID                string    `json:"id"`
	CompanyID         string    `json:"companyId"`
	Title             string    `json:"title"`
	Description       *string   `json:"description"`
	Type              TicketType `json:"type"`
	Status            TicketStatus `json:"status"`
	Priority          int       `json:"priority"`
	CreatedBy         *string   `json:"createdBy"`
	AssignedTo        *string   `json:"assignedTo"`
	Origin            *TicketOrigin `json:"origin,omitempty"`
	SourceUserID      *string       `json:"sourceUserId,omitempty"`
	SourceSessionID   *string       `json:"sourceSessionId,omitempty"`
	SourceProjectID   *string       `json:"sourceProjectId,omitempty"`
	LinkedEntityCount int       `json:"linkedEntityCount"`
	CreatedAt         time.Time `json:"createdAt"`
}

// TicketListResponse is the paginated list response.
type TicketListResponse struct {
	Tickets []TicketListItem `json:"tickets"`
	Total   int64            `json:"total"`
	Limit   int              `json:"limit"`
	Offset  int              `json:"offset"`
}

// TicketStats holds aggregated statistics.
type TicketStats struct {
	Total  int64            `json:"total"`
	ByStatus map[string]int64 `json:"byStatus"`
	ByType  map[string]int64 `json:"byType"`
	Open    int64            `json:"open"`
	Recent  []TicketListItem `json:"recent"`
}

// UserInfo is a minimal user representation for enrichment.
type UserInfo struct {
	ID    string `bson:"_id" json:"id"`
	Email string `bson:"email" json:"email"`
	Name  string `bson:"name" json:"name"`
	Role  string `bson:"role" json:"role"`
}
