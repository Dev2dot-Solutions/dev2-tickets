package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
	"github.com/go-chi/chi/v5"
)

// ListComments handles GET /tickets/{id}/comments
func (h *TicketHandler) ListComments(w http.ResponseWriter, r *http.Request) {
	ticketID := chi.URLParam(r, "id")
	if !isValidUUID(ticketID) {
		respondError(w, http.StatusBadRequest, "invalid ticket id")
		return
	}

	ticket, err := h.ticketRepo.GetByID(r.Context(), ticketID)
	if err != nil {
		log.Printf("[comments] Get ticket error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to get ticket")
		return
	}
	if ticket == nil {
		respondError(w, http.StatusNotFound, "ticket not found")
		return
	}
	if !enforceCompanyScope(w, r, ticket.CompanyID) {
		return
	}

	convs, err := h.conversationRepo.ListByTicket(r.Context(), ticketID)
	if err != nil {
		log.Printf("[comments] List error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to list comments")
		return
	}

	responses := make([]models.ConversationResponse, len(convs))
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
		responses[i] = cr
	}

	respondJSON(w, http.StatusOK, models.ConversationListResponse{
		Comments: responses,
		Total:    len(responses),
	})
}

// CreateComment handles POST /tickets/{id}/comments
func (h *TicketHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	ticketID := chi.URLParam(r, "id")
	if !isValidUUID(ticketID) {
		respondError(w, http.StatusBadRequest, "invalid ticket id")
		return
	}

	ticket, err := h.ticketRepo.GetByID(r.Context(), ticketID)
	if err != nil {
		log.Printf("[comments] Get ticket error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to get ticket")
		return
	}
	if ticket == nil {
		respondError(w, http.StatusNotFound, "ticket not found")
		return
	}
	if !enforceCompanyScope(w, r, ticket.CompanyID) {
		return
	}

	var input models.ConversationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input.Body = strings.TrimSpace(input.Body)
	if !isValidUUID(input.AuthorID) {
		respondError(w, http.StatusBadRequest, "missing or invalid authorId")
		return
	}
	if input.Body == "" {
		respondError(w, http.StatusBadRequest, "body is required")
		return
	}

	conv := &models.TicketConversation{
		TicketID: ticketID,
		AuthorID: &input.AuthorID,
		Body:     input.Body,
	}

	if err := h.conversationRepo.Create(r.Context(), conv); err != nil {
		log.Printf("[comments] Create error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create comment")
		return
	}

	// Auto-transition: if assignee comments on an open ticket, move to in_progress
	if ticket.AssignedTo != nil && *ticket.AssignedTo == input.AuthorID && ticket.Status == models.TicketStatusOpen {
		updates := map[string]any{"status": "in_progress"}
		if updated, err := h.ticketRepo.Update(r.Context(), ticketID, updates); err == nil {
			ticket = updated
		}
	}

	// Fire-and-forget: NATS event
	go h.natsPublisher.PublishCommented(ticket, input.AuthorID, input.Body)

	// Build response
	resp := models.ConversationResponse{
		ID:       conv.ID,
		TicketID: conv.TicketID,
		AuthorID: conv.AuthorID,
		Body:     conv.Body,
		CreatedAt: conv.CreatedAt,
	}
	if user, err := h.userRepo.GetByID(r.Context(), input.AuthorID); err == nil && user != nil {
		resp.AuthorName = &user.Name
		resp.AuthorRole = &user.Role
	}

	respondJSON(w, http.StatusCreated, resp)
}
