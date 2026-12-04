package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"admin-api/handlers"
	"github.com/google/uuid"
)

func TestC694_AdminAPIRBACMatrix(t *testing.T) {
	t.Setenv("BYOS_ENV", "development")
	t.Setenv("BYOS_DEV_MODE", "1")
	t.Setenv("ADMIN_AGENT_TOKEN", "prod-admin-tok")
	t.Setenv("SUPPORT_AGENT_TOKEN", "prod-support-tok")
	t.Setenv("READONLY_AGENT_TOKEN", "prod-readonly-tok")

	mux := http.NewServeMux()
	setupRoutes(mux)

	orgID := uuid.New().String()
	userID := uuid.New().String()
	ticketID := uuid.New().String()
	mailboxID := uuid.New().String()
	queueID := uuid.New().String()

	type routeCase struct {
		name           string
		method         string
		path           string
		body           string
		minAllowStatus int // for allowed roles (e.g. 200 or 503 when db==nil)
		allowReadOnly  bool
		allowSupport   bool
		allowAdmin     bool
	}

	routes := []routeCase{
		{"ListOrgs", http.MethodGet, "/admin/v1/organizations", "", 200, true, true, true},
		{"GetOrg", http.MethodGet, "/admin/v1/organizations/" + orgID, "", 503, true, true, true},
		{"GetCapacity", http.MethodGet, "/admin/v1/organizations/" + orgID + "/capacity", "", 503, true, true, true},
		{"GetAuditLogs", http.MethodGet, "/admin/v1/audit-logs", "", 200, true, true, true},
		{"ListTickets", http.MethodGet, "/admin/v1/tickets", "", 200, true, true, true},
		{"TicketStats", http.MethodGet, "/admin/v1/tickets/stats", "", 200, true, true, true},
		{"SupportStats", http.MethodGet, "/admin/v1/support/stats", "", 200, true, true, true},
		{"SupportAgents", http.MethodGet, "/admin/v1/support-agents", "", 200, true, true, true},
		{"MailboxHealth", http.MethodGet, "/admin/v1/mailboxes/" + mailboxID + "/health", "", 200, true, true, true},
		{"QueueOverview", http.MethodGet, "/admin/v1/queue/overview", "", 503, true, true, true},
		{"QueueOverviewAlias", http.MethodGet, "/v1/admin/queue/overview", "", 503, true, true, true},
		{"TicketReply", http.MethodPost, "/admin/v1/tickets/" + ticketID + "/messages", `{"body":"hello","visibility":"public"}`, 503, false, true, true},
		{"TicketUpdate", http.MethodPatch, "/admin/v1/tickets/" + ticketID, `{"status":"open"}`, 503, false, true, true},
		{"QueueMutate", http.MethodPost, "/admin/v1/queue/messages/" + queueID + "/reconcile", `{"action":"authorize_retry","reason":"retry"}`, 503, false, true, true},
		{"QueueMutateAlias", http.MethodPost, "/v1/admin/queue/messages/" + queueID + "/reconcile", `{"action":"authorize_retry","reason":"retry"}`, 503, false, true, true},
		{"SuspendOrg", http.MethodPost, "/admin/v1/organizations/" + orgID + "/suspend", `{"status":"suspended","reason":"test"}`, 503, false, false, true},
		{"UpdateSeats", http.MethodPost, "/admin/v1/organizations/" + orgID + "/seats", `{"seat_count":5,"reason":"test"}`, 503, false, false, true},
		{"UpdatePlan", http.MethodPost, "/admin/v1/organizations/" + orgID + "/plan", `{"plan":"pro","reason":"test"}`, 503, false, false, true},
		{"AdjustCapacity", http.MethodPost, "/admin/v1/organizations/" + orgID + "/capacity", `{"seat_count":5,"reason":"test"}`, 503, false, false, true},
		{"StateReset", http.MethodPost, "/admin/v1/organizations/" + orgID + "/state-reset", `{"reason":"test"}`, 503, false, false, true},
		{"CreateDomain", http.MethodPost, "/admin/v1/domains", `{"org_uuid":"` + orgID + `","domain_name":"example.test"}`, 503, false, false, true},
		{"SuspendCustomer", http.MethodPost, "/admin/v1/customers/" + userID + "/suspend", `{"status":"suspended","reason":"test"}`, 503, false, false, true},
		{"Intervention", http.MethodPost, "/admin/v1/interventions/execute", `{"action":"replay_queue","target_mailbox_uuid":"` + mailboxID + `","reason":"test"}`, 200, false, false, true},
	}

	callWithToken := func(token string, rc routeCase) int {
		var bodyReader *bytes.Reader
		if rc.body != "" {
			bodyReader = bytes.NewReader([]byte(rc.body))
		} else {
			bodyReader = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(rc.method, rc.path, bodyReader)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		// Spoofed headers must never elevate privileges
		req.Header.Set("X-Operator-Role", "platform_admin")
		req.Header.Set("X-Actor-Id", "11111111-2222-3333-4444-555555555501")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec.Code
	}

	for _, rc := range routes {
		// 1. Anonymous -> 401
		if code := callWithToken("", rc); code != http.StatusUnauthorized {
			t.Fatalf("%s anonymous expected 401, got %d", rc.name, code)
		}
		// 2. Ordinary user -> 403
		if code := callWithToken("mock-ordinary-user", rc); code != http.StatusForbidden {
			t.Fatalf("%s ordinary_user expected 403, got %d", rc.name, code)
		}
		// 3. Org admin -> 403
		if code := callWithToken("mock-org-admin", rc); code != http.StatusForbidden {
			t.Fatalf("%s org_admin expected 403, got %d", rc.name, code)
		}
		// 4. Read-only operator
		codeRO := callWithToken("mock-readonly-operator", rc)
		if rc.allowReadOnly && codeRO == http.StatusForbidden {
			t.Fatalf("%s read_only_operator unexpectedly got 403", rc.name)
		}
		if !rc.allowReadOnly && codeRO != http.StatusForbidden {
			t.Fatalf("%s read_only_operator expected 403, got %d", rc.name, codeRO)
		}
		// 5. Support agent
		codeSA := callWithToken("mock-support-agent", rc)
		if rc.allowSupport && codeSA == http.StatusForbidden {
			t.Fatalf("%s support_agent unexpectedly got 403", rc.name)
		}
		if !rc.allowSupport && codeSA != http.StatusForbidden {
			t.Fatalf("%s support_agent expected 403, got %d", rc.name, codeSA)
		}
		// 6. Platform admin -> must not get 401 or 403
		codePA := callWithToken("mock-admin", rc)
		if codePA == http.StatusUnauthorized || codePA == http.StatusForbidden {
			t.Fatalf("%s platform_admin unexpectedly got %d", rc.name, codePA)
		}
	}
}

func TestC694_TruthfulActorAttribution(t *testing.T) {
	id1 := handlers.AgentIdentity{ActorID: "support-agent-system", Email: "support@byos.local", Role: "support_agent", AuthType: "token"}
	id2 := handlers.AgentIdentity{ActorID: "platform-admin-system", Email: "admin@byos.local", Role: "platform_admin", AuthType: "token"}

	u1a := handlers.ResolveActorUUID(id1)
	u1b := handlers.ResolveActorUUID(id1)
	u2 := handlers.ResolveActorUUID(id2)

	if u1a != u1b {
		t.Fatalf("ResolveActorUUID must be deterministic for same ActorID")
	}
	if u1a == u2 {
		t.Fatalf("distinct actors must resolve to distinct UUIDs")
	}
	if u1a.String() == "11111111-2222-3333-4444-555555555501" {
		t.Fatalf("must never use hardcoded Sarah Chen UUID")
	}

	meta := string(handlers.EnrichAuditMetadata(id1, map[string]any{"reason": "audit_check"}))
	if strings.Contains(meta, "Sarah Chen") {
		t.Fatalf("metadata must never fabricate Sarah Chen")
	}
	if !strings.Contains(meta, `"actor_id":"support-agent-system"`) || !strings.Contains(meta, `"actor_role":"support_agent"`) {
		t.Fatalf("metadata missing truthful actor fields: %s", meta)
	}
}
