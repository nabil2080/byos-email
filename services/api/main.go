package main

// Evidence: surviving route table (pre-corruption main.go HandleFunc block),
// ROADMAP_STATUS.md (route inventory across Step 3-8 slices), api.exe symbol
// table (main.main + handler symbols), frontend API clients
// (apps/control-plane/src/lib/api/*.ts). Rate-limit infra preserved verbatim
// from quarantined main.go.corrupt-backup (SHA-256 recorded in report).

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
)

var (
	rateMu      sync.Mutex
	rateBuckets = make(map[string]*rateBucket)
	redisClient *redis.Client
	rateCache   = &rateLimitCache{limits: make(map[string]map[string]map[string]int)}
)

func hexDecodeString(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("odd hex length")
	}
	out := make([]byte, 0, len(s)/2)
	for i := 0; i < len(s); i += 2 {
		var high, low byte
		if s[i] >= '0' && s[i] <= '9' {
			high = s[i] - '0'
		} else if s[i] >= 'a' && s[i] <= 'f' {
			high = s[i] - 'a' + 10
		} else if s[i] >= 'A' && s[i] <= 'F' {
			high = s[i] - 'A' + 10
		} else {
			return nil, fmt.Errorf("invalid hex character at %d", i)
		}
		if s[i+1] >= '0' && s[i+1] <= '9' {
			low = s[i+1] - '0'
		} else if s[i+1] >= 'a' && s[i+1] <= 'f' {
			low = s[i+1] - 'a' + 10
		} else if s[i+1] >= 'A' && s[i+1] <= 'F' {
			low = s[i+1] - 'A' + 10
		} else {
			return nil, fmt.Errorf("invalid hex character at %d+1", i)
		}
		out = append(out, high<<4|low)
	}
	return out, nil
}

var rateLuaScript = `
local n = #KEYS
local half = n
-- ARGV[1..half] = limits, ARGV[half+1..n*2] = ttls
for i=1, half do
  local cur = redis.call('GET', KEYS[i])
  if cur then
    if tonumber(cur) >= tonumber(ARGV[i]) then
      return {0, i}
    end
  end
end
local res = {1}
for i=1, half do
  local ttl = tonumber(ARGV[half+i])
  local newval = redis.call('INCR', KEYS[i])
  if newval == 1 then
    redis.call('EXPIRE', KEYS[i], ttl)
  end
  res[i+1] = newval
end
return res
`

type rateLimitCache struct {
	mu     sync.RWMutex
	limits map[string]map[string]map[string]int // plan -> scope -> window -> value
}

func (c *rateLimitCache) get(plan, scope, window string) int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if m1, ok := c.limits[plan]; ok {
		if m2, ok := m1[scope]; ok {
			if v, ok := m2[window]; ok {
				return v
			}
		}
	}
	// fallback to solo
	if m1, ok := c.limits["solo"]; ok {
		if m2, ok := m1[scope]; ok {
			if v, ok := m2[window]; ok {
				return v
			}
		}
	}
	// hard defaults
	defaults := map[string]int{"minute": 5, "hour": 50, "day": 200, "recipients": 100}
	if v, ok := defaults[window]; ok {
		return v
	}
	return 100
}

func initRedis() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = os.Getenv("REDIS_URL")
	}
	if addr == "" {
		addr = "redis:6379"
	}
	// support redis:// prefix
	if len(addr) > 8 && addr[:8] == "redis://" {
		addr = addr[8:]
	}
	redisClient = redis.NewClient(&redis.Options{Addr: addr})
}

func loadRateLimits() {
	dsn := getDatabaseDSN()
	if dsn == "" {
		log.Printf("rate cache load: database not configured")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Printf("rate cache load: db connect fail: %v", err)
		return
	}
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, `SELECT plan_name, scope, time_window, limit_value FROM rate_limits`)
	if err != nil {
		log.Printf("rate cache load: query fail: %v", err)
		return
	}
	defer rows.Close()
	tmp := make(map[string]map[string]map[string]int)
	for rows.Next() {
		var plan, scope, window string
		var val int
		if err := rows.Scan(&plan, &scope, &window, &val); err != nil {
			continue
		}
		if tmp[plan] == nil {
			tmp[plan] = make(map[string]map[string]int)
		}
		if tmp[plan][scope] == nil {
			tmp[plan][scope] = make(map[string]int)
		}
		tmp[plan][scope][window] = val
	}
	if len(tmp) > 0 {
		rateCache.mu.Lock()
		rateCache.limits = tmp
		rateCache.mu.Unlock()
		log.Printf("rate cache loaded %d plans", len(tmp))
	}
}

