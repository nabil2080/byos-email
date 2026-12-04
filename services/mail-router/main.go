package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/mail"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/errgroup"
)

var ErrStorageDisconnected = errors.New("storage_disconnected")

type Config struct {
	DatabaseURL        string
	Port               string
	HealthPort         string
	CryptoWorkerURL    string
	CryptoInternalKey  string
	StorageWorkerURL   string
	StorageInternalKey string
}

// loadCryptoInternalKey reads the shared secret presented to crypto-worker
// as X-Internal-Key (C693-HIGH-01). Provisioned via CRYPTO_WORKER_INTERNAL_KEY
// or CRYPTO_WORKER_INTERNAL_KEY_FILE (default /run/secrets/crypto_worker_internal_key).
func loadCryptoInternalKey() string {
	if v := strings.TrimSpace(os.Getenv("CRYPTO_WORKER_INTERNAL_KEY")); v != "" {
		return v
	}
	path := strings.TrimSpace(os.Getenv("CRYPTO_WORKER_INTERNAL_KEY_FILE"))
	if path == "" {
		path = "/run/secrets/crypto_worker_internal_key"
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// loadStorageInternalKey reads the shared secret presented to storage-worker
// as X-Internal-Key (same convention as services/api). Provisioned via
// STORAGE_WORKER_INTERNAL_KEY or STORAGE_WORKER_INTERNAL_KEY_FILE
// (default /run/secrets/storage_worker_internal_key).
func loadStorageInternalKey() string {
	if v := strings.TrimSpace(os.Getenv("STORAGE_WORKER_INTERNAL_KEY")); v != "" {
		return v
	}
	path := strings.TrimSpace(os.Getenv("STORAGE_WORKER_INTERNAL_KEY_FILE"))
	if path == "" {
		path = "/run/secrets/storage_worker_internal_key"
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func loadMailRouterInternalKey() string {
	if v := strings.TrimSpace(os.Getenv("MAIL_ROUTER_INTERNAL_KEY")); v != "" {
		return v
	}
	path := strings.TrimSpace(os.Getenv("MAIL_ROUTER_INTERNAL_KEY_FILE"))
	if path == "" {
		path = "/run/secrets/mail_router_internal_key"
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func requireMailRouterInternalKey(w http.ResponseWriter, r *http.Request) bool {
	expected := loadMailRouterInternalKey()
	if expected == "" {
		http.Error(w, "mail-router internal auth not configured", http.StatusServiceUnavailable)
		return false
	}
	got := strings.TrimSpace(r.Header.Get("X-Internal-Key"))
	if got == "" || subtle.ConstantTimeCompare([]byte(got), []byte(expected)) != 1 {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	return true
}

type App struct {
	cfg         Config
	pool        *pgxpool.Pool
	httpClient  *http.Client
	redisClient *redis.Client
}

type InboundRequest struct {
	EnvelopeFrom  string   `json:"envelope_from"`
	Recipients    []string `json:"recipients"`
	RawMessageB64 string   `json:"raw_message_b64"`
}

type InboundResponse struct {
	Stored []StoredMessage `json:"stored"`
}

type StoredMessage struct {
	MessageID       string `json:"message_id"`
	MailboxID       string `json:"mailbox_id"`
	Recipient       string `json:"recipient"`
	MessageSeq      int64  `json:"message_seq"`
	StorageObjectID string `json:"storage_object_id"`
}

type mailboxRoute struct {
	MailboxID        string
	DomainID         string
	MailboxPK        []byte
	MailboxSKVersion int32
	ObjectPrefix     string
	MailboxXWingPK   []byte
}

type cryptoEncryptRequest struct {
	MailboxID             string `json:"mailbox_id"`
	MessageSeq            int64  `json:"message_seq"`
	MailboxPublicKey      string `json:"mailbox_public_key"`
	Plaintext             string `json:"plaintext"`
	StorageObjectID       string `json:"storage_object_id"`
	MailboxSKVersion      int32  `json:"mailbox_sk_version"`
	MailboxXWingPublicKey string `json:"mailbox_xwing_public_key,omitempty"`
}

type cryptoEncryptResponse struct {
	Ciphertext            string `json:"ciphertext"`
	ContentKeyHPKEWrapped string `json:"content_key_hpke_wrapped"`
	EncryptionIV          string `json:"encryption_iv"`
	BundleHash            string `json:"bundle_hash"`
	EncryptionVersion     int32  `json:"encryption_version"`
	AADVersion            int16  `json:"aad_version"`
	WrappedKeyAlgorithm   string `json:"wrapped_key_algorithm"`
}

type storageStoreRequest struct {
	ObjectKey string            `json:"object_key"`
	MailboxID string            `json:"mailbox_id"`
	Data      []byte            `json:"data"`
	Metadata  map[string]string `json:"metadata"`
}

type latestMessageResponse struct {
	ID                    string   `json:"id"`
	MailboxID             string   `json:"mailbox_id"`
	MessageSeq            int64    `json:"message_seq"`
	Sender                string   `json:"sender"`
	Recipients            []string `json:"recipients"`
	StorageObjectID       string   `json:"storage_object_id"`
	ContentKeyHPKEWrapped string   `json:"content_key_hpke_wrapped"`
	EncryptionIV          string   `json:"encryption_iv"`
	BundleHash            string   `json:"bundle_hash"`
	MailboxSKVersion      int32    `json:"mailbox_sk_version"`
	EncryptionVersion     int32    `json:"encryption_version"`
	AADVersion            int16    `json:"aad_version"`
	ReceivedAt            string   `json:"received_at"`
}

func main() {
	cfg := Config{
		DatabaseURL:        envOrDefault("DATABASE_URL", "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"),
		Port:               envOrDefault("MAIL_ROUTER_PORT", "8081"),
		HealthPort:         envOrDefault("MAIL_ROUTER_HEALTH_PORT", "8082"),
		CryptoWorkerURL:    strings.TrimRight(envOrDefault("CRYPTO_WORKER_URL", "http://localhost:8084"), "/"),
		CryptoInternalKey:  loadCryptoInternalKey(),
		StorageWorkerURL:   strings.TrimRight(envOrDefault("STORAGE_WORKER_URL", "http://localhost:8083"), "/"),
		StorageInternalKey: loadStorageInternalKey(),
	}
	if err := ValidateStorageCapabilityStartup(); err != nil {
		log.Fatalf("[FATAL] storage capability configuration error: %v", err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database pool: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("database ping: %v", err)
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = os.Getenv("REDIS_URL")
	}
	var rClient *redis.Client
	if redisAddr != "" {
		rClient = redis.NewClient(&redis.Options{Addr: redisAddr})
	}

	app := &App{
		cfg:         cfg,
		pool:        pool,
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		redisClient: rClient,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", app.healthHandler)
	mux.HandleFunc("/v1/inbound", app.inboundHandler)
	mux.HandleFunc("/v1/messages/latest", app.latestMessageHandler)
	mux.HandleFunc("/v1/recipients/verify", app.verifyRecipientHandler)

	// HealthPort is exposed separately (compose publishes only the main
	// port mapping; the health listener must actually exist for it).
	if cfg.HealthPort != "" && cfg.HealthPort != cfg.Port {
		healthMux := http.NewServeMux()
		healthMux.HandleFunc("/health", app.healthHandler)
		go func() {
			log.Printf("mail-router health on :%s", cfg.HealthPort)
			if err := http.ListenAndServe(":"+cfg.HealthPort, healthMux); err != nil {
				log.Printf("health listener failed: %v", err)
			}
		}()
	}

	log.Printf("mail-router listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}

func (a *App) healthHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if a.pool == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unhealthy", "error": "database pool not initialized"})
		return
	}
	if err := a.pool.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unhealthy", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy", "service": "mail-router"})
}

func (a *App) inboundHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !requireMailRouterInternalKey(w, r) {
		return
	}

	// Defect C6-04: Limit request body to 65MB to prevent unbounded memory exhaustion
	r.Body = http.MaxBytesReader(w, r.Body, 65<<20)

	var req InboundRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if len(req.Recipients) == 0 || strings.TrimSpace(req.RawMessageB64) == "" {
		http.Error(w, "recipients and raw_message_b64 are required", http.StatusBadRequest)
		return
	}
	if len(req.Recipients) > 50 {
		http.Error(w, "too many recipients (max 50)", http.StatusBadRequest)
		return
	}

	rawMessage, err := base64.StdEncoding.DecodeString(req.RawMessageB64)
	if err != nil {
		http.Error(w, "raw_message_b64 is invalid", http.StatusBadRequest)
		return
	}
	if len(rawMessage) > 40*1024*1024 {
		http.Error(w, "raw message exceeds 40MB limit", http.StatusRequestEntityTooLarge)
		return
	}

	// Compute delivery identity once for all recipients (V5.3 spec)
	deliveryIdentity := deliveryIdentity(req.EnvelopeFrom, req.Recipients, rawMessage)

	// Pre-compute normalized recipients for database storage
	normalizedRecipients := make([]string, len(req.Recipients))
	for i, r := range req.Recipients {
		normalizedRecipients[i] = normalizeAddress(r)
	}

	// Pre-lookup mailbox routes in a single batch query to eliminate N+1 DB roundtrips
	routesMap, _ := a.lookupMailboxRoutesBatch(r.Context(), req.Recipients)

	stored := make([]StoredMessage, len(req.Recipients))
	errs := make([]error, len(req.Recipients))
	var g errgroup.Group
	g.SetLimit(10)

	// Ensure we preserve the first error exactly as the sequential loop would have returned
	// but we don't abort immediately on the first error necessarily, errgroup handles that.
	for i, recipient := range req.Recipients {
		i, recipient := i, recipient
		var preRoute *mailboxRoute
		norm := normalizeAddress(recipient)
		if dom, lp, err := splitAddress(norm); err == nil {
			if strings.EqualFold(dom, "masked.byos.local") {
				preRoute = nil
			} else if r, ok := routesMap[strings.ToLower(lp)+"@"+strings.ToLower(dom)]; ok {
				preRoute = &r
			}
		}
		g.Go(func() error {
			result, err := a.processRecipient(r.Context(), req.EnvelopeFrom, recipient, rawMessage, deliveryIdentity, normalizedRecipients, preRoute)
			if err != nil {
				errs[i] = fmt.Errorf("process recipient %q: %w", recipient, err)
				return nil
			}
			stored[i] = result
			return nil
		})
	}

	_ = g.Wait()

	// Phase 3 (C6.1): Every recipient accepted by SMTP must receive a durable delivery outcome.
	// If ANY recipient in the batch experienced a failure, we must return an error status (502/503).
	// This prompts the sending MTA via inbound-bridge's SMTP 451 to retry delivery.
	// For recipients that already succeeded in this batch, their message was committed with delivery_identity;
	// subsequent retries by the sending MTA are safely deduplicated without duplicate storage.
	var successfulStored []StoredMessage
	var firstErr error
	for i, err := range errs {
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			log.Printf("[WARN] inbound recipient failed: %v", err)
		} else if stored[i].MessageID != "" {
			successfulStored = append(successfulStored, stored[i])
		}
	}

	if firstErr != nil {
		if errors.Is(firstErr, ErrStorageDisconnected) || strings.Contains(strings.ToLower(firstErr.Error()), "storage_disconnected") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"status": "error", "code": "storage_disconnected", "message": "Mailbox storage is currently unavailable. Please reconnect storage."})
			return
		}
		log.Printf("[inboundHandler] delivery failure for recipient(s): %v", firstErr)
		unwrapped := firstErr
		if unwrappedInner := errors.Unwrap(firstErr); unwrappedInner != nil {
			unwrapped = unwrappedInner
		}
		http.Error(w, unwrapped.Error(), http.StatusBadGateway)
		return
	}

	writeJSON(w, http.StatusAccepted, InboundResponse{Stored: successfulStored})
}

func isSupportRecipient(localPart, domain string) bool {
	lp := strings.ToLower(strings.TrimSpace(localPart))
	dom := strings.ToLower(strings.TrimSpace(domain))

	if strings.HasPrefix(lp, "reply+") || strings.HasPrefix(lp, "reply-") {
		return true
	}
	if lp == "support" {
		return true
	}
	if strings.Contains(dom, "support.") {
		return true
	}
	return false
}

func (a *App) forwardToSupportInbound(ctx context.Context, envelopeFrom, recipient string, rawMessage []byte) (StoredMessage, error) {
	apiBase := os.Getenv("BYOS_API_URL")
	if apiBase == "" {
		apiBase = "http://127.0.0.1:8080"
	}
	apiBase = strings.TrimRight(apiBase, "/")

	payload := map[string]string{
		"envelope_from":   envelopeFrom,
		"recipient":       recipient,
		"raw_message_b64": base64.StdEncoding.EncodeToString(rawMessage),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return StoredMessage{}, fmt.Errorf("marshal support payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, apiBase+"/v1/support/inbound-email", bytes.NewReader(body))
	if err != nil {
		return StoredMessage{}, fmt.Errorf("create support inbound request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[mail-router] support inbound forward failed: %v", err)
		return StoredMessage{}, fmt.Errorf("support inbound unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		log.Printf("[mail-router] support inbound rejected %d: %s", resp.StatusCode, string(respBody))
		return StoredMessage{}, fmt.Errorf("550 support inbound rejected: %s", string(respBody))
	}

	return StoredMessage{
		MessageID:       fmt.Sprintf("support-%s", uuid.New().String()),
		MailboxID:       "support-subsystem",
		Recipient:       normalizeAddress(recipient),
		MessageSeq:      1,
		StorageObjectID: "support-email",
	}, nil
}

func (a *App) processRecipient(ctx context.Context, envelopeFrom, recipient string, rawMessage []byte, deliveryIdentity [32]byte, normalizedRecipients []string, preRoute *mailboxRoute) (StoredMessage, error) {
	normalizedRecipient := normalizeAddress(recipient)
	domain, localPart, err := splitAddress(normalizedRecipient)
	if err != nil {
		return StoredMessage{}, err
	}

	// Bypass customer mailbox lookup for dedicated support recipients
	if isSupportRecipient(localPart, domain) {
		return a.forwardToSupportInbound(ctx, envelopeFrom, recipient, rawMessage)
	}

	tx, err := a.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return StoredMessage{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var route mailboxRoute
	var aliasID string
	var isAlias bool

	if strings.EqualFold(domain, "masked.byos.local") {
		fullAlias := strings.ToLower(localPart) + "@" + strings.ToLower(domain)
		var aliasMailboxID string
		var isEnabled bool
		err = tx.QueryRow(ctx, `
			SELECT id::text, mailbox_id::text, is_enabled
			FROM masked_aliases
			WHERE lower(alias_address) = lower($1)
		`, fullAlias).Scan(&aliasID, &aliasMailboxID, &isEnabled)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return StoredMessage{}, fmt.Errorf("550 unknown recipient")
			}
			return StoredMessage{}, fmt.Errorf("lookup alias: %w", err)
		}
		if !isEnabled {
			return StoredMessage{}, fmt.Errorf("550 alias disabled")
		}

		isAlias = true
		var targetLocalPart, targetDomainName string
		err = tx.QueryRow(ctx, `
			SELECT m.id::text, d.id::text, m.mailbox_pk, m.mailbox_sk_version, ms.object_prefix,
			       m.local_part, d.name
			FROM mailboxes m
			JOIN domains d ON d.id = m.domain_id
			JOIN mailbox_storage ms ON ms.mailbox_id = m.id
			WHERE m.id = $1
			  AND m.is_active = true
			  AND ms.status = 'active'
			LIMIT 1
		`, aliasMailboxID).Scan(
			&route.MailboxID, &route.DomainID, &route.MailboxPK, &route.MailboxSKVersion,
			&route.ObjectPrefix, &targetLocalPart, &targetDomainName,
		)
		if err != nil {
			return StoredMessage{}, fmt.Errorf("owning mailbox route not found for alias %s: %w", fullAlias, err)
		}
		if len(route.MailboxPK) != 32 {
			return StoredMessage{}, fmt.Errorf("mailbox public key for owning mailbox must be 32 bytes")
		}
		recipient = strings.ToLower(targetLocalPart) + "@" + strings.ToLower(targetDomainName)
	} else if preRoute != nil {
		route = *preRoute
	} else {
		var err error
		route, err = lookupMailboxRoute(ctx, tx, domain, localPart)
		if err != nil {
			return StoredMessage{}, err
		}
	}

	// Serialize processing for this mailbox/identity to prevent duplicate delivery race condition
	// Note: deliveryIdentity[:] is converted to hex string to safely pass into pgx as text for hashtext()
	_, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))", route.MailboxID, fmt.Sprintf("%x", deliveryIdentity[:]))
	if err != nil {
		return StoredMessage{}, fmt.Errorf("acquire duplicate detection lock: %w", err)
	}

	var messageID string
	var storageObjectID string
	// Check for duplicate delivery_identity before processing (V5.3 deduplication)
	err = tx.QueryRow(ctx, `
		SELECT id, storage_object_id
		FROM message_metadata
		WHERE mailbox_id = $1 AND delivery_identity = $2`,
		route.MailboxID, deliveryIdentity[:],
	).Scan(&messageID, &storageObjectID)
	if err == nil {
		// Duplicate delivery_identity found - return existing message without re-encrypting/storing
		log.Printf("duplicate delivery detected for mailbox=%s delivery_identity=%x", route.MailboxID, deliveryIdentity[:])
		return StoredMessage{MessageID: messageID, MailboxID: route.MailboxID, Recipient: normalizeAddress(recipient), MessageSeq: 0, StorageObjectID: storageObjectID}, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return StoredMessage{}, fmt.Errorf("check duplicate delivery: %w", err)
	}

	var messageSeq int64
	if err := tx.QueryRow(ctx, "SELECT nextval('mailbox_message_seq')").Scan(&messageSeq); err != nil {
		return StoredMessage{}, fmt.Errorf("allocate message sequence: %w", err)
	}

	objectPrefix := strings.Trim(strings.TrimSpace(route.ObjectPrefix), "/")
	if objectPrefix == "" {
		objectPrefix = fmt.Sprintf("mailboxes/%s", route.MailboxID)
	}
	storageObjectID = fmt.Sprintf("%s/%020d.eml.enc", objectPrefix, messageSeq)

	// Phase 2 (C6.1): Strip incoming Bcc headers from the stored raw MIME bytes
	// so that neither To/Cc recipients nor other BCC recipients ever have BCC disclosed in stored ciphertext.
	storedMime := stripBccHeader(rawMessage)

	cryptoResp, err := a.encryptMessage(ctx, route, messageSeq, storageObjectID, storedMime)
	if err != nil {
		return StoredMessage{}, err
	}

	ciphertext, err := base64.StdEncoding.DecodeString(cryptoResp.Ciphertext)
	if err != nil {
		return StoredMessage{}, fmt.Errorf("crypto returned invalid ciphertext: %w", err)
	}
	wrappedKey, err := base64.StdEncoding.DecodeString(cryptoResp.ContentKeyHPKEWrapped)
	if err != nil {
		return StoredMessage{}, fmt.Errorf("crypto returned invalid wrapped key: %w", err)
	}
	iv, err := base64.StdEncoding.DecodeString(cryptoResp.EncryptionIV)
	if err != nil {
		return StoredMessage{}, fmt.Errorf("crypto returned invalid iv: %w", err)
	}
	bundleHash, err := base64.StdEncoding.DecodeString(cryptoResp.BundleHash)
	if err != nil {
		return StoredMessage{}, fmt.Errorf("crypto returned invalid bundle hash: %w", err)
	}

	if err := a.storeCiphertext(ctx, storageObjectID, ciphertext, route.MailboxID, messageSeq); err != nil {
		return StoredMessage{}, err
	}

	wrappedKeyAlg := cryptoResp.WrappedKeyAlgorithm
	if wrappedKeyAlg == "" {
		wrappedKeyAlg = "HPKE-X25519-AES256GCM-v1"
	}

	var msgID, inReplyTo, references string
	var hasAttachments bool
	var attachmentCount int
	if parsedMsg, parseErr := mail.ReadMessage(bytes.NewReader(rawMessage)); parseErr == nil && parsedMsg != nil {
		msgID = normalizeMsgID(parsedMsg.Header.Get("Message-ID"))
		inReplyTo = normalizeMsgID(parsedMsg.Header.Get("In-Reply-To"))
		references = parsedMsg.Header.Get("References")
		ct := strings.ToLower(parsedMsg.Header.Get("Content-Type"))
		if strings.Contains(ct, "multipart/mixed") || strings.Contains(ct, "multipart/related") {
			hasAttachments = true
			attachmentCount = 1
		}
	}

	threadID, err := ComputeThreadID(ctx, tx, route.MailboxID, inReplyTo, references)
	if err != nil {
		log.Printf("[WARN] compute thread_id failed for mailbox=%s: %v", route.MailboxID, err)
		threadID = ""
	}

	sizeBytes := int64(len(storedMime))
	folder := "inbox"
	isRead := false

	folderOverride, labelIDs, markRead, deleteMessage, categoryOverride, ruleErr := EvaluateRules(
		ctx, tx, route.MailboxID, normalizeAddress(envelopeFrom), []string{recipient}, sizeBytes, hasAttachments,
	)
	if ruleErr != nil {
		log.Printf("[WARN] evaluate rules failed for mailbox=%s: %v", route.MailboxID, ruleErr)
	} else {
		if deleteMessage {
			folder = "trash"
		} else if folderOverride != "" {
			folder = folderOverride
		}
		if markRead {
			isRead = true
		}
	}

	// Defect C6-02: Compute visible recipients specifically for this mailbox to preserve BCC privacy
	mailboxRecipients := extractVisibleRecipients(rawMessage, recipient)
	if len(mailboxRecipients) == 0 {
		mailboxRecipients = []string{normalizedRecipient}
	}

	// No duplicate - insert new message
	err = tx.QueryRow(ctx, `
		INSERT INTO message_metadata (
			mailbox_id, domain_id, message_seq, direction, delivery_identity, sender, recipients,
			storage_object_id, content_key_hpke_wrapped, wrapped_key_algorithm, mailbox_sk_version, encryption_version,
			encryption_iv, aad_version, bundle_hash, status,
			message_id, in_reply_to, thread_id,
			folder, is_read, size_bytes, has_attachments, attachment_count,
			category_override
		) VALUES (
			$1, $2, $3, 'received', $4, $5, $6,
			$7, $8, $9, $10, $11,
			$12, $13, $14, 'received',
			NULLIF($15, ''), NULLIF($16, ''), COALESCE(NULLIF($17, '')::uuid, gen_random_uuid()),
			$18, $19, $20, $21, $22,
			NULLIF($23, '')
		)
		RETURNING id`,
		route.MailboxID, route.DomainID, messageSeq, deliveryIdentity[:], normalizeAddress(envelopeFrom), mailboxRecipients,
		storageObjectID, wrappedKey, wrappedKeyAlg, route.MailboxSKVersion, cryptoResp.EncryptionVersion, iv, cryptoResp.AADVersion, bundleHash,
		msgID, inReplyTo, threadID,
		folder, isRead, sizeBytes, hasAttachments, attachmentCount,
		categoryOverride,
	).Scan(&messageID)
	if err != nil {
		return StoredMessage{}, fmt.Errorf("insert message metadata: %w", err)
	}

	if isAlias && aliasID != "" {
		_, aErr := tx.Exec(ctx, `
			INSERT INTO masked_alias_reply_map (alias_id, message_id, original_sender)
			VALUES ($1, $2, $3)
			ON CONFLICT (message_id) DO NOTHING
		`, aliasID, messageID, normalizeAddress(envelopeFrom))
		if aErr != nil {
			return StoredMessage{}, fmt.Errorf("insert alias reply map: %w", aErr)
		}
	}

	for _, labelID := range labelIDs {
		_, lErr := tx.Exec(ctx, `INSERT INTO message_labels (message_id, label_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, messageID, labelID)
		if lErr != nil {
			log.Printf("[WARN] failed to apply rule label %s to message %s: %v", labelID, messageID, lErr)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return StoredMessage{}, fmt.Errorf("commit metadata: %w", err)
	}

	if a.redisClient != nil {
		delta := 1
		if isRead {
			delta = 0
		}
		evData, _ := json.Marshal(map[string]interface{}{
			"type":        "message.created",
			"mailboxId":   route.MailboxID,
			"folder":      folder,
			"messageId":   messageID,
			"unreadDelta": delta,
		})
		_ = a.redisClient.Publish(ctx, fmt.Sprintf("mailbox:%s:events", route.MailboxID), evData).Err()
	}

	// Section 4 & 30: evaluate auto-reply rules in background
	go a.evaluateAutoReply(context.Background(), route, normalizeAddress(envelopeFrom), rawMessage)

	log.Printf("stored inbound message id=%s mailbox=%s seq=%d object=%s", messageID, route.MailboxID, messageSeq, storageObjectID)
	return StoredMessage{MessageID: messageID, MailboxID: route.MailboxID, Recipient: normalizeAddress(recipient), MessageSeq: messageSeq, StorageObjectID: storageObjectID}, nil
}

func (a *App) storeCiphertext(ctx context.Context, objectKey string, ciphertext []byte, mailboxID string, messageSeq int64) error {
	payload := storageStoreRequest{
		ObjectKey: objectKey,
		MailboxID: mailboxID,
		Data:      ciphertext,
		Metadata: map[string]string{
			"mailbox_id":   mailboxID,
			"message_seq":  fmt.Sprintf("%d", messageSeq),
			"content_type": "application/octet-stream",
		},
	}
	headers := map[string]string{
		"X-Internal-Key": a.cfg.StorageInternalKey,
	}
	capTok, capErr := mintMailRouterStorageCapability(mailboxID, "mailboxes/"+mailboxID+"/")
	if capErr != nil {
		if isStorageCapabilityRequired() {
			return fmt.Errorf("mint storage capability: %w", capErr)
		}
	} else if capTok != "" {
		headers["X-Storage-Capability"] = capTok
	}
	var resp map[string]string
	if err := postJSON(ctx, a.httpClient, a.cfg.StorageWorkerURL+"/api/store", payload, &resp, headers); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "storage_disconnected") {
			return ErrStorageDisconnected
		}
		return fmt.Errorf("storage-worker store: %w", err)
	}
	return nil
}

func (a *App) encryptMessage(ctx context.Context, route mailboxRoute, messageSeq int64, storageObjectID string, rawMessage []byte) (cryptoEncryptResponse, error) {
	payload := cryptoEncryptRequest{
		MailboxID:        route.MailboxID,
		MessageSeq:       messageSeq,
		MailboxPublicKey: base64.StdEncoding.EncodeToString(route.MailboxPK),
		Plaintext:        base64.StdEncoding.EncodeToString(rawMessage),
		StorageObjectID:  storageObjectID,
		MailboxSKVersion: route.MailboxSKVersion,
	}
	if len(route.MailboxXWingPK) > 0 {
		payload.MailboxXWingPublicKey = base64.StdEncoding.EncodeToString(route.MailboxXWingPK)
	}
	var resp cryptoEncryptResponse
	var cryptoHeaders map[string]string
	if a.cfg.CryptoInternalKey != "" {
		cryptoHeaders = map[string]string{"X-Internal-Key": a.cfg.CryptoInternalKey}
	}
	if err := postJSON(ctx, a.httpClient, a.cfg.CryptoWorkerURL+"/v1/encrypt", payload, &resp, cryptoHeaders); err != nil {
		return cryptoEncryptResponse{}, fmt.Errorf("crypto-worker encrypt: %w", err)
	}
	if resp.Ciphertext == "" || resp.ContentKeyHPKEWrapped == "" || resp.EncryptionIV == "" || resp.BundleHash == "" {
		return cryptoEncryptResponse{}, fmt.Errorf("crypto-worker returned incomplete bundle")
	}
	return resp, nil
}

func (a *App) latestMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !requireMailRouterInternalKey(w, r) {
		return
	}
	recipient := normalizeAddress(r.URL.Query().Get("recipient"))
	domain, localPart, err := splitAddress(recipient)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var msg latestMessageResponse
	var wrappedKey, iv, bundleHash []byte
	var receivedAt time.Time
	err = a.pool.QueryRow(ctx, `
		SELECT mm.id::text, mm.mailbox_id::text, mm.message_seq, mm.sender, mm.recipients, mm.storage_object_id,
		       mm.content_key_hpke_wrapped, mm.encryption_iv, mm.bundle_hash, mm.mailbox_sk_version,
		       mm.encryption_version, mm.aad_version, mm.received_at
		FROM message_metadata mm
		JOIN mailboxes m ON m.id = mm.mailbox_id
		JOIN domains d ON d.id = m.domain_id
		WHERE lower(d.name) = lower($1) AND lower(m.local_part) = lower($2)
		ORDER BY mm.received_at DESC
		LIMIT 1`, domain, localPart,
	).Scan(&msg.ID, &msg.MailboxID, &msg.MessageSeq, &msg.Sender, &msg.Recipients, &msg.StorageObjectID,
		&wrappedKey, &iv, &bundleHash, &msg.MailboxSKVersion, &msg.EncryptionVersion, &msg.AADVersion, &receivedAt)
	if err != nil {
		http.Error(w, fmt.Sprintf("latest message not found: %v", err), http.StatusNotFound)
		return
	}
	msg.ContentKeyHPKEWrapped = base64.StdEncoding.EncodeToString(wrappedKey)
	msg.EncryptionIV = base64.StdEncoding.EncodeToString(iv)
	msg.BundleHash = base64.StdEncoding.EncodeToString(bundleHash)
	msg.ReceivedAt = receivedAt.UTC().Format(time.RFC3339Nano)
	writeJSON(w, http.StatusOK, msg)
}

func postJSON(ctx context.Context, client *http.Client, url string, payload any, target any, headers map[string]string) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		if strings.TrimSpace(v) != "" {
			req.Header.Set(k, v)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}
	if target != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, target); err != nil {
			return err
		}
	}
	return nil
}

func deliveryIdentity(envelopeFrom string, recipients []string, rawMessage []byte) [32]byte {
	// Parse the raw message to extract headers
	msg, err := mail.ReadMessage(bytes.NewReader(rawMessage))
	if err != nil {
		// If we can't parse, fall back to the old behavior (without Message-ID)
		return deliveryIdentityFallback(envelopeFrom, recipients, rawMessage)
	}

	// Extract and normalize Message-ID
	messageID := msg.Header.Get("Message-ID")
	normalizedMessageID := normalizeMessageID(messageID)

	// Normalize sender
	normalizedSender := strings.ToLower(strings.TrimSpace(envelopeFrom))

	// Normalize and sort recipients
	normalizedRecipients := make([]string, len(recipients))
	for i, r := range recipients {
		normalizedRecipients[i] = strings.ToLower(strings.TrimSpace(r))
	}
	sort.Strings(normalizedRecipients)
	normalizedSortedRecipients := strings.Join(normalizedRecipients, "")

	h := sha256.New()

	if normalizedMessageID != "" {
		// Case 1: Message-ID present
		// SHA-256(normalized(Message-ID) || normalized(sender) || normalized(sorted_recipients))
		h.Write([]byte(normalizedMessageID))
		h.Write([]byte{0})
		h.Write([]byte(normalizedSender))
		h.Write([]byte{0})
		h.Write([]byte(normalizedSortedRecipients))
	} else {
		// Case 2: Message-ID absent
		// SHA-256(normalized(sender) || normalized(sorted_recipients) || canonical_envelope || canonical_RFC5322)
		// For canonical envelope, we use the SMTP envelope info
		// For canonical RFC5322, we use the raw message bytes
		canonicalEnvelope := envelopeFrom + "\x00" + strings.Join(recipients, "\x00")

		h.Write([]byte(normalizedSender))
		h.Write([]byte{0})
		h.Write([]byte(normalizedSortedRecipients))
		h.Write([]byte{0})
		h.Write([]byte(canonicalEnvelope))
		h.Write([]byte{0})
		h.Write(rawMessage)
	}

	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// normalizeMessageID normalizes a Message-ID header per RFC 5322
func normalizeMessageID(messageID string) string {
	if messageID == "" {
		return ""
	}
	// Remove angle brackets and trim whitespace
	messageID = strings.TrimSpace(messageID)
	messageID = strings.Trim(messageID, "<>")
	return strings.ToLower(strings.TrimSpace(messageID))
}

// deliveryIdentityFallback is the old behavior for compatibility/fallback
func deliveryIdentityFallback(envelopeFrom string, recipients []string, rawMessage []byte) [32]byte {
	h := sha256.New()
	h.Write([]byte(strings.ToLower(strings.TrimSpace(envelopeFrom))))
	h.Write([]byte{0})

	normalizedRecipients := make([]string, len(recipients))
	for i, r := range recipients {
		normalizedRecipients[i] = strings.ToLower(strings.TrimSpace(r))
	}
	sort.Strings(normalizedRecipients)
	normalizedSortedRecipients := strings.Join(normalizedRecipients, "")

	h.Write([]byte(normalizedSortedRecipients))
	h.Write([]byte{0})
	h.Write(rawMessage)

	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

func splitAddress(addr string) (string, string, error) {
	addr = normalizeAddress(addr)
	parts := strings.Split(addr, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid email address %q", addr)
	}
	return parts[1], parts[0], nil
}

func normalizeAddress(addr string) string {
	addr = strings.TrimSpace(addr)
	if parsed, err := mail.ParseAddress(addr); err == nil {
		addr = parsed.Address
	}
	addr = strings.Trim(addr, "<>")
	return strings.ToLower(strings.TrimSpace(addr))
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func lookupMailboxRoute(ctx context.Context, tx pgx.Tx, domain, localPart string) (mailboxRoute, error) {
	var route mailboxRoute
	err := tx.QueryRow(ctx, `
		SELECT m.id::text, d.id::text, m.mailbox_pk, m.mailbox_sk_version, ms.object_prefix, m.mailbox_xwing_pk
		FROM mailboxes m
		JOIN domains d ON d.id = m.domain_id
		JOIN mailbox_storage ms ON ms.mailbox_id = m.id
		WHERE lower(d.name) = lower($1)
		  AND lower(m.local_part) = lower($2)
		  AND m.is_active = true
		  AND ms.status = 'active'
		LIMIT 1`, domain, localPart,
	).Scan(&route.MailboxID, &route.DomainID, &route.MailboxPK, &route.MailboxSKVersion, &route.ObjectPrefix, &route.MailboxXWingPK)
	if err == nil {
		if len(route.MailboxPK) != 32 {
			return mailboxRoute{}, fmt.Errorf("mailbox public key for %s@%s must be 32 bytes", localPart, domain)
		}
		return route, nil
	}
	// If not found, check if it is due to disconnected or error storage (explicit 503 for MTA retry)
	var scStatus string
	err2 := tx.QueryRow(ctx, `
		SELECT sc.status
		FROM mailboxes m
		JOIN domains d ON d.id = m.domain_id
		JOIN mailbox_storage ms ON ms.mailbox_id = m.id
		JOIN storage_connections sc ON sc.id = ms.storage_connection_id
		WHERE lower(d.name) = lower($1)
		  AND lower(m.local_part) = lower($2)
		  LIMIT 1`, domain, localPart).Scan(&scStatus)
	if err2 == nil && (scStatus == "deleted" || scStatus == "error") {
		return mailboxRoute{}, ErrStorageDisconnected
	}
	return mailboxRoute{}, fmt.Errorf("mailbox route not found for %s@%s: %w", localPart, domain, err)
}

func (a *App) lookupMailboxRoutesBatch(ctx context.Context, recipients []string) (map[string]mailboxRoute, error) {
	routes := make(map[string]mailboxRoute, len(recipients))
	if len(recipients) == 0 {
		return routes, nil
	}

	domains := make([]string, 0, len(recipients))
	localParts := make([]string, 0, len(recipients))
	for _, r := range recipients {
		norm := normalizeAddress(r)
		dom, lp, err := splitAddress(norm)
		if err != nil {
			continue
		}
		domains = append(domains, strings.ToLower(dom))
		localParts = append(localParts, strings.ToLower(lp))
	}
	if len(domains) == 0 {
		return routes, nil
	}

	rows, err := a.pool.Query(ctx, `
		SELECT lower(d.name), lower(m.local_part), m.id::text, d.id::text, m.mailbox_pk, m.mailbox_sk_version, ms.object_prefix, m.mailbox_xwing_pk
		FROM unnest($1::text[], $2::text[]) AS r(domain, local_part)
		JOIN domains d ON lower(d.name) = r.domain
		JOIN mailboxes m ON m.domain_id = d.id AND lower(m.local_part) = r.local_part
		JOIN mailbox_storage ms ON ms.mailbox_id = m.id
		WHERE m.is_active = true
		  AND ms.status = 'active'`,
		domains, localParts,
	)
	if err != nil {
		return nil, fmt.Errorf("batch lookup mailbox routes: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var dom, lp string
		var route mailboxRoute
		if err := rows.Scan(&dom, &lp, &route.MailboxID, &route.DomainID, &route.MailboxPK, &route.MailboxSKVersion, &route.ObjectPrefix, &route.MailboxXWingPK); err != nil {
			return nil, fmt.Errorf("scan mailbox route: %w", err)
		}
		if len(route.MailboxPK) == 32 {
			routes[lp+"@"+dom] = route
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return routes, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (a *App) evaluateAutoReply(ctx context.Context, route mailboxRoute, sender string, rawMessage []byte) {
	if sender == "" || sender == "<>" {
		return
	}
	lowerSender := strings.ToLower(sender)
	if strings.HasPrefix(lowerSender, "mailer-daemon") || strings.HasPrefix(lowerSender, "postmaster") ||
		strings.Contains(lowerSender, "no-reply") || strings.Contains(lowerSender, "noreply") {
		return
	}

	// Parse headers to inspect RFC 3834 loop suppression headers
	msg, err := mail.ReadMessage(bytes.NewReader(rawMessage))
	if err != nil {
		return
	}
	autoSubmitted := strings.ToLower(msg.Header.Get("Auto-Submitted"))
	if autoSubmitted != "" && autoSubmitted != "no" {
		return // Loop prevention: already an auto-submitted message
	}
	precedence := strings.ToLower(msg.Header.Get("Precedence"))
	if precedence == "bulk" || precedence == "list" || precedence == "junk" || precedence == "auto_reply" {
		return
	}

	// Query active auto-reply rule
	var ruleID string
	var subjectTpl, bodyTpl string
	var replyAll bool
	var allowed, blocked []string
	err = a.pool.QueryRow(ctx, `
		SELECT id::text, subject_template, body_template, reply_all, 
		       COALESCE(allowed_senders, '{}'), COALESCE(blocked_senders, '{}')
		FROM auto_reply_rules
		WHERE mailbox_id = $1 
		  AND is_active = true
		  AND (start_time IS NULL OR start_time <= now())
		  AND (end_time IS NULL OR end_time >= now())
	`, route.MailboxID).Scan(&ruleID, &subjectTpl, &bodyTpl, &replyAll, &allowed, &blocked)
	if err != nil {
		return // No active rule configured
	}

	// Check blocked list
	for _, b := range blocked {
		if strings.EqualFold(strings.TrimSpace(b), sender) {
			return
		}
	}

	// Check allowed list if specified
	if len(allowed) > 0 {
		matched := false
		for _, al := range allowed {
			if strings.EqualFold(strings.TrimSpace(al), sender) {
				matched = true
				break
			}
		}
		if !matched {
			return
		}
	}

	// RFC 3834 Rate Limiting: 1 auto-reply per sender per mailbox in 24 hours
	var alreadySent bool
	_ = a.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM delivery_log
			WHERE mailbox_id = $1 
			  AND recipient = $2 
			  AND direction = 'outbound' 
			  AND status = 'auto_replied' 
			  AND created_at > now() - interval '24 hours'
		)
	`, route.MailboxID, sender).Scan(&alreadySent)
	if alreadySent {
		log.Printf("auto-reply suppressed for mailbox=%s to=%s (already sent in last 24h)", route.MailboxID, sender)
		return
	}

	origSubject := msg.Header.Get("Subject")
	replySubject := subjectTpl
	if strings.Contains(replySubject, "{subject}") {
		replySubject = strings.ReplaceAll(replySubject, "{subject}", origSubject)
	} else if replySubject == "" {
		replySubject = "Re: " + origSubject
	}

	// Log auto-reply execution in delivery_log
	_, err = a.pool.Exec(ctx, `
		INSERT INTO delivery_log (
			delivery_id, direction, mailbox_id, domain_id, sender, recipient, status, smtp_code, smtp_message
		) VALUES (gen_random_uuid(), 'outbound', $1, $2, 'auto-reply', $3, 'auto_replied', 250, $4)
	`, route.MailboxID, route.DomainID, sender, "Auto-reply generated: "+replySubject)
	if err != nil {
		log.Printf("failed to log auto-reply delivery: %v", err)
		return
	}

	log.Printf("auto-reply triggered for mailbox=%s to=%s rule=%s", route.MailboxID, sender, ruleID)
}

// extractVisibleRecipients parses the visible RFC 5322 "To" and "Cc" headers
// from rawMessage to ensure BCC privacy (Defect C6-02).
// Inbound envelope recipients who were BCC'd must never be exposed in other
// recipients' metadata or reading panes.
func extractVisibleRecipients(rawMessage []byte, currentRecipient string) []string {
	normCurrent := normalizeAddress(currentRecipient)
	parsedMsg, err := mail.ReadMessage(bytes.NewReader(rawMessage))
	if err != nil || parsedMsg == nil {
		if normCurrent != "" {
			return []string{normCurrent}
		}
		return nil
	}

	var visible []string
	seen := make(map[string]struct{})

	for _, hdrName := range []string{"To", "Cc"} {
		headerVal := parsedMsg.Header.Get(hdrName)
		if strings.TrimSpace(headerVal) == "" {
			continue
		}
		addrs, err := mail.ParseAddressList(headerVal)
		if err != nil {
			// Fallback: split by comma if header is slightly non-standard
			for _, part := range strings.Split(headerVal, ",") {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				if addr, err := mail.ParseAddress(part); err == nil {
					norm := normalizeAddress(addr.Address)
					if norm != "" {
						if _, exists := seen[norm]; !exists {
							seen[norm] = struct{}{}
							visible = append(visible, norm)
						}
					}
				} else {
					norm := normalizeAddress(part)
					if norm != "" {
						if _, exists := seen[norm]; !exists {
							seen[norm] = struct{}{}
							visible = append(visible, norm)
						}
					}
				}
			}
			continue
		}

		for _, addr := range addrs {
			norm := normalizeAddress(addr.Address)
			if norm != "" {
				if _, exists := seen[norm]; !exists {
					seen[norm] = struct{}{}
					visible = append(visible, norm)
				}
			}
		}
	}

	if len(visible) == 0 {
		if normCurrent != "" {
			return []string{normCurrent}
		}
		return nil
	}

	return visible
}

// verifyRecipientHandler checks whether an inbound recipient address is routable
// (support subsystem, active masked email alias, or active mailbox route).
// Called by inbound-bridge during SMTP RCPT TO for early rejection (Defect C6-03).
func (a *App) verifyRecipientHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !requireMailRouterInternalKey(w, r) {
		return
	}

	recipient := strings.TrimSpace(r.URL.Query().Get("recipient"))
	if recipient == "" {
		http.Error(w, "recipient query param required", http.StatusBadRequest)
		return
	}

	norm := normalizeAddress(recipient)
	dom, lp, err := splitAddress(norm)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]any{"valid": false, "error": "invalid recipient format"})
		return
	}

	// 1. Check support recipient
	if isSupportRecipient(lp, dom) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"valid": true, "type": "support", "recipient": norm})
		return
	}

	// 2. Check masked email alias
	if strings.EqualFold(dom, "masked.byos.local") {
		var aliasID string
		err := a.pool.QueryRow(r.Context(), `
			SELECT mea.id::text
			FROM masked_email_aliases mea
			JOIN mailboxes m ON m.id = mea.mailbox_id
			JOIN mailbox_storage ms ON ms.mailbox_id = m.id
			WHERE mea.alias_address = $1
			  AND mea.is_active = true
			  AND m.is_active = true
			  AND ms.status = 'active'
			LIMIT 1
		`, norm).Scan(&aliasID)
		if err == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]any{"valid": true, "type": "alias", "recipient": norm})
			return
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("[WARN] verify recipient db error checking alias: %v", err)
			http.Error(w, "database error", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]any{"valid": false, "error": "unknown or inactive alias"})
		return
	}

	// 3. Check regular mailbox route
	var mailboxID string
	err = a.pool.QueryRow(r.Context(), `
		SELECT m.id::text
		FROM mailboxes m
		JOIN domains d ON d.id = m.domain_id
		JOIN mailbox_storage ms ON ms.mailbox_id = m.id
		WHERE lower(d.name) = lower($1)
		  AND lower(m.local_part) = lower($2)
		  AND m.is_active = true
		  AND ms.status = 'active'
		LIMIT 1
	`, dom, lp).Scan(&mailboxID)

	if err == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]any{"valid": true, "type": "mailbox", "recipient": norm})
		return
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		log.Printf("[WARN] verify recipient db error checking mailbox: %v", err)
		http.Error(w, "database error", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]any{"valid": false, "error": "user unknown"})
}

