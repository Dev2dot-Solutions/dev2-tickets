package nats

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/Dev2dot-Solutions/dev2-tickets/internal/models"
)

type fakeCreator struct {
	created *models.Ticket
}

func (f *fakeCreator) Create(_ context.Context, ticket *models.Ticket) error {
	if ticket.ID == "" {
		ticket.ID = "generated-id"
	}
	f.created = ticket
	return nil
}

func newTestConsumer() (*Consumer, *fakeCreator) {
	repo := &fakeCreator{}
	// A zero-value Publisher is a no-op (nil connection), which is exactly
	// what the creation flow needs when NATS side effects are out of scope.
	return &Consumer{repo: repo, publisher: &Publisher{}}, repo
}

func decodeReply(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("reply is not valid JSON: %v\n%s", err, data)
	}
	return out
}

func TestHandleCreateInvalidJSON(t *testing.T) {
	c, _ := newTestConsumer()
	reply := decodeReply(t, c.handleCreate([]byte(`{not json`)))
	if reply["error"] != "invalid request body" {
		t.Fatalf("expected invalid request body error, got %v", reply)
	}
}

func TestHandleCreateValidationErrors(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		wantErr string
	}{
		{
			name:    "missing description",
			payload: `{"companyId":"11111111-2222-3333-4444-555555555555","title":"T"}`,
			wantErr: "description is required",
		},
		{
			name:    "missing companyId",
			payload: `{"title":"T","description":"D"}`,
			wantErr: "missing or invalid companyId",
		},
		{
			name:    "missing title",
			payload: `{"companyId":"11111111-2222-3333-4444-555555555555","description":"D"}`,
			wantErr: "title is required",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, repo := newTestConsumer()
			reply := decodeReply(t, c.handleCreate([]byte(tc.payload)))
			if reply["error"] != tc.wantErr {
				t.Fatalf("expected error %q, got %v", tc.wantErr, reply)
			}
			if repo.created != nil {
				t.Fatal("ticket must not be persisted on validation failure")
			}
		})
	}
}

func TestHandleCreateSuccess(t *testing.T) {
	c, repo := newTestConsumer()
	payload := `{
		"companyId": "11111111-2222-3333-4444-555555555555",
		"title": "Add dark mode",
		"description": "Clients want a dark theme",
		"priority": 2,
		"type": "request",
		"origin": "discord"
	}`

	reply := decodeReply(t, c.handleCreate([]byte(payload)))

	if _, hasErr := reply["error"]; hasErr {
		t.Fatalf("expected success reply, got %v", reply)
	}
	if reply["id"] != "generated-id" {
		t.Fatalf("expected real persisted id, got %v", reply["id"])
	}
	if reply["companyId"] != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("unexpected companyId: %v", reply["companyId"])
	}
	if reply["title"] != "Add dark mode" {
		t.Fatalf("unexpected title: %v", reply["title"])
	}
	if reply["description"] != "Clients want a dark theme" {
		t.Fatalf("unexpected description: %v", reply["description"])
	}
	if reply["type"] != "request" {
		t.Fatalf("expected type request, got %v", reply["type"])
	}
	if reply["priority"] != float64(2) {
		t.Fatalf("expected priority 2, got %v", reply["priority"])
	}
	if reply["status"] != "open" {
		t.Fatalf("expected status open, got %v", reply["status"])
	}
	if repo.created == nil {
		t.Fatal("expected ticket to be persisted")
	}
}

func TestHandleCreateDefaults(t *testing.T) {
	c, repo := newTestConsumer()
	payload := `{
		"companyId": "11111111-2222-3333-4444-555555555555",
		"title": "T",
		"description": "D"
	}`

	reply := decodeReply(t, c.handleCreate([]byte(payload)))

	if _, hasErr := reply["error"]; hasErr {
		t.Fatalf("expected success reply, got %v", reply)
	}
	// Contract: type defaults to "feature", priority defaults to 3.
	if reply["type"] != string(models.TicketTypeFeature) {
		t.Fatalf("expected default type feature, got %v", reply["type"])
	}
	if reply["priority"] != float64(3) {
		t.Fatalf("expected default priority 3, got %v", reply["priority"])
	}
	if repo.created != nil && repo.created.CreatedBy != nil {
		t.Fatal("agent-created tickets must not set createdBy")
	}
}
