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
	AskedAt    time.Time                   `bson:"asked_at" json:"asked_at"`
	AnsweredAt *time.Time                  `bson:"answered_at,omitempty" json:"answered_at,omitempty"`
	AskedBy    string                      `bson:"asked_by" json:"asked_by"`
}

// TicketRequirements holds the requirements intake state for a ticket.
type TicketRequirements struct {
	WorkflowStatus RequirementWorkflowStatus `bson:"workflow_status" json:"workflow_status"`
	Questions      []RequirementQuestion     `bson:"questions,omitempty" json:"questions,omitempty"`
	PTItemKey      *string                   `bson:"pt_item_key,omitempty" json:"pt_item_key,omitempty"`
	SynthesizedAt  *time.Time                `bson:"synthesized_at,omitempty" json:"synthesized_at,omitempty"`
}

// Ticket is the core helpdesk entity.
type Ticket struct {
	ID           string              `bson:"_id" json:"id"`
	CompanyID    string              `bson:"company_id" json:"company_id"`
	Title        string              `bson:"title" json:"title"`
	Description  *string             `bson:"description,omitempty" json:"description,omitempty"`
	Type         TicketType          `bson:"type" json:"type"`
	Status       TicketStatus        `bson:"status" json:"status"`
	Priority     int                 `bson:"priority" json:"priority"`
	CreatedBy    *string             `bson:"created_by,omitempty" json:"created_by,omitempty"`
	AssignedTo   *string             `bson:"assigned_to,omitempty" json:"assigned_to,omitempty"`
	Requirements *TicketRequirements `bson:"requirements,omitempty" json:"requirements,omitempty"`
	Tags         []string            `bson:"tags,omitempty" json:"tags,omitempty"`
	CreatedAt    time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time           `bson:"updated_at" json:"updated_at"`
}

// TicketInput is the request body for creating a ticket.
type TicketInput struct {
	CompanyID   string     `json:"company_id"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	Type        *string    `json:"type,omitempty"`
	Priority    *int       `json:"priority,omitempty"`
	CreatedBy   string     `json:"created_by"`
	AssignedTo  *string    `json:"assigned_to,omitempty"`
}

// TicketUpdate is the request body for partial updates.
type TicketUpdate struct {
	Status      *string `json:"status,omitempty"`
	AssignedTo  *string `json:"assigned_to,omitempty"`
	Priority    *int    `json:"priority,omitempty"`
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
}

// TicketResponse is the API response shape for a single ticket.
type TicketResponse struct {
	ID                string             `json:"id"`
	CompanyID         string             `json:"company_id"`
	Title             string             `json:"title"`
	Description       *string            `json:"description"`
	Type              TicketType         `json:"type"`
	Status            TicketStatus       `json:"status"`
	Priority          int                `json:"priority"`
	CreatedBy         *string            `json:"created_by"`
	AssignedTo        *string            `json:"assigned_to"`
	Requirements      *TicketRequirements `json:"requirements,omitempty"`
	Tags              []string           `json:"tags"`
	CreatorName       *string            `json:"creator_name,omitempty"`
	AssigneeName      *string            `json:"assignee_name,omitempty"`
	Conversations     []ConversationResponse `json:"conversations,omitempty"`
	LinkedEntities    []LinkedEntity     `json:"linked_entities,omitempty"`
	LinkedEntityCount int                `json:"linked_entity_count,omitempty"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}

// LinkedEntity represents a knowledge graph entity linked to a ticket.
type LinkedEntity struct {
	RelationshipID   string  `json:"relationship_id"`
	RelationshipType string  `json:"relationship_type"`
	EntityType       string  `json:"entity_type"`
	EntityID         string  `json:"entity_id"`
	EntityName       *string `json:"entity_name,omitempty"`
}

// TicketListItem is a summary for list endpoints.
type TicketListItem struct {
	ID                string    `json:"id"`
	CompanyID         string    `json:"company_id"`
	Title             string    `json:"title"`
	Description       *string   `json:"description"`
	Type              TicketType `json:"type"`
	Status            TicketStatus `json:"status"`
	Priority          int       `json:"priority"`
	CreatedBy         *string   `json:"created_by"`
	AssignedTo        *string   `json:"assigned_to"`
	LinkedEntityCount int       `json:"linked_entity_count"`
	CreatedAt         time.Time `json:"created_at"`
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
	ByStatus map[string]int64 `json:"by_status"`
	ByType  map[string]int64 `json:"by_type"`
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
