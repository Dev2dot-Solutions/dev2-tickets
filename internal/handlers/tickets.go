package handlers

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
	"github.com/Dev2dot-Solutions/dev2-tickets/internal/email"
	"github.com/Dev2dot-Solutions/dev2-tickets/internal/repository"
	"github.com/go-chi/chi/v5"
)

// TicketHandler handles ticket CRUD HTTP requests.
type TicketHandler struct {
	ticketRepo       repository.TicketRepository
	conversationRepo repository.ConversationRepository
	userRepo         repository.UserRepository
	natsPublisher    NATSPublisher
	emailSender      EmailSender
}

// NATSPublisher is the interface the handler needs for NATS events.
type NATSPublisher interface {
	PublishCreated(ticket *models.Ticket)
	PublishUpdated(ticket *models.Ticket, changes map[string]models.ChangeDetail)
	PublishDeleted(ticket *models.Ticket)
	PublishCommented(ticket *models.Ticket, authorID, body string)
	RequestKnowledgeLink(ticketID, title, description, companyID string)
}

// EmailSender is the interface the handler needs for email notifications.
type EmailSender interface {
	SendTicketNotification(params email.NotificationParams)
	SendBulkTicketNotification(params email.NotificationParams, recipients []struct{ Email, Name string })
}

// NewTicketHandler creates a new TicketHandler.
func NewTicketHandler(
	ticketRepo repository.TicketRepository,
	conversationRepo repository.ConversationRepository,
	userRepo repository.UserRepository,
	natsPub NATSPublisher,
	emailSender EmailSender,
) *TicketHandler {
	return &TicketHandler{
		ticketRepo:       ticketRepo,
		conversationRepo: conversationRepo,
		userRepo:         userRepo,
		natsPublisher:    natsPub,
		emailSender:      emailSender,
	}
}

// Routes registers all ticket routes on a chi router.
func (h *TicketHandler) Routes(r chi.Router) {
	r.Route("/tickets", func(r chi.Router) {
		r.Get("/", h.List)
		r.Post("/", h.Create)
		r.Get("/stats", h.Stats)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetByID)
			r.Patch("/", h.Update)
			r.Delete("/", h.Delete)
			r.Get("/comments", h.ListComments)
			r.Post("/comments", h.CreateComment)
			r.Post("/requirements", h.SubmitRequirements)
		})
	})
}

// List handles GET /tickets
func (h *TicketHandler) List(w http.ResponseWriter, r *http.Request) {
	companyID := r.URL.Query().Get("company_id")
	if !isValidUUID(companyID) {
		respondError(w, http.StatusBadRequest, "missing or invalid company_id")
		return
	}

	filter := repository.TicketFilter{
		Sort:   r.URL.Query().Get("sort"),
		Limit:  50,
		Offset: 0,
	}

	if s := r.URL.Query().Get("status"); s != "" {
		filter.Status = &s
	}
	if t := r.URL.Query().Get("type"); t != "" {
		filter.Type = &t
	}
	if p := r.URL.Query().Get("priority"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			filter.Priority = &v
		}
	}
	if a := r.URL.Query().Get("assigned_to"); a != "" && isValidUUID(a) {
		filter.AssignedTo = &a
	}
	if c := r.URL.Query().Get("created_by"); c != "" && isValidUUID(c) {
		filter.CreatedBy = &c
	}
	if search := r.URL.Query().Get("search"); search != "" {
		filter.Search = &search
	}
	if tag := r.URL.Query().Get("tag"); tag != "" {
		filter.Tag = &tag
	}
	if limit := r.URL.Query().Get("limit"); limit != "" {
		if v, err := strconv.Atoi(limit); err == nil {
			filter.Limit = v
		}
	}
	if offset := r.URL.Query().Get("offset"); offset != "" {
		if v, err := strconv.Atoi(offset); err == nil {
			filter.Offset = v
		}
	}

	resp, err := h.ticketRepo.List(r.Context(), companyID, filter)
	if err != nil {
		log.Printf("[tickets] List error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to list tickets")
		return
	}

	respondJSON(w, http.StatusOK, resp)
}

