package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"github.com/google/uuid"
)

// ContextKey defines a custom context key type for agent identity.
type ContextKey string

const (
	// AgentIdentityContextKey is the context key for authenticated agent identity.
	AgentIdentityContextKey ContextKey = "byos_agent_identity"
)

// AgentIdentity models the authenticated internal actor verified by server middleware.
type AgentIdentity struct {
	ActorID  string
	Email    string
	Role     string
	AuthType string // "mock", "cookie", "token"
}

// ContextWithAgentIdentity attaches an authenticated AgentIdentity to the context.
func ContextWithAgentIdentity(ctx context.Context, id AgentIdentity) context.Context {
	return context.WithValue(ctx, AgentIdentityContextKey, id)
}

// GetAgentIdentity retrieves the authenticated AgentIdentity from context.
func GetAgentIdentity(ctx context.Context) (AgentIdentity, bool) {
	id, ok := ctx.Value(AgentIdentityContextKey).(AgentIdentity)
	return id, ok
}

// IsDevModeEnabled checks if development mode is active.
func IsDevModeEnabled() bool {
	env := os.Getenv("BYOS_ENV")
	devMode := os.Getenv("BYOS_DEV_MODE")
	return (env == "development" || env == "") && (devMode == "true" || devMode == "1")
}

// RequireAdminCapability enforces fail-closed server-side RBAC on administrative endpoints.
// Capabilities:
//   - "read": platform_admin, admin, support_agent, senior_agent, agent, read_only_operator, support_read_only
//   - "support_ticket_write": platform_admin, admin, support_agent, senior_agent, agent
//   - "platform_admin_write": platform_admin, admin
func RequireAdminCapability(w http.ResponseWriter, r *http.Request, capability string) (AgentIdentity, bool) {
	identity, ok := GetAgentIdentity(r.Context())
	if !ok || strings.TrimSpace(identity.Role) == "" || strings.TrimSpace(identity.ActorID) == "" {
		http.Error(w, `{"error":"unauthorized: authenticated agent identity required"}`, http.StatusUnauthorized)
		return AgentIdentity{}, false
	}

	role := strings.ToLower(strings.TrimSpace(identity.Role))
	allowed := false
	switch capability {
	case "read":
		switch role {
		case "platform_admin", "admin", "support_agent", "senior_agent", "agent", "read_only_operator", "support_read_only":
			allowed = true
		}
	case "support_ticket_write":
		switch role {
		case "platform_admin", "admin", "support_agent", "senior_agent", "agent":
			allowed = true
		}
	case "platform_admin_write":
		switch role {
		case "platform_admin", "admin":
			allowed = true
		}
	default:
		allowed = false
	}

	if !allowed {
		http.Error(w, `{"error":"forbidden: insufficient administrative privileges"}`, http.StatusForbidden)
		return identity, false
	}
	return identity, true
}

// ResolveActorUUID deterministically maps an authenticated AgentIdentity to a UUID.
// Never uses uuid.New() or hardcoded human UUIDs.
func ResolveActorUUID(identity AgentIdentity) uuid.UUID {
	if parsed, err := uuid.Parse(strings.TrimSpace(identity.ActorID)); err == nil {
		return parsed
	}
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("byos-admin-actor:"+strings.TrimSpace(identity.ActorID)))
}

// ResolveActorDisplayName returns a truthful display label derived from AgentIdentity.
func ResolveActorDisplayName(identity AgentIdentity) string {
	if strings.TrimSpace(identity.Email) != "" {
		return identity.Email
	}
	if strings.TrimSpace(identity.ActorID) != "" {
		return identity.ActorID
	}
	return identity.Role
}

// EnrichAuditMetadata attaches server-verified actor attribution fields to audit metadata.
func EnrichAuditMetadata(identity AgentIdentity, extra map[string]any) []byte {
	m := make(map[string]any, len(extra)+5)
	for k, v := range extra {
		m[k] = v
	}
	m["actor_id"] = identity.ActorID
	m["actor_email"] = identity.Email
	m["actor_role"] = identity.Role
	m["auth_type"] = identity.AuthType
	m["actor"] = ResolveActorDisplayName(identity)
	b, _ := json.Marshal(m)
	return b
}