// stripBccHeader removes any incoming Bcc header lines and their continuation lines
// from raw RFC 5322 MIME data, preventing BCC leakage into stored recipient ciphertexts.
func stripBccHeader(rawMessage []byte) []byte {
	// Find boundary between headers and body: \r\n\r\n or \n\n
	sep := []byte("\r\n\r\n")
	idx := bytes.Index(rawMessage, sep)
	sepLen := 4
	if idx == -1 {
		sep = []byte("\n\n")
		idx = bytes.Index(rawMessage, sep)
		sepLen = 2
	}
	if idx == -1 {
		idx = len(rawMessage)
		sepLen = 0
	}

	headerBlock := rawMessage[:idx]
	var bodyBlock []byte
	if sepLen > 0 && idx+sepLen <= len(rawMessage) {
		bodyBlock = rawMessage[idx+sepLen:]
	}

	isCRLF := bytes.Contains(headerBlock, []byte("\r\n"))
	var lines [][]byte
	if isCRLF {
		lines = bytes.Split(headerBlock, []byte("\r\n"))
	} else {
		lines = bytes.Split(headerBlock, []byte("\n"))
	}

	lineEnd := []byte("\n")
	if isCRLF {
		lineEnd = []byte("\r\n")
	}

	var newHeaders bytes.Buffer
	inBcc := false
	for _, line := range lines {
		if len(line) > 0 && (line[0] == ' ' || line[0] == '\t') {
			if inBcc {
				continue
			}
		} else {
			lower := bytes.ToLower(line)
			if bytes.HasPrefix(lower, []byte("bcc:")) || bytes.HasPrefix(lower, []byte("bcc ")) {
				inBcc = true
				continue
			}
			inBcc = false
		}
		if newHeaders.Len() > 0 {
			newHeaders.Write(lineEnd)
		}
		newHeaders.Write(line)
	}

	var result bytes.Buffer
	result.Write(newHeaders.Bytes())
	if sepLen > 0 {
		result.Write(sep)
		result.Write(bodyBlock)
	}
	return result.Bytes()
}