// Create handles POST /tickets
func (h *TicketHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input models.TicketInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Validation
	if !isValidUUID(input.CompanyID) {
		respondError(w, http.StatusBadRequest, "missing or invalid company_id")
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		respondError(w, http.StatusBadRequest, "title is required")
		return
	}
	if !isValidUUID(input.CreatedBy) {
		respondError(w, http.StatusBadRequest, "missing or invalid created_by")
		return
	}

	// Validate type
	ticketType := models.TicketTypeTask
	if input.Type != nil {
		switch *input.Type {
		case "bug", "feature", "task", "improvement":
			ticketType = models.TicketType(*input.Type)
		default:
			ticketType = models.TicketTypeTask
		}
	}

	// Validate and clamp priority
	priority := 3
	if input.Priority != nil {
		priority = clampInt(*input.Priority, 1, 5)
	}

	// Validate assigned_to if provided
	if input.AssignedTo != nil && *input.AssignedTo != "" {
		if !isValidUUID(*input.AssignedTo) {
			respondError(w, http.StatusBadRequest, "invalid assigned_to")
			return
		}
	} else {
		input.AssignedTo = nil
	}

	ticket := &models.Ticket{
		CompanyID:   input.CompanyID,
		Title:       input.Title,
		Description: input.Description,
		Type:        ticketType,
		Status:      models.TicketStatusOpen,
		Priority:    priority,
		CreatedBy:   &input.CreatedBy,
		AssignedTo:  input.AssignedTo,
		Tags:        []string{},
	}

	if err := h.ticketRepo.Create(r.Context(), ticket); err != nil {
		log.Printf("[tickets] Create error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create ticket")
		return
	}

	// Fire-and-forget: knowledge graph linking
	go h.natsPublisher.RequestKnowledgeLink(ticket.ID, ticket.Title, stringPtrValue(ticket.Description), ticket.CompanyID)

	// Fire-and-forget: NATS event
	go h.natsPublisher.PublishCreated(ticket)

	// Fire-and-forget: email notifications to company admins
	go func() {
		owners, err := h.userRepo.GetCompanyOwners(r.Context(), ticket.CompanyID)
		if err != nil {
			log.Printf("[tickets] Failed to get owners for notification: %v", err)
			return
		}
		for _, owner := range owners {
			h.emailSender.SendTicketNotification(email.NotificationParams{
				TicketID:    ticket.ID,
				TicketTitle: ticket.Title,
				Status:      string(ticket.Status),
				ChangeType:  "created",
				RecipientName:  owner.Name,
				RecipientEmail: owner.Email,
				SiteURL:     "https://dev2.solutions",
			})
		}
	}()

	respondJSON(w, http.StatusCreated, ticketToResponse(ticket))
}

// GetByID handles GET /tickets/{id}
func (h *TicketHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !isValidUUID(id) {
		respondError(w, http.StatusBadRequest, "invalid ticket id")
		return
	}

	ticket, err := h.ticketRepo.GetByID(r.Context(), id)
	if err != nil {
		log.Printf("[tickets] GetByID error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to get ticket")
		return
	}
	if ticket == nil {
		respondError(w, http.StatusNotFound, "ticket not found")
		return
	}

	resp := ticketToFullResponse(ticket)

	// Enrich with conversations
	convs, err := h.conversationRepo.ListByTicket(r.Context(), id)
	if err == nil {
		resp.Conversations = make([]models.ConversationResponse, len(convs))
		for i, c := range convs {
			cr := models.ConversationResponse{
				ID:        c.ID,
				TicketID:  c.TicketID,
				AuthorID:  c.AuthorID,
				Body:      c.Body,
				CreatedAt: c.CreatedAt,
			}
			if c.AuthorID != nil {
				if user, err := h.userRepo.GetByID(r.Context(), *c.AuthorID); err == nil && user != nil {
					cr.AuthorName = &user.Name
					cr.AuthorRole = &user.Role
				}
			}
			resp.Conversations[i] = cr
		}
	}

	// Enrich with creator/assignee names
	if ticket.CreatedBy != nil {
		if user, err := h.userRepo.GetByID(r.Context(), *ticket.CreatedBy); err == nil && user != nil {
			resp.CreatorName = &user.Name
		}
	}
	if ticket.AssignedTo != nil {
		if user, err := h.userRepo.GetByID(r.Context(), *ticket.AssignedTo); err == nil && user != nil {
			resp.AssigneeName = &user.Name
		}
	}

	respondJSON(w, http.StatusOK, resp)
}

