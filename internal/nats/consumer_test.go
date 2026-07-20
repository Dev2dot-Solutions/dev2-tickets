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
		"origin": "discord",
		"sourceUserId": "discord-user",
		"sourceSessionId": "discord-session",
		"sourceProjectId": "project-id",
		"userId": "ignored-legacy-user",
		"sessionId": "ignored-legacy-session"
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
	if reply["origin"] != "discord" || reply["sourceUserId"] != "discord-user" ||
		reply["sourceSessionId"] != "discord-session" || reply["sourceProjectId"] != "project-id" {
		t.Fatalf("expected source attribution in reply, got %v", reply)
	}
	if repo.created == nil {
		t.Fatal("expected ticket to be persisted")
	}
	if repo.created.Origin == nil || *repo.created.Origin != models.TicketOriginDiscord ||
		repo.created.SourceUserID == nil || *repo.created.SourceUserID != "discord-user" ||
		repo.created.SourceSessionID == nil || *repo.created.SourceSessionID != "discord-session" ||
		repo.created.SourceProjectID == nil || *repo.created.SourceProjectID != "project-id" {
		t.Fatalf("expected source attribution to be persisted, got %+v", repo.created)
	}
}

func TestHandleCreateNormalizesLegacySourceAliases(t *testing.T) {
	c, repo := newTestConsumer()
	reply := decodeReply(t, c.handleCreate([]byte(`{
		"companyId":"11111111-2222-3333-4444-555555555555",
		"title":"T",
		"description":"D",
		"origin":"developer",
		"userId":"legacy-user",
		"sessionId":"legacy-session"
	}`)))

	if reply["sourceUserId"] != "legacy-user" || reply["sourceSessionId"] != "legacy-session" {
		t.Fatalf("expected normalized source fields in reply, got %v", reply)
	}
	if _, ok := reply["userId"]; ok {
		t.Fatalf("legacy userId must not be emitted: %v", reply)
	}
	if _, ok := reply["sessionId"]; ok {
		t.Fatalf("legacy sessionId must not be emitted: %v", reply)
	}
	if repo.created.SourceUserID == nil || *repo.created.SourceUserID != "legacy-user" ||
		repo.created.SourceSessionID == nil || *repo.created.SourceSessionID != "legacy-session" {
		t.Fatalf("expected normalized aliases to be persisted, got %+v", repo.created)
	}
}

func TestTicketCreatedEventIncludesSourceAttribution(t *testing.T) {
	origin := models.TicketOriginClient
	ticket := &models.Ticket{
		Origin:          &origin,
		SourceUserID:    stringPointer("source-user"),
		SourceSessionID: stringPointer("source-session"),
		SourceProjectID: stringPointer("source-project"),
	}

	event := (&Publisher{}).buildEvent("created", ticket, nil, nil)
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	decoded := decodeReply(t, payload)
	data, ok := decoded["data"].(map[string]any)
	if !ok {
		t.Fatalf("expected event data object, got %v", decoded)
	}
	if data["origin"] != "client" || data["sourceUserId"] != "source-user" ||
		data["sourceSessionId"] != "source-session" || data["sourceProjectId"] != "source-project" {
		t.Fatalf("expected persisted attribution on created event, got %v", data)
	}
}

func stringPointer(value string) *string { return &value }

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
	for _, field := range []string{"origin", "sourceUserId", "sourceSessionId", "sourceProjectId"} {
		if _, ok := reply[field]; ok {
			t.Fatalf("optional field %s must be omitted when unknown: %v", field, reply)
		}
	}
}