func startRateCacheRefresh() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			loadRateLimits()
		}
	}()
}

func checkAndIncrRate(ctx context.Context, mailboxID, orgID, mailboxPlan, orgPlan string) (bool, int, string) {
	if redisClient == nil {
		return false, 30, "rate limiter unavailable"
	}
	now := time.Now().Unix()
	minuteWindow := now / 60
	hourWindow := now / 3600
	dayWindow := now / 86400
	keys := []string{
		fmt.Sprintf("rate:mailbox:%s:minute:%d", mailboxID, minuteWindow),
		fmt.Sprintf("rate:mailbox:%s:hour:%d", mailboxID, hourWindow),
		fmt.Sprintf("rate:mailbox:%s:day:%d", mailboxID, dayWindow),
		fmt.Sprintf("rate:org:%s:minute:%d", orgID, minuteWindow),
		fmt.Sprintf("rate:org:%s:hour:%d", orgID, hourWindow),
		fmt.Sprintf("rate:org:%s:day:%d", orgID, dayWindow),
	}
	limits := []interface{}{
		rateCache.get(mailboxPlan, "mailbox", "minute"),
		rateCache.get(mailboxPlan, "mailbox", "hour"),
		rateCache.get(mailboxPlan, "mailbox", "day"),
		rateCache.get(orgPlan, "org", "minute"),
		rateCache.get(orgPlan, "org", "hour"),
		rateCache.get(orgPlan, "org", "day"),
	}
	ttls := []interface{}{70, 3610, 86410, 70, 3610, 86410}
	args := append(limits, ttls...)
	// Use Eval
	res, err := redisClient.Eval(ctx, rateLuaScript, keys, args...).Result()
	if err != nil {
		log.Printf("rate check redis error (fail closed): %v", err)
		return false, 30, "rate limiter unavailable"
	}
	arr, ok := res.([]interface{})
	if !ok || len(arr) == 0 {
		log.Printf("rate lua unexpected result %v", res)
		return false, 30, "rate limiter unavailable"
	}
	code, _ := arr[0].(int64)
	if code == 1 {
		return true, 0, ""
	}
	// failed at index
	idx, _ := arr[1].(int64)
	windowNames := []string{"mailbox:minute", "mailbox:hour", "mailbox:day", "org:minute", "org:hour", "org:day"}
	failed := ""
	if idx >= 1 && idx <= int64(len(windowNames)) {
		failed = windowNames[idx-1]
	}
	// compute retry_after as min reset
	var retry int
	if failed == "mailbox:minute" || failed == "org:minute" {
		retry = int(60 - (now % 60) + 1)
	} else if failed == "mailbox:hour" || failed == "org:hour" {
		retry = int(3600 - (now % 3600) + 1)
	} else {
		retry = int(86400 - (now % 86400) + 1)
	}
	if retry < 1 {
		retry = 60
	}
	log.Printf("rate limit exceeded mailbox %s org %s window %s", mailboxID, orgID, failed)
	return false, retry, failed
}

type rateBucket struct {
	count       int
	windowStart time.Time
}

func allowPerUser(userID string) bool {
	rateMu.Lock()
	defer rateMu.Unlock()
	now := time.Now()
	// cleanup old buckets (>5m idle) to prevent unbounded growth
	for k, v := range rateBuckets {
		if now.Sub(v.windowStart) > 5*time.Minute {
			delete(rateBuckets, k)
		}
	}
	b, ok := rateBuckets[userID]
	if !ok {
		rateBuckets[userID] = &rateBucket{count: 1, windowStart: now}
		return true
	}
	if now.Sub(b.windowStart) >= time.Minute {
		b.windowStart = now
		b.count = 1
		return true
	}
	if b.count >= 60 {
		return false
	}
	b.count++
	return true
}

type HealthStatus struct {
	Status    string            `json:"status"`
	Services  map[string]string `json:"services"`
	Timestamp time.Time         `json:"timestamp"`
}

type ServiceHealth struct {
	Name   string
	Status string
	Error  string
}

