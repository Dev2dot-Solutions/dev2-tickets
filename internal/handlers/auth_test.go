package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	companyA = "11111111-1111-1111-1111-111111111111"
	companyB = "22222222-2222-2222-2222-222222222222"
)

func requestWithContext(userID, companyID string, isAdmin bool) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/tickets", nil)
	ctx := context.WithValue(req.Context(), ContextUserID, userID)
	ctx = context.WithValue(ctx, ContextIsAdmin, isAdmin)
	if companyID != "" {
		ctx = context.WithValue(ctx, ContextCompanyID, companyID)
	}
	return req.WithContext(ctx)
}

func TestEnforceCompanyScope(t *testing.T) {
	cases := []struct {
		name      string
		userID    string
		claim     string
		isAdmin   bool
		requested string
		wantAllow bool
	}{
		{"api key caller (admin context)", "service:api-key", "", true, companyB, true},
		{"dev2-admins member", "user-1", companyA, true, companyB, true},
		{"same company", "user-2", companyA, false, companyA, true},
		{"cross company", "user-3", companyA, false, companyB, false},
		{"missing claim", "user-4", "", false, companyA, false},
		{"missing claim and requested", "user-5", "", false, "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := requestWithContext(tc.userID, tc.claim, tc.isAdmin)
			got := enforceCompanyScope(rec, req, tc.requested)
			if got != tc.wantAllow {
				t.Fatalf("enforceCompanyScope = %v, want %v", got, tc.wantAllow)
			}
			if !tc.wantAllow && rec.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403", rec.Code)
			}
		})
	}
}
