package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
)

type fakeCreator struct {
	created *models.Ticket
	err     error
}

func (f *fakeCreator) Create(_ context.Context, ticket *models.Ticket) error {
	if f.err != nil {
		return f.err
	}
	if ticket.ID == "" {
		ticket.ID = "generated-id"
	}
	f.created = ticket
	return nil
}

type fakePublisher struct {
	ticket *models.Ticket
	calls  int
}

func (f *fakePublisher) PublishCreated(ticket *models.Ticket) {
	f.ticket = ticket
	f.calls++
}

const (
	testCompanyID = "11111111-2222-3333-4444-555555555555"
	testUserID    = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

func TestCreateTicketValidation(t *testing.T) {
	cases := []struct {
		name    string
		in      CreateTicketInput
		wantErr string
	}{
		{
			name:    "missing companyId",
			in:      CreateTicketInput{Title: "T"},
			wantErr: "missing or invalid companyId",
		},
		{
			name:    "invalid companyId",
			in:      CreateTicketInput{CompanyID: "not-a-uuid", Title: "T"},
			wantErr: "missing or invalid companyId",
		},
		{
			name:    "empty title",
			in:      CreateTicketInput{CompanyID: testCompanyID, Title: "   "},
			wantErr: "title is required",
		},
		{
			name:    "createdBy required but missing",
			in:      CreateTicketInput{CompanyID: testCompanyID, Title: "T", RequireCreatedBy: true},
			wantErr: "missing or invalid createdBy",
		},
		{
			name:    "createdBy invalid when provided",
			in:      CreateTicketInput{CompanyID: testCompanyID, Title: "T", CreatedBy: "nope"},
			wantErr: "missing or invalid createdBy",
		},
		{
			name:    "invalid assignedTo",
			in:      CreateTicketInput{CompanyID: testCompanyID, Title: "T", AssignedTo: strPtr("nope")},
			wantErr: "invalid assignedTo",
		},
		{
			name:    "invalid origin",
			in:      CreateTicketInput{CompanyID: testCompanyID, Title: "T", Origin: "email"},
			wantErr: "invalid origin",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeCreator{}
			pub := &fakePublisher{}
			_, err := CreateTicket(context.Background(), repo, pub, tc.in)
			if err == nil {
				t.Fatalf("expected error %q, got nil", tc.wantErr)
			}
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("expected ValidationError, got %T: %v", err, err)
			}
			if ve.Message != tc.wantErr {
				t.Fatalf("expected error %q, got %q", tc.wantErr, ve.Message)
			}
			if repo.created != nil {
				t.Fatal("ticket must not be persisted on validation failure")
			}
			if pub.calls != 0 {
				t.Fatal("event must not be published on validation failure")
			}
		})
	}
}

func TestCreateTicketDefaults(t *testing.T) {
	repo := &fakeCreator{}
	pub := &fakePublisher{}

	ticket, err := CreateTicket(context.Background(), repo, pub, CreateTicketInput{
		CompanyID: testCompanyID,
		Title:     "  My ticket  ",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ticket.Title != "My ticket" {
		t.Fatalf("expected trimmed title, got %q", ticket.Title)
	}
	if ticket.Type != models.TicketTypeTask {
		t.Fatalf("expected default type task, got %q", ticket.Type)
	}
	if ticket.Priority != 3 {
		t.Fatalf("expected default priority 3, got %d", ticket.Priority)
	}
	if ticket.Status != models.TicketStatusOpen {
		t.Fatalf("expected status open, got %q", ticket.Status)
	}
	if ticket.CreatedBy != nil {
		t.Fatal("expected nil createdBy for agent-created ticket")
	}
}

func TestCreateTicketSuccess(t *testing.T) {
	repo := &fakeCreator{}
	pub := &fakePublisher{}

	ticket, err := CreateTicket(context.Background(), repo, pub, CreateTicketInput{
		CompanyID:        testCompanyID,
		Title:            "Bug report",
		Description:      strPtr("something broke"),
		Type:             strPtr("bug"),
		Priority:         intPtr(9), // clamped to 5
		CreatedBy:        testUserID,
		RequireCreatedBy: true,
		Origin:           "discord",
		SourceUserID:     " source-user ",
		SourceSessionID:  "source-session",
		SourceProjectID:  "source-project",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.created != ticket {
		t.Fatal("expected the same ticket to be persisted")
	}
	if ticket.ID != "generated-id" {
		t.Fatalf("expected persisted id, got %q", ticket.ID)
	}
	if ticket.Type != models.TicketTypeBug {
		t.Fatalf("expected type bug, got %q", ticket.Type)
	}
	if ticket.Priority != 5 {
		t.Fatalf("expected clamped priority 5, got %d", ticket.Priority)
	}
	if ticket.CreatedBy == nil || *ticket.CreatedBy != testUserID {
		t.Fatalf("expected createdBy %q, got %v", testUserID, ticket.CreatedBy)
	}
	if pub.calls != 1 {
		t.Fatalf("expected 1 published event, got %d", pub.calls)
	}
	if pub.ticket != ticket {
		t.Fatal("expected the persisted ticket on the event")
	}
	if ticket.Origin == nil || *ticket.Origin != models.TicketOriginDiscord {
		t.Fatalf("expected persisted origin discord, got %v", ticket.Origin)
	}
	if ticket.SourceUserID == nil || *ticket.SourceUserID != "source-user" {
		t.Fatalf("expected persisted source user ID, got %v", ticket.SourceUserID)
	}
	if ticket.SourceSessionID == nil || *ticket.SourceSessionID != "source-session" {
		t.Fatalf("expected persisted source session ID, got %v", ticket.SourceSessionID)
	}
	if ticket.SourceProjectID == nil || *ticket.SourceProjectID != "source-project" {
		t.Fatalf("expected persisted source project ID, got %v", ticket.SourceProjectID)
	}
}

func TestCreateTicketRepoError(t *testing.T) {
	repo := &fakeCreator{err: errors.New("mongo down")}
	pub := &fakePublisher{}

	_, err := CreateTicket(context.Background(), repo, pub, CreateTicketInput{
		CompanyID: testCompanyID,
		Title:     "T",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	var ve *ValidationError
	if errors.As(err, &ve) {
		t.Fatalf("persistence failure must not be a ValidationError: %v", err)
	}
	if pub.calls != 0 {
		t.Fatal("event must not be published on persistence failure")
	}
}
