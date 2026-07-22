package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
	"github.com/go-chi/chi/v5"
)

// SubmitRequirements handles POST /tickets/{id}/requirements
func (h *TicketHandler) SubmitRequirements(w http.ResponseWriter, r *http.Request) {
	ticketID := chi.URLParam(r, "id")
	if !isValidUUID(ticketID) {
		respondError(w, http.StatusBadRequest, "invalid ticket id")
		return
	}

	ticket, err := h.ticketRepo.GetByID(r.Context(), ticketID)
	if err != nil {
		log.Printf("[requirements] Get ticket error: %v", err)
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

	var body struct {
		Answers []struct {
			QuestionID string `json:"questionId"`
			Answer     string `json:"answer"`
		} `json:"answers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(body.Answers) == 0 {
		respondError(w, http.StatusBadRequest, "answers are required")
		return
	}

	// Initialize requirements if not present
	if ticket.Requirements == nil {
		ticket.Requirements = &models.TicketRequirements{
			WorkflowStatus: models.ReqNotStarted,
			Questions:      []models.RequirementQuestion{},
		}
	}

	// Map answers to existing questions or create new ones
	now := time.Now().UTC()
	for _, a := range body.Answers {
		found := false
		for i, q := range ticket.Requirements.Questions {
			if q.ID == a.QuestionID {
				ticket.Requirements.Questions[i].Answer = &a.Answer
				ticket.Requirements.Questions[i].AnsweredAt = &now
				found = true
				break
			}
		}
		if !found {
			// New question from this submission
			ticket.Requirements.Questions = append(ticket.Requirements.Questions, models.RequirementQuestion{
				ID:         a.QuestionID,
				Question:   a.QuestionID, // placeholder; real question text set elsewhere
				Answer:     &a.Answer,
				AskedAt:    now,
				AnsweredAt: &now,
				AskedBy:    "",
			})
		}
	}

	// Advance workflow
	if ticket.Requirements.WorkflowStatus == models.ReqNotStarted || ticket.Requirements.WorkflowStatus == models.ReqClarificationRequested {
		ticket.Requirements.WorkflowStatus = models.ReqClientInput
	}

	// Persist
	updates := map[string]any{
		"requirements": ticket.Requirements,
	}
	if _, err := h.ticketRepo.Update(r.Context(), ticketID, updates); err != nil {
		log.Printf("[requirements] Update error: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to update requirements")
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"message": "Requirements answers submitted",
	})
}

// RequestRequirements creates a requirements request for a feature ticket.
// This is typically called by the dev2-chat service via NATS.
func (h *TicketHandler) RequestRequirements(ticketID string, questions []models.RequirementQuestion, askedBy string) error {
	ticket, err := h.ticketRepo.GetByID(nil, ticketID)
	// Note: In a real HTTP handler, this would be called with context.
	// For NATS-initiated calls, we'd use a background context.
	_ = ticket
	_ = err
	_ = questions
	_ = askedBy
	// This is a placeholder — full implementation requires context passing.
	// The actual workflow is: validate ticket is 'feature' type, create questions,
	// update workflow status, send email to creator.
	return nil
}