func main() {
	if err := ValidateStartupEnv(); err != nil {
		log.Fatalf("[FATAL] Configuration error: %v", err)
	}
	if err := ValidateStorageCapabilityStartup(); err != nil {
		log.Fatalf("[FATAL] Storage capability configuration error: %v", err)
	}

	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}
	initRedis()
	loadRateLimits()
	startRateCacheRefresh()
	startStorageHealthMonitor()
	startJanitor()

	// Verify the migration has been applied. If not, Path A scheduling 
	// will fail with confusing errors.
	func() {
		dsn, err := GetDatabaseURL()
		if err != nil {
			log.Fatalf("startup check db config error: %v", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		conn, err := pgx.Connect(ctx, dsn)
		if err != nil {
			log.Fatalf("startup check db connect fail: %v", err)
		}
		defer conn.Close(ctx)
		var hasIsPathA bool
		err = conn.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM information_schema.columns
				WHERE table_name='scheduled_messages' AND column_name='is_path_a'
			)
		`).Scan(&hasIsPathA)
		if err != nil || !hasIsPathA {
			log.Fatalf("scheduled_messages.is_path_a column missing; run migration 041")
		}
		log.Printf("startup check: scheduled_messages.is_path_a present")
	}()

	// Check for test pollution on startup and log warnings if detected
	RunStartupPollutionCheck()

	// Start the Path A scheduled delivery goroutine.
	// Uses a background context tied to the process lifetime.
	schedulerCtx, schedulerCancel := context.WithCancel(context.Background())
	_ = schedulerCancel // cancelled when process exits; not explicitly called here
	schedulerDSN, err := GetDatabaseURL()
	if err != nil {
		log.Fatalf("scheduler db config error: %v", err)
	}
	go startScheduledPathADelivery(schedulerCtx, schedulerDSN)

	// Startup reconciliation for calendar legacy migrations
	startupReconcileCtx, startupReconcileCancel := context.WithTimeout(context.Background(), 10*time.Second)
	_, _ = RunStartupMigrationReconciliation(startupReconcileCtx, schedulerDSN)
	startupReconcileCancel()

	// Start recurring calendar expiration worker (60-second bounded interval)
	StartCalendarExpirationWorker(schedulerCtx, schedulerDSN, 60*time.Second)

	http.HandleFunc("/health", withSecurityHeaders(withCORS(healthHandler)))
	http.HandleFunc("/metrics", withSecurityHeaders(metricsHandler))
	http.HandleFunc("/", withSecurityHeaders(rootHandler))
	http.HandleFunc("/v1/auth/register", withSecurityHeaders(withCORS(registerHandler)))
	http.HandleFunc("/v1/auth/login", withSecurityHeaders(withCORS(loginHandler)))
	http.HandleFunc("/v1/auth/recovery-enroll", withSecurityHeaders(withCORS(recoveryEnrollHandler)))
	http.HandleFunc("/v1/auth/recovery-challenge", withSecurityHeaders(withCORS(recoveryChallengeHandler)))
	http.HandleFunc("/v1/auth/recovery-verify", withSecurityHeaders(withCORS(recoveryVerifyHandler)))
	http.HandleFunc("/v1/auth/change-password", withSecurityHeaders(withCORS(changePasswordHandler)))
	http.HandleFunc("/v1/auth/me", withSecurityHeaders(withCORS(meHandler)))
	http.HandleFunc("/v1/auth/linked-accounts", withSecurityHeaders(withCORS(linkedAccountsHandler)))
	http.HandleFunc("/v1/auth/linked-accounts/", withSecurityHeaders(withCORS(linkedAccountsHandler)))
	http.HandleFunc("/v1/users/me/mailboxes", withSecurityHeaders(withCORS(userMailboxesHandler)))
	http.HandleFunc("/api/v1/users/me/mailboxes", withSecurityHeaders(withCORS(userMailboxesHandler)))
	http.HandleFunc("/v1/users/me/aliases", withSecurityHeaders(withCORS(aliasesHandler)))
	http.HandleFunc("/v1/users/me/aliases/", withSecurityHeaders(withCORS(aliasDetailHandler)))
	http.HandleFunc("/api/v1/users/me/aliases", withSecurityHeaders(withCORS(aliasesHandler)))
	http.HandleFunc("/api/v1/users/me/aliases/", withSecurityHeaders(withCORS(aliasDetailHandler)))
	http.HandleFunc("/v1/users/me/profile-photo", withSecurityHeaders(withCORS(profilePhotoHandler)))
	http.HandleFunc("/api/v1/users/me/profile-photo", withSecurityHeaders(withCORS(profilePhotoHandler)))
	http.HandleFunc("/v1/auth/logout", withSecurityHeaders(withCORS(logoutHandler)))
	http.HandleFunc("/v1/auth/invitations/verify", withSecurityHeaders(withCORS(invitationVerifyHandler)))
	http.HandleFunc("/v1/auth/invitations/claim", withSecurityHeaders(withCORS(invitationClaimHandler)))
	http.HandleFunc("/v1/auth/device-enroll", withSecurityHeaders(withCORS(deviceEnrollHandler)))
	http.HandleFunc("/v1/auth/device-revoke", withSecurityHeaders(withCORS(deviceRevokeHandler)))
	http.HandleFunc("/v1/auth/organization-members", withSecurityHeaders(withCORS(organizationMembersHandler)))
	http.HandleFunc("/v1/auth/change-member-role", withSecurityHeaders(withCORS(changeMemberRoleHandler)))
	http.HandleFunc("/v1/auth/terminate-user", withSecurityHeaders(withCORS(terminateUserHandler)))
	http.HandleFunc("/v1/outbound/pubkey", withSecurityHeaders(withCORS(outboundPubkeyHandler)))
	http.HandleFunc("/v1/outbound/prepare", withSecurityHeaders(withCORS(outboundPrepareHandler)))
	http.HandleFunc("/v1/outbound/send", withSecurityHeaders(withCORS(outboundSendHandler)))
	http.HandleFunc("/v1/outbound/schedule", withSecurityHeaders(withCORS(outboundScheduleHandler)))
	http.HandleFunc("/v1/outbound/scheduled/cancel", withSecurityHeaders(withCORS(outboundScheduledCancelHandler)))
	http.HandleFunc("/v1/outbound/schedule-path-a", withSecurityHeaders(withCORS(outboundSchedulePathAHandler)))
	http.HandleFunc("/v1/outbound/send-internal", withSecurityHeaders(withCORS(internalSendHandler)))
	http.HandleFunc("/v1/internal/scheduled/complete", scheduledCompleteHandler)
	http.HandleFunc("GET /v1/internal/outbound/{delivery_id}/attachments", internalOutboundAttachmentsHandler)
	http.HandleFunc("GET /v1/internal/outbound/{delivery_id}/attachments/{attachment_id}/blob", internalOutboundAttachmentBlobHandler)

	http.HandleFunc("/v1/bridge/authenticate", withSecurityHeaders(withCORS(bridgeAuthenticateHandler)))
	http.HandleFunc("/v1/bridge/messages", withSecurityHeaders(withCORS(bridgeMessagesHandler)))
	http.HandleFunc("/v1/bridge/message-body", withSecurityHeaders(withCORS(bridgeMessageBodyHandler)))
	http.HandleFunc("/v1/bridge/outbound/send", withSecurityHeaders(withCORS(bridgeOutboundSendHandler)))

	// Key Directory Service
	http.HandleFunc("GET /v1/keys/{email}", withSecurityHeaders(withCORS(keyLookupHandler)))
	http.HandleFunc("GET /v1/keys/{email}/history", withSecurityHeaders(withCORS(keyHistoryHandler)))
	http.HandleFunc("PUT /v1/keys/me", withSecurityHeaders(withCORS(keyPublishHandler)))

	http.HandleFunc("/v1/organizations/{org_id}/storage/connection", withSecurityHeaders(withCORS(storageConnectionHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/storage/connection/test", withSecurityHeaders(withCORS(storageConnectionTestHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/storage/google-drive/authorize", withSecurityHeaders(withCORS(googleDriveAuthorizeHandler)))
	http.HandleFunc("/v1/storage/google-drive/callback", withSecurityHeaders(withCORS(googleDriveCallbackHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/storage/migration/preflight", withSecurityHeaders(withCORS(storageMigrationPreflightHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/storage/migration/copy", withSecurityHeaders(withCORS(storageMigrationCopyHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/storage/migration/{migration_id}/retry", withSecurityHeaders(withCORS(storageMigrationRetryHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/storage/migration/{migration_id}", withSecurityHeaders(withCORS(storageMigrationStatusHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/storage/migration/{migration_id}/cutover", withSecurityHeaders(withCORS(storageMigrationCutoverHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/domains", withSecurityHeaders(withCORS(domainsHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/domains/{domain_id}/verify", withSecurityHeaders(withCORS(domainVerifyHandler)))
	http.HandleFunc("/v1/domains", withSecurityHeaders(withCORS(domainsHandler)))
	http.HandleFunc("/v1/domains/{domain_id}/verify", withSecurityHeaders(withCORS(domainVerifyHandler)))
	http.HandleFunc("/v1/organizations/{org_id}", withSecurityHeaders(withCORS(organizationGetHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/mailboxes", withSecurityHeaders(withCORS(mailboxesHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/mailboxes/{mailbox_id}", withSecurityHeaders(withCORS(mailboxItemHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/mailboxes/invite", withSecurityHeaders(withCORS(mailboxInviteHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/mailboxes/{mailbox_id}/impersonate", withSecurityHeaders(withCORS(mailboxImpersonateHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/mailboxes/{mailbox_id}/rotate-root", withSecurityHeaders(withCORS(rootRotationHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}", withSecurityHeaders(withCORS(mailboxGetHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages", withSecurityHeaders(withCORS(messagesHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/trash", withSecurityHeaders(withCORS(emptyTrashHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/{message_id}", withSecurityHeaders(withCORS(messageItemHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/{message_id}/body", withSecurityHeaders(withCORS(messageBodyHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/{message_id}/folder", withSecurityHeaders(withCORS(messageFolderHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/{message_id}/labels", withSecurityHeaders(withCORS(messageLabelsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/{message_id}/labels/{label_id}", withSecurityHeaders(withCORS(messageLabelsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/{message_id}/read", withSecurityHeaders(withCORS(messageReadHandler)))
	http.HandleFunc("PATCH /v1/mailboxes/{mailbox_id}/messages/{message_id}/star", withSecurityHeaders(withCORS(messageStarHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/{message_id}/snooze", withSecurityHeaders(withCORS(messageSnoozeHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/{message_id}/attachments", withSecurityHeaders(withCORS(messageAttachmentsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/{message_id}/attachments/{attachment_id}/chunks/{index}", withSecurityHeaders(withCORS(messageAttachmentChunkHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/messages/import", withSecurityHeaders(withCORS(messageImportHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/import-message", withSecurityHeaders(withCORS(importMessageHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/storage/store", withSecurityHeaders(withCORS(mailboxStorageStoreHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/storage/retrieve", withSecurityHeaders(withCORS(mailboxStorageRetrieveHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/storage/list", withSecurityHeaders(withCORS(mailboxStorageListHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/storage/delete", withSecurityHeaders(withCORS(mailboxStorageDeleteHandler)))
	http.HandleFunc("/v1/import/begin", withSecurityHeaders(withCORS(importBeginHandler)))
	http.HandleFunc("/v1/import/oauth/callback", withSecurityHeaders(importOAuthCallbackHandler))
	http.HandleFunc("/v1/import/refresh", withSecurityHeaders(withCORS(importTokenRefreshHandler)))
	http.HandleFunc("/v1/import/jobs", withSecurityHeaders(withCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			importJobCreateHandler(w, r)
		} else {
			importJobListHandler(w, r)
		}
	})))
	http.HandleFunc("/v1/import/complete", withSecurityHeaders(withCORS(importJobCompleteHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/threads", withSecurityHeaders(withCORS(threadsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/threads/{thread_id}", withSecurityHeaders(withCORS(threadDetailHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/aliases", withSecurityHeaders(withCORS(organizationAliasesHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/aliases", withSecurityHeaders(withCORS(mailboxAliasesHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/aliases/{alias_id}", withSecurityHeaders(withCORS(mailboxAliasItemHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/drafts", withSecurityHeaders(withCORS(draftsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/drafts/{draft_id}", withSecurityHeaders(withCORS(draftsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/contacts", withSecurityHeaders(withCORS(contactsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/contacts/import", withSecurityHeaders(withCORS(contactsImportHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/contacts/export", withSecurityHeaders(withCORS(contactsExportHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/contacts/{contact_id}", withSecurityHeaders(withCORS(contactsHandler)))
	http.HandleFunc("/v1/internal/mailboxes/{mailbox_id}/contacts/migration", internalContactMigrationHandler)
	http.HandleFunc("/v1/internal/mailboxes/{mailbox_id}/contacts/migration/{contact_id}", internalContactMigrationHandler)
	// Calendar subsystem
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendars", withSecurityHeaders(withCORS(calendarsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendars/{calendar_id}", withSecurityHeaders(withCORS(calendarsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendars/{calendar_id}/shares", withSecurityHeaders(withCORS(calendarSharesHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendars/{calendar_id}/shares/{share_id}", withSecurityHeaders(withCORS(calendarSharesHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendar-events", withSecurityHeaders(withCORS(calendarEventsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendar-events/{event_id}", withSecurityHeaders(withCORS(calendarEventsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendar-events/{event_id}/stage-migration", withSecurityHeaders(withCORS(calendarEventStageMigrationHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendar-events/{event_id}/migration-status", withSecurityHeaders(withCORS(calendarEventMigrationStatusHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendar-events/{event_id}/finalize-migration", withSecurityHeaders(withCORS(calendarEventFinalizeMigrationHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendar-events/{event_id}/rollback-migration", withSecurityHeaders(withCORS(calendarEventRollbackMigrationHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendar-events/{event_id}/exceptions", withSecurityHeaders(withCORS(calendarEventExceptionsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/calendar-events/{event_id}/exceptions/{exception_id}", withSecurityHeaders(withCORS(calendarEventExceptionsHandler)))
	http.HandleFunc("/v1/calendar/feed-proxy", withSecurityHeaders(withCORS(calendarFeedProxyHandler)))

	// CalDAV Synchronization Subsystem (RFC 4791, RFC 4918, RFC 6764, RFC 6578)
	http.HandleFunc("/.well-known/caldav", withSecurityHeaders(calDavWellKnownHandler))
	http.HandleFunc("/dav/principals", withSecurityHeaders(calDavPrincipalHandler))
	http.HandleFunc("/dav/principals/", withSecurityHeaders(calDavPrincipalHandler))
	http.HandleFunc("/dav/principals/{email}", withSecurityHeaders(calDavPrincipalHandler))
	http.HandleFunc("/dav/principals/{email}/", withSecurityHeaders(calDavPrincipalHandler))
	http.HandleFunc("/dav/calendars/{mailbox_id}", withSecurityHeaders(calDavHomeHandler))
	http.HandleFunc("/dav/calendars/{mailbox_id}/", withSecurityHeaders(calDavHomeHandler))
	http.HandleFunc("/dav/calendars/{mailbox_id}/{calendar_id}", withSecurityHeaders(calDavCollectionHandler))
	http.HandleFunc("/dav/calendars/{mailbox_id}/{calendar_id}/", withSecurityHeaders(calDavCollectionHandler))
	http.HandleFunc("/dav/calendars/{mailbox_id}/{calendar_id}/{resource_name}", withSecurityHeaders(calDavResourceHandler))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/folders", withSecurityHeaders(withCORS(mailboxFoldersHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/folders/{folder_id}", withSecurityHeaders(withCORS(mailboxFoldersHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/labels", withSecurityHeaders(withCORS(mailboxLabelsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/labels/{label_id}", withSecurityHeaders(withCORS(mailboxLabelsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/search", withSecurityHeaders(withCORS(searchTokensHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/bridge/credentials", withSecurityHeaders(withCORS(bridgeCredentialsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/bridge/credentials/{credential_id}", withSecurityHeaders(withCORS(bridgeCredentialsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/attachments", withSecurityHeaders(withCORS(attachmentsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/attachments/{attachment_id}", withSecurityHeaders(withCORS(attachmentsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/attachment-chunks", withSecurityHeaders(withCORS(uploadAttachmentChunkHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/attachments/chunks", withSecurityHeaders(withCORS(uploadAttachmentChunkHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/auto-reply", withSecurityHeaders(withCORS(autoReplyHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/settings", withSecurityHeaders(withCORS(mailboxSettingsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/events", withSecurityHeaders(withCORS(mailboxEventsHandler)))
	http.HandleFunc("/api/v1/mailboxes/{mailbox_id}/events", withSecurityHeaders(withCORS(mailboxEventsHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/scheduled", withSecurityHeaders(withCORS(mailboxScheduledListHandler)))
	http.HandleFunc("/api/v1/mailboxes/{mailbox_id}/scheduled", withSecurityHeaders(withCORS(mailboxScheduledListHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/scheduled/{id}/cancel", withSecurityHeaders(withCORS(mailboxScheduledCancelHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/scheduled/{id}/draft", withSecurityHeaders(withCORS(mailboxScheduledGetHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/scheduled/{id}", withSecurityHeaders(withCORS(mailboxScheduledItemHandler)))
	http.HandleFunc("/api/v1/mailboxes/{mailbox_id}/scheduled/{id}/cancel", withSecurityHeaders(withCORS(mailboxScheduledCancelHandler)))
	http.HandleFunc("/api/v1/mailboxes/{mailbox_id}/scheduled/{id}/draft", withSecurityHeaders(withCORS(mailboxScheduledGetHandler)))
	http.HandleFunc("/api/v1/mailboxes/{mailbox_id}/scheduled/{id}", withSecurityHeaders(withCORS(mailboxScheduledItemHandler)))
	http.HandleFunc("/v1/auth/sessions", withSecurityHeaders(withCORS(sessionsHandler)))
	http.HandleFunc("/v1/auth/sessions/revoke-others", withSecurityHeaders(withCORS(revokeOtherSessionsHandler)))
	http.HandleFunc("/v1/auth/verify-password", withSecurityHeaders(withCORS(verifyPasswordHandler)))
	// Two-Factor Authentication (2FA / TOTP)
	http.HandleFunc("/v1/auth/2fa/status", withSecurityHeaders(withCORS(twoFactorStatusHandler)))
	http.HandleFunc("/v1/auth/2fa/totp/setup", withSecurityHeaders(withCORS(totpSetupHandler)))
	http.HandleFunc("/v1/auth/2fa/totp/verify", withSecurityHeaders(withCORS(totpVerifyHandler)))
	http.HandleFunc("/v1/auth/2fa/totp/disable", withSecurityHeaders(withCORS(totpDisableHandler)))
	http.HandleFunc("/v1/auth/2fa/recovery-methods", withSecurityHeaders(withCORS(recoveryMethodsHandler)))
	http.HandleFunc("/v1/auth/2fa/verify-login", withSecurityHeaders(withCORS(login2FAVerifyHandler)))
	http.HandleFunc("/v1/auth/2fa/send-code", withSecurityHeaders(withCORS(login2FASendCodeHandler)))
	http.HandleFunc("/v1/auth/recovery-contacts/send-code", withSecurityHeaders(withCORS(recoveryContactSendCodeHandler)))
	http.HandleFunc("/v1/auth/recovery-contacts/confirm", withSecurityHeaders(withCORS(recoveryContactConfirmHandler)))

	http.HandleFunc("/v1/organizations/{org_id}/billing", withSecurityHeaders(withCORS(billingHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/billing/plan", withSecurityHeaders(withCORS(billingHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/seats", withSecurityHeaders(withCORS(organizationSeatsHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/capacity", withSecurityHeaders(withCORS(organizationCapacityHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/search", withSecurityHeaders(withCORS(organizationSearchHandler)))
	http.HandleFunc("/api/v1/organizations/{org_id}/search", withSecurityHeaders(withCORS(organizationSearchHandler)))

	// Post-Payment Onboarding Wizard
	http.HandleFunc("/v1/onboarding/state", withSecurityHeaders(withCORS(onboardingStateGetHandler)))
	http.HandleFunc("/v1/onboarding/state/verify", withSecurityHeaders(withCORS(onboardingStateVerifyHandler)))
	http.HandleFunc("/v1/onboarding/step/domain", withSecurityHeaders(withCORS(onboardingStepDomainHandler)))
	http.HandleFunc("/v1/onboarding/step/domain/verify", withSecurityHeaders(withCORS(onboardingStepDomainVerifyHandler)))
	http.HandleFunc("/v1/onboarding/step/storage", withSecurityHeaders(withCORS(onboardingStepStorageHandler)))
	http.HandleFunc("/v1/onboarding/step/storage/connect", withSecurityHeaders(withCORS(onboardingStepStorageConnectHandler)))
	http.HandleFunc("/v1/onboarding/step/mailboxes", withSecurityHeaders(withCORS(onboardingStepMailboxesHandler)))
	http.HandleFunc("/v1/onboarding/step/invite", withSecurityHeaders(withCORS(onboardingStepInviteHandler)))
	http.HandleFunc("/v1/onboarding/complete", withSecurityHeaders(withCORS(onboardingCompleteHandler)))
	http.HandleFunc("/v1/onboarding/skip", withSecurityHeaders(withCORS(onboardingSkipHandler)))

	// Product Tours State Persistence
	http.HandleFunc("/v1/tours/state", withSecurityHeaders(withCORS(tourStateHandler)))
	http.HandleFunc("/api/v1/tours/state", withSecurityHeaders(withCORS(tourStateHandler)))
	http.HandleFunc("/v1/tours/{tour_id}/complete", withSecurityHeaders(withCORS(tourCompleteHandler)))
	http.HandleFunc("/api/v1/tours/{tour_id}/complete", withSecurityHeaders(withCORS(tourCompleteHandler)))
	http.HandleFunc("/v1/tours/{tour_id}/skip", withSecurityHeaders(withCORS(tourSkipHandler)))
	http.HandleFunc("/api/v1/tours/{tour_id}/skip", withSecurityHeaders(withCORS(tourSkipHandler)))
	http.HandleFunc("/v1/tours/{tour_id}/reset", withSecurityHeaders(withCORS(tourResetHandler)))
	http.HandleFunc("/api/v1/tours/{tour_id}/reset", withSecurityHeaders(withCORS(tourResetHandler)))

	// Filters & Address Rules
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/filters", withSecurityHeaders(withCORS(mailboxFiltersHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/filters/{filter_id}", withSecurityHeaders(withCORS(mailboxFilterItemHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/address-rules", withSecurityHeaders(withCORS(mailboxAddressRulesHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/address-rules/{rule_id}", withSecurityHeaders(withCORS(mailboxAddressRuleItemHandler)))

	// Mail Rules
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/rules", withSecurityHeaders(withCORS(mailboxRulesHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/rules/{rule_id}", withSecurityHeaders(withCORS(mailboxRuleItemHandler)))

	// Email Open Tracking
	http.HandleFunc("/v1/track/{token}", withSecurityHeaders(withCORS(trackPixelHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/tracking", withSecurityHeaders(withCORS(mailboxTrackingHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/tracking/{token}", withSecurityHeaders(withCORS(mailboxTrackingItemHandler)))

	// WebAuthn / Passkeys (FIDO2 Biometrics & Hardware Keys)
	http.HandleFunc("/v1/auth/passkeys/register-options", withSecurityHeaders(withCORS(passkeyRegisterOptionsHandler)))
	http.HandleFunc("/v1/auth/passkeys/register", withSecurityHeaders(withCORS(passkeyRegisterHandler)))
	http.HandleFunc("/v1/auth/passkeys/login-options", withSecurityHeaders(withCORS(passkeyLoginOptionsHandler)))
	http.HandleFunc("/v1/auth/passkeys/login", withSecurityHeaders(withCORS(passkeyLoginHandler)))
	http.HandleFunc("/v1/auth/passkeys/step-up-options", withSecurityHeaders(withCORS(passkeyStepUpOptionsHandler)))
	http.HandleFunc("/v1/auth/passkeys/step-up-verify", withSecurityHeaders(withCORS(passkeyStepUpVerifyHandler)))
	http.HandleFunc("/v1/auth/passkeys", withSecurityHeaders(withCORS(passkeysListHandler)))
	http.HandleFunc("/v1/auth/passkeys/{id}", withSecurityHeaders(withCORS(passkeyItemHandler)))

	// Proton Two-Tier Identity Recovery & Historical Key Reactivation
	http.HandleFunc("/v1/auth/recovery/options", withSecurityHeaders(withCORS(recoveryFlowOptionsHandler)))
	http.HandleFunc("/v1/auth/recovery/request", withSecurityHeaders(withCORS(recoveryFlowRequestHandler)))
	http.HandleFunc("/v1/auth/recovery/reset-password", withSecurityHeaders(withCORS(recoveryFlowResetPasswordHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/reactivate-keys/prepare", withSecurityHeaders(withCORS(mailboxReactivateKeysPrepareHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/reactivate-keys/pending", withSecurityHeaders(withCORS(mailboxReactivateKeysPendingHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/reactivate-keys/finalize", withSecurityHeaders(withCORS(mailboxReactivateKeysFinalizeHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/reactivate-keys/rollback", withSecurityHeaders(withCORS(mailboxReactivateKeysRollbackHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/reactivate-keys/{migration_id}", withSecurityHeaders(withCORS(mailboxReactivateKeysPendingHandler)))
	http.HandleFunc("/v1/mailboxes/{mailbox_id}/reactivate-keys", withSecurityHeaders(withCORS(mailboxReactivateKeysHandler)))

	// Exceptional Employee Recovery with Organization Owner Approval
	http.HandleFunc("/v1/auth/recovery/request-exceptional", withSecurityHeaders(withCORS(exceptionalRecoveryRequestHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/exceptional-recovery", withSecurityHeaders(withCORS(exceptionalRecoveryListHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/exceptional-recovery/{id}/approve", withSecurityHeaders(withCORS(exceptionalRecoveryApproveHandler)))
	http.HandleFunc("/v1/organizations/{org_id}/exceptional-recovery/{id}/reject", withSecurityHeaders(withCORS(exceptionalRecoveryRejectHandler)))
	http.HandleFunc("/v1/auth/recovery/reset-with-approval", withSecurityHeaders(withCORS(exceptionalRecoveryResetHandler)))

	// Customer Support Platform (Help Desk & Ticketing)
	http.HandleFunc("/v1/support/tickets", withSecurityHeaders(withCORS(customerSupportTicketsHandler)))
	http.HandleFunc("/v1/support/tickets/", withSecurityHeaders(withCORS(customerSupportTicketRouter)))

	log.Printf("BYOS API service starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not found", http.StatusNotFound)
}