// Update handles PATCH /tickets/{id}
func (h *TicketHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !isValidUUID(id) {
		respondError(w, http.StatusBadRequest, "invalid ticket id")
		return
	}

	ticket, err := h.ticketRepo.GetByID(r.Context(), id)
	if err != nil {
		log.Printf("[tickets] Update get error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to get ticket")
		return
	}
	if ticket == nil {
		respondError(w, http.StatusNotFound, "ticket not found")
		return
	}

	var update models.TicketUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updates := make(map[string]any)
	changes := make(map[string]models.ChangeDetail)

	if update.Status != nil {
		validStatuses := map[string]bool{"open": true, "in_progress": true, "resolved": true, "closed": true}
		if !validStatuses[*update.Status] {
			respondError(w, http.StatusBadRequest, "invalid status")
			return
		}
		if string(ticket.Status) != *update.Status {
			updates["status"] = *update.Status
			changes["status"] = models.ChangeDetail{From: string(ticket.Status), To: *update.Status}
		}
	}

	if update.AssignedTo != nil {
		if *update.AssignedTo == "" {
			// Unassign
			if ticket.AssignedTo != nil {
				updates["assigned_to"] = nil
				changes["assigned_to"] = models.ChangeDetail{From: *ticket.AssignedTo, To: nil}
			}
		} else {
			if !isValidUUID(*update.AssignedTo) {
				respondError(w, http.StatusBadRequest, "invalid assigned_to")
				return
			}
			if ticket.AssignedTo == nil || *ticket.AssignedTo != *update.AssignedTo {
				updates["assigned_to"] = *update.AssignedTo
				changes["assigned_to"] = models.ChangeDetail{From: ticket.AssignedTo, To: *update.AssignedTo}
			}
		}
	}

	if update.Priority != nil {
		clamped := clampInt(*update.Priority, 1, 5)
		if ticket.Priority != clamped {
			updates["priority"] = clamped
			changes["priority"] = models.ChangeDetail{From: ticket.Priority, To: clamped}
		}
	}

	if update.Title != nil {
		trimmed := strings.TrimSpace(*update.Title)
		if trimmed == "" {
			respondError(w, http.StatusBadRequest, "title cannot be empty")
			return
		}
		if ticket.Title != trimmed {
			updates["title"] = trimmed
			changes["title"] = models.ChangeDetail{From: ticket.Title, To: trimmed}
		}
	}

	if update.Description != nil {
		if ticket.Description == nil || *ticket.Description != *update.Description {
			updates["description"] = *update.Description
			changes["description"] = models.ChangeDetail{From: stringPtrValue(ticket.Description), To: *update.Description}
		}
	}

	if len(updates) == 0 {
		respondJSON(w, http.StatusOK, ticketToResponse(ticket))
		return
	}

	updated, err := h.ticketRepo.Update(r.Context(), id, updates)
	if err != nil {
		log.Printf("[tickets] Update error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to update ticket")
		return
	}

	// Fire-and-forget: NATS event
	go h.natsPublisher.PublishUpdated(updated, changes)

	// Fire-and-forget: email notifications for status changes
	if _, ok := changes["status"]; ok {
		go func() {
			// Simplified: notify the creator if not the updater
			// Full implementation would use getTicketNotificationRecipients
			change := changes["status"]
			from, _ := change.From.(string)
			to, _ := change.To.(string)
			log.Printf("[tickets] Status changed from %s to %s on ticket %s", from, to, id)
		}()
	}

	respondJSON(w, http.StatusOK, ticketToResponse(updated))
}

// Delete handles DELETE /tickets/{id}
func (h *TicketHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !isValidUUID(id) {
		respondError(w, http.StatusBadRequest, "invalid ticket id")
		return
	}

	ticket, err := h.ticketRepo.GetByID(r.Context(), id)
	if err != nil {
		log.Printf("[tickets] Delete get error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to get ticket")
		return
	}
	if ticket == nil {
		respondError(w, http.StatusNotFound, "ticket not found")
		return
	}

	// Fire-and-forget: NATS event
	go h.natsPublisher.PublishDeleted(ticket)

	// Delete conversations
	if err := h.conversationRepo.DeleteByTicket(r.Context(), id); err != nil {
		log.Printf("[tickets] Failed to delete conversations: %v", err)
	}

	// Delete ticket
	if err := h.ticketRepo.Delete(r.Context(), id); err != nil {
		log.Printf("[tickets] Delete error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete ticket")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Stats handles GET /tickets/stats
func (h *TicketHandler) Stats(w http.ResponseWriter, r *http.Request) {
	companyID := r.URL.Query().Get("company_id")
	if !isValidUUID(companyID) {
		respondError(w, http.StatusBadRequest, "missing or invalid company_id")
		return
	}

	stats, err := h.ticketRepo.Stats(r.Context(), companyID)
	if err != nil {
		log.Printf("[tickets] Stats error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to get stats")
		return
	}

	// Get recent tickets
	recent, err := h.ticketRepo.GetRecent(r.Context(), companyID, 5)
	if err == nil {
		stats.Recent = recent
	}

	respondJSON(w, http.StatusOK, stats)
}

// Helpers

func ticketToResponse(t *models.Ticket) models.TicketResponse {
	return models.TicketResponse{
		ID:          t.ID,
		CompanyID:   t.CompanyID,
		Title:       t.Title,
		Description: t.Description,
		Type:        t.Type,
		Status:      t.Status,
		Priority:    t.Priority,
		CreatedBy:   t.CreatedBy,
		AssignedTo:  t.AssignedTo,
		Requirements: t.Requirements,
		Tags:        t.Tags,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

func ticketToFullResponse(t *models.Ticket) models.TicketResponse {
	r := ticketToResponse(t)
	r.Conversations = []models.ConversationResponse{}
	r.LinkedEntities = []models.LinkedEntity{}
	return r
}

func stringPtrValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// intPtr returns a pointer to an int.
func intPtr(i int) *int {
	return &i
}

// parseInt safely parses an integer from a query string, returning 0 on error.
func parseInt(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return v
}

// parseClampedInt parses and clamps an integer.
func parseClampedInt(s string, min, max, def int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return int(math.Max(float64(min), math.Min(float64(max), float64(v))))
}
