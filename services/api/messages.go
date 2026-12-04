package main

import (
	"bytes"
	"context"
	"crypto/sha256"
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
)

type MessageMetadataResponse struct {
	ID                    string   `json:"id"`
	MailboxID             string   `json:"mailbox_id"`
	MessageSeq            int64    `json:"message_seq"`
	Direction             string   `json:"direction"`
	Sender                string   `json:"sender"`
	Recipients            []string `json:"recipients"`
	StorageObjectID       string   `json:"storage_object_id"`
	ContentKeyHPKEWrapped string   `json:"content_key_hpke_wrapped"`
	EncryptionVersion     int      `json:"encryption_version"`
	EncryptionIV          string   `json:"encryption_iv"`
	AADVersion            int      `json:"aad_version"`
	BundleHash            string   `json:"bundle_hash"`
	ReceivedAt            string   `json:"received_at"`
	SentAt                *string  `json:"sent_at,omitempty"`
	Status                string   `json:"status"`
	HasAttachments        bool     `json:"has_attachments"`
	AttachmentCount       int      `json:"attachment_count"`
	Folder                string   `json:"folder"`
	FolderID              *string  `json:"folder_id,omitempty"`
	LabelIDs              []string `json:"label_ids"`
	IsRead                bool     `json:"is_read"`
	IsStarred             bool     `json:"is_starred"`
	SnoozedUntil          *string  `json:"snoozed_until,omitempty"`
	SizeBytes             int64    `json:"size_bytes"`
	Subject               string   `json:"subject,omitempty"`
	DraftStorageRef       string   `json:"draft_storage_ref,omitempty"`
	SendAt                *string  `json:"send_at,omitempty"`
	ReplyViaAlias         *string  `json:"reply_via_alias,omitempty"`
	AliasLabel            *string  `json:"alias_label,omitempty"`
	CategoryOverride      *string  `json:"category_override,omitempty"`
}

type ThreadSummary struct {
	ThreadID       string   `json:"thread_id"`
	MessageCount   int      `json:"message_count"`
	UnreadCount    int      `json:"unread_count"`
	LatestAt       string   `json:"latest_at"`       // RFC3339
	Participants   []string `json:"participants"`     // distinct senders, ordered by first appearance
	Recipients     []string `json:"recipients"`       // recipients of the latest message in thread
	MessageIDs     []string `json:"message_ids"`      // chronological (oldest first)
	IsStarred      bool     `json:"is_starred"`       // any message starred
	Folder         string   `json:"folder"`           // folder of the latest message
	HasAttachments bool     `json:"has_attachments"`  // any message in thread has attachments
	SnoozedUntil   *string  `json:"snoozed_until,omitempty"`
}

func messagesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	mailboxID := r.PathValue("mailbox_id")
	if _, err := uuid.Parse(mailboxID); err != nil {
		http.Error(w, "invalid mailbox_id UUID", http.StatusBadRequest)
		return
	}
	userID, ok := getAuthenticatedUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close(ctx)

	if status, errMsg, authOk := verifyMailboxSession(r, userID, mailboxID, conn, ctx); !authOk {
		http.Error(w, errMsg, status)
		return
	}

	if r.URL.Query().Has("search") {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": "use /v1/mailboxes/{id}/search for search",
		})
		return
	}

	folderFilter := strings.TrimSpace(r.URL.Query().Get("folder"))
	var rows pgx.Rows
	if folderFilter == "scheduled" {
		// Scheduled folder: query scheduled_messages for pending future sends.
		// Returns a synthetic MessageMetadataResponse slice: no storage objects,
		// no decryption keys — just enough for the list view (recipient, time).
		rows, err = conn.Query(ctx, `
			SELECT
			  sm.id::text,
			  0::bigint,
			  'sent'::text,
			  sm.recipient,
			  ARRAY[sm.recipient],
			  COALESCE(sm.draft_storage_ref, '')::text,
			  ''::bytea,
			  1::int,
			  ''::bytea,
			  1::smallint,
			  ''::bytea,
			  COALESCE(sm.send_at, sm.scheduled_at),
			  COALESCE(sm.send_at, sm.scheduled_at),
			  'scheduled'::text,
			  false::bool,
			  0::int,
			  'scheduled'::text,
			  ''::text,
			  ARRAY[]::text[],
			  true::bool,
			  false::bool,
			  NULL::timestamptz,
			  0::bigint,
			  NULL::text,
			  NULL::text,
			  NULL::text
			FROM scheduled_messages sm
			WHERE sm.mailbox_id = $1
			  AND sm.status = 'pending'
			ORDER BY COALESCE(sm.send_at, sm.scheduled_at) ASC
			LIMIT 100`, mailboxID)
	} else if folderFilter == "snoozed" {
		rows, err = conn.Query(ctx, `
			SELECT m.id::text, m.message_seq, m.direction, m.sender, m.recipients, m.storage_object_id,
			       m.content_key_hpke_wrapped, m.encryption_version, m.encryption_iv,
			       m.aad_version, m.bundle_hash, m.received_at, m.sent_at, m.status,
			       m.has_attachments, m.attachment_count,
			       COALESCE(m.folder, 'inbox'), COALESCE(m.folder_id::text, ''),
			       COALESCE(ARRAY_AGG(ml.label_id::text) FILTER (WHERE ml.label_id IS NOT NULL), ARRAY[]::text[]) as label_ids,
			       COALESCE(m.is_read, false),
			       COALESCE(m.is_starred, false),
			       m.snoozed_until,
			       COALESCE(m.size_bytes, 0),
			       MAX(ma.alias_address)::text as reply_via_alias,
			       MAX(ma.label)::text as alias_label,
			       m.category_override
			FROM message_metadata m
			LEFT JOIN message_labels ml ON ml.message_id = m.id
			LEFT JOIN masked_alias_reply_map marm ON marm.message_id = m.id
			LEFT JOIN masked_aliases ma ON ma.id = marm.alias_id
			WHERE m.mailbox_id = $1
			  AND m.snoozed_until IS NOT NULL
			  AND m.snoozed_until > now()
			GROUP BY m.id
			ORDER BY m.snoozed_until ASC, COALESCE(m.sent_at, m.received_at) DESC
			LIMIT 100`, mailboxID)
	} else if folderFilter != "" {
		rows, err = conn.Query(ctx, `
			SELECT m.id::text, m.message_seq, m.direction, m.sender, m.recipients, m.storage_object_id,
			       m.content_key_hpke_wrapped, m.encryption_version, m.encryption_iv,
			       m.aad_version, m.bundle_hash, m.received_at, m.sent_at, m.status,
			       m.has_attachments, m.attachment_count,
			       COALESCE(m.folder, 'inbox'), COALESCE(m.folder_id::text, ''),
			       COALESCE(ARRAY_AGG(ml.label_id::text) FILTER (WHERE ml.label_id IS NOT NULL), ARRAY[]::text[]) as label_ids,
			       COALESCE(m.is_read, false),
			       COALESCE(m.is_starred, false),
			       m.snoozed_until,
			       COALESCE(m.size_bytes, 0),
			       MAX(ma.alias_address)::text as reply_via_alias,
			       MAX(ma.label)::text as alias_label,
			       m.category_override
			FROM message_metadata m
			LEFT JOIN message_labels ml ON ml.message_id = m.id
			LEFT JOIN masked_alias_reply_map marm ON marm.message_id = m.id
			LEFT JOIN masked_aliases ma ON ma.id = marm.alias_id
			WHERE m.mailbox_id = $1
			  AND m.folder = $2
			  AND (
			    m.folder IN ('sent', 'trash')
			    OR m.snoozed_until IS NULL
			    OR m.snoozed_until <= now()
			  )
			GROUP BY m.id
			ORDER BY COALESCE(m.sent_at, m.received_at) DESC
			LIMIT 100`, mailboxID, folderFilter)
	} else {
		rows, err = conn.Query(ctx, `
			SELECT m.id::text, m.message_seq, m.direction, m.sender, m.recipients, m.storage_object_id,
			       m.content_key_hpke_wrapped, m.encryption_version, m.encryption_iv,
			       m.aad_version, m.bundle_hash, m.received_at, m.sent_at, m.status,
			       m.has_attachments, m.attachment_count,
			       COALESCE(m.folder, 'inbox'), COALESCE(m.folder_id::text, ''),
			       COALESCE(ARRAY_AGG(ml.label_id::text) FILTER (WHERE ml.label_id IS NOT NULL), ARRAY[]::text[]) as label_ids,
			       COALESCE(m.is_read, false),
			       COALESCE(m.is_starred, false),
			       m.snoozed_until,
			       COALESCE(m.size_bytes, 0),
			       MAX(ma.alias_address)::text as reply_via_alias,
			       MAX(ma.label)::text as alias_label,
			       m.category_override
			FROM message_metadata m
			LEFT JOIN message_labels ml ON ml.message_id = m.id
			LEFT JOIN masked_alias_reply_map marm ON marm.message_id = m.id
			LEFT JOIN masked_aliases ma ON ma.id = marm.alias_id
			WHERE m.mailbox_id = $1
			  AND (
			    m.folder IN ('sent', 'trash')
			    OR m.snoozed_until IS NULL
			    OR m.snoozed_until <= now()
			  )
			GROUP BY m.id
			ORDER BY COALESCE(m.sent_at, m.received_at) DESC
			LIMIT 100`, mailboxID)
	}
	if err != nil {
		http.Error(w, "failed to query messages", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	messages := make([]MessageMetadataResponse, 0)
	for rows.Next() {
		var m MessageMetadataResponse
		var wrapped, iv, hash []byte
		var receivedAt time.Time
		var sentAt *time.Time
		var folder, folderIDStr string
		var labelIDs []string
		var snoozedUntil *time.Time
		var replyViaAlias, aliasLabel *string
		if err := rows.Scan(&m.ID, &m.MessageSeq, &m.Direction, &m.Sender, &m.Recipients, &m.StorageObjectID,
			&wrapped, &m.EncryptionVersion, &iv, &m.AADVersion, &hash,
			&receivedAt, &sentAt, &m.Status, &m.HasAttachments, &m.AttachmentCount,
			&folder, &folderIDStr, &labelIDs, &m.IsRead, &m.IsStarred, &snoozedUntil, &m.SizeBytes,
			&replyViaAlias, &aliasLabel, &m.CategoryOverride); err != nil {
			http.Error(w, "failed to read message metadata", http.StatusInternalServerError)
			return
		}
		m.ReplyViaAlias = replyViaAlias
		m.AliasLabel = aliasLabel
		m.MailboxID = mailboxID
		m.ReceivedAt = receivedAt.Format(time.RFC3339)
		m.ContentKeyHPKEWrapped = base64.StdEncoding.EncodeToString(wrapped)
		m.EncryptionIV = base64.StdEncoding.EncodeToString(iv)
		m.BundleHash = base64.StdEncoding.EncodeToString(hash)
		if sentAt != nil {
			formatted := sentAt.Format(time.RFC3339)
			m.SentAt = &formatted
		}
		if snoozedUntil != nil {
			formatted := snoozedUntil.Format(time.RFC3339)
			m.SnoozedUntil = &formatted
		}
		m.Sender = strings.TrimSpace(m.Sender)
		m.Folder = folder
		if folder == "scheduled" {
			m.Subject = ""
			m.DraftStorageRef = m.StorageObjectID
			m.SendAt = m.SentAt
			m.FolderID = nil
		} else if folderIDStr != "" {
			m.FolderID = &folderIDStr
		}
		if labelIDs == nil {
			labelIDs = []string{}
		}
		m.LabelIDs = labelIDs
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "failed to read messages", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"messages": messages})
}

// GET /v1/mailboxes/{mailbox_id}/threads
// Returns one row per thread, ordered by latest activity.
func threadsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	mailboxID := r.PathValue("mailbox_id")
	if _, err := uuid.Parse(mailboxID); err != nil {
		http.Error(w, "invalid mailbox_id UUID", http.StatusBadRequest)
		return
	}
	userID, ok := getAuthenticatedUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !allowPerUser(userID) {
		http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
		return
	}
	folderFilter := strings.TrimSpace(r.URL.Query().Get("folder"))

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close(ctx)

	if status, errMsg, authOk := verifyMailboxSession(r, userID, mailboxID, conn, ctx); !authOk {
		http.Error(w, errMsg, status)
		return
	}

	var rows pgx.Rows
	if folderFilter == "snoozed" {
		rows, err = conn.Query(ctx, `
			SELECT
			    m.thread_id::text,
			    COUNT(m.id)::int AS message_count,
			    COUNT(m.id) FILTER (WHERE NOT COALESCE(m.is_read, false))::int AS unread_count,
			    MAX(COALESCE(m.sent_at, m.received_at)) AS latest_at,
			    COALESCE(ARRAY_AGG(m.sender ORDER BY COALESCE(m.sent_at, m.received_at) ASC), ARRAY[]::text[]) AS senders,
			    COALESCE(ARRAY_AGG(m.id::text ORDER BY COALESCE(m.sent_at, m.received_at) ASC), ARRAY[]::text[]) AS message_ids,
			    COALESCE(BOOL_OR(m.is_starred), false) AS is_starred,
			    (ARRAY_AGG(COALESCE(m.folder, 'inbox') ORDER BY COALESCE(m.sent_at, m.received_at) DESC))[1] AS folder,
			    COALESCE(BOOL_OR(m.has_attachments), false) AS has_attachments,
			    MAX(m.snoozed_until) AS snoozed_until,
			    COALESCE((ARRAY_AGG(to_jsonb(m.recipients) ORDER BY COALESCE(m.sent_at, m.received_at) DESC))[1]::text, '[]') AS latest_recipients
			FROM message_metadata m
			WHERE m.mailbox_id = $1
			  AND m.snoozed_until IS NOT NULL
			  AND m.snoozed_until > now()
			GROUP BY m.thread_id
			ORDER BY MAX(m.snoozed_until) ASC, latest_at DESC
			LIMIT 200`, mailboxID)
	} else {
		rows, err = conn.Query(ctx, `
			SELECT
			    m.thread_id::text,
			    COUNT(m.id)::int AS message_count,
			    COUNT(m.id) FILTER (WHERE NOT COALESCE(m.is_read, false))::int AS unread_count,
			    MAX(COALESCE(m.sent_at, m.received_at)) AS latest_at,
			    COALESCE(ARRAY_AGG(m.sender ORDER BY COALESCE(m.sent_at, m.received_at) ASC), ARRAY[]::text[]) AS senders,
			    COALESCE(ARRAY_AGG(m.id::text ORDER BY COALESCE(m.sent_at, m.received_at) ASC), ARRAY[]::text[]) AS message_ids,
			    COALESCE(BOOL_OR(m.is_starred), false) AS is_starred,
			    (ARRAY_AGG(COALESCE(m.folder, 'inbox') ORDER BY COALESCE(m.sent_at, m.received_at) DESC))[1] AS folder,
			    COALESCE(BOOL_OR(m.has_attachments), false) AS has_attachments,
			    MAX(m.snoozed_until) AS snoozed_until,
			    COALESCE((ARRAY_AGG(to_jsonb(m.recipients) ORDER BY COALESCE(m.sent_at, m.received_at) DESC))[1]::text, '[]') AS latest_recipients
			FROM message_metadata m
			WHERE m.mailbox_id = $1
			  AND ($2 = '' OR m.folder = $2)
			  AND (
			    m.folder IN ('sent', 'trash')
			    OR m.snoozed_until IS NULL
			    OR m.snoozed_until <= now()
			  )
			GROUP BY m.thread_id
			ORDER BY latest_at DESC
			LIMIT 200`, mailboxID, folderFilter)
	}
	if err != nil {
		http.Error(w, "failed to query threads", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	threads := make([]ThreadSummary, 0)
	for rows.Next() {
		var t ThreadSummary
		var latestAt time.Time
		var allSenders []string
		var messageIDs []string
		var snoozedUntil *time.Time
		var rcptJSON string
		if err := rows.Scan(&t.ThreadID, &t.MessageCount, &t.UnreadCount, &latestAt,
			&allSenders, &messageIDs, &t.IsStarred, &t.Folder, &t.HasAttachments, &snoozedUntil, &rcptJSON); err != nil {
			http.Error(w, "failed to read thread summary", http.StatusInternalServerError)
			return
		}
		if err := json.Unmarshal([]byte(rcptJSON), &t.Recipients); err != nil {
			log.Printf("[THREADS] recipients unmarshal failed thread_id=%s err=%v raw_prefix=%.40s", t.ThreadID, err, rcptJSON)
			t.Recipients = []string{}
		} else if t.Recipients == nil {
			t.Recipients = []string{}
		}
		t.LatestAt = latestAt.Format(time.RFC3339)
		if snoozedUntil != nil {
			formatted := snoozedUntil.Format(time.RFC3339)
			t.SnoozedUntil = &formatted
		}
		if messageIDs == nil {
			messageIDs = []string{}
		}
		t.MessageIDs = messageIDs

		seen := make(map[string]bool)
		participants := make([]string, 0)
		for _, s := range allSenders {
			s = strings.TrimSpace(s)
			if s != "" && !seen[s] {
				seen[s] = true
				participants = append(participants, s)
			}
		}
		t.Participants = participants

		threads = append(threads, t)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "failed to read threads", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"threads": threads})
}

// GET /v1/mailboxes/{mailbox_id}/threads/{thread_id}
// Returns all messages in the thread, chronologically ordered.
func threadDetailHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	mailboxID := r.PathValue("mailbox_id")
	if _, err := uuid.Parse(mailboxID); err != nil {
		http.Error(w, "invalid mailbox_id UUID", http.StatusBadRequest)
		return
	}
	threadID := r.PathValue("thread_id")
	if _, err := uuid.Parse(threadID); err != nil {
		http.Error(w, "invalid thread_id UUID", http.StatusBadRequest)
		return
	}
	userID, ok := getAuthenticatedUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !allowPerUser(userID) {
		http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
		return
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close(ctx)

	if status, errMsg, authOk := verifyMailboxSession(r, userID, mailboxID, conn, ctx); !authOk {
		http.Error(w, errMsg, status)
		return
	}

	rows, err := conn.Query(ctx, `
		SELECT m.id::text, m.message_seq, m.direction, m.sender, m.recipients, m.storage_object_id,
		       m.content_key_hpke_wrapped, m.encryption_version, m.encryption_iv,
		       m.aad_version, m.bundle_hash, m.received_at, m.sent_at, m.status,
		       m.has_attachments, m.attachment_count,
		       COALESCE(m.folder, 'inbox'), COALESCE(m.folder_id::text, ''),
		       COALESCE(ARRAY_AGG(ml.label_id::text) FILTER (WHERE ml.label_id IS NOT NULL), ARRAY[]::text[]) as label_ids,
		       COALESCE(m.is_read, false),
		       COALESCE(m.is_starred, false),
		       m.snoozed_until,
		       COALESCE(m.size_bytes, 0),
		       MAX(ma.alias_address)::text as reply_via_alias,
		       MAX(ma.label)::text as alias_label,
		       m.category_override
		FROM message_metadata m
		LEFT JOIN message_labels ml ON ml.message_id = m.id
		LEFT JOIN masked_alias_reply_map marm ON marm.message_id = m.id
		LEFT JOIN masked_aliases ma ON ma.id = marm.alias_id
		WHERE m.mailbox_id=$1 AND m.thread_id=$2
		GROUP BY m.id
		ORDER BY COALESCE(m.sent_at, m.received_at) ASC`, mailboxID, threadID)
	if err != nil {
		http.Error(w, "failed to query thread messages", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	messages := make([]MessageMetadataResponse, 0)
	for rows.Next() {
		var m MessageMetadataResponse
		var wrapped, iv, hash []byte
		var receivedAt time.Time
		var sentAt *time.Time
		var folder, folderIDStr string
		var labelIDs []string
		var snoozedUntil *time.Time
		var replyViaAlias, aliasLabel *string
		if err := rows.Scan(&m.ID, &m.MessageSeq, &m.Direction, &m.Sender, &m.Recipients, &m.StorageObjectID,
			&wrapped, &m.EncryptionVersion, &iv, &m.AADVersion, &hash,
			&receivedAt, &sentAt, &m.Status, &m.HasAttachments, &m.AttachmentCount,
			&folder, &folderIDStr, &labelIDs, &m.IsRead, &m.IsStarred, &snoozedUntil, &m.SizeBytes,
			&replyViaAlias, &aliasLabel, &m.CategoryOverride); err != nil {
			http.Error(w, "failed to read message metadata", http.StatusInternalServerError)
			return
		}
		m.ReplyViaAlias = replyViaAlias
		m.AliasLabel = aliasLabel
		m.MailboxID = mailboxID
		m.ReceivedAt = receivedAt.Format(time.RFC3339)
		m.ContentKeyHPKEWrapped = base64.StdEncoding.EncodeToString(wrapped)
		m.EncryptionIV = base64.StdEncoding.EncodeToString(iv)
		m.BundleHash = base64.StdEncoding.EncodeToString(hash)
		if sentAt != nil {
			formatted := sentAt.Format(time.RFC3339)
			m.SentAt = &formatted
		}
		if snoozedUntil != nil {
			formatted := snoozedUntil.Format(time.RFC3339)
			m.SnoozedUntil = &formatted
		}
		m.Sender = strings.TrimSpace(m.Sender)
		m.Folder = folder
		if folderIDStr != "" {
			m.FolderID = &folderIDStr
		}
		if labelIDs == nil {
			labelIDs = []string{}
		}
		m.LabelIDs = labelIDs
		messages = append(messages, m)
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "failed to read messages", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"messages": messages})
}

type MessageBodyResponse struct {
	EncryptedBody         string `json:"encrypted_body,omitempty"`
	ContentKeyHPKEWrapped string `json:"content_key_hpke_wrapped,omitempty"`
	EncryptionIV          string `json:"encryption_iv,omitempty"`
	AADVersion            int    `json:"aad_version"`
	BundleHash            string `json:"bundle_hash,omitempty"`
	EncryptionVersion     int    `json:"encryption_version"`
	// MessageSeq is operational metadata the client needs to reconstruct
	// canonical AAD via wasm_canonical_aad. It carries no key material.
	MessageSeq        int64  `json:"message_seq"`
	XWingEnvelopeJSON string `json:"xwing_envelope_json,omitempty"`
}

type messageBodyLoadError struct {
	status int
	msg    string
	err    error
}

func (e *messageBodyLoadError) Error() string { return e.msg }
func (e *messageBodyLoadError) Unwrap() error { return e.err }

// loadEncryptedMessageBody is the shared retrieval helper used by both the
// mailbox (messages.go) and bridge (bridge.go) message-body handlers. It
// performs the DB lookup for encryption metadata, retrieves the encrypted
// blob from storage-worker via /api/retrieve, and returns a base64-encoded
// response payload. Centralizing this logic prevents drift in auth, encoding,
// and error handling between the two handlers.
func loadEncryptedMessageBody(ctx context.Context, conn *pgx.Conn, mailboxID, messageID string) (*MessageBodyResponse, error) {
	var storageObjectID string
	var wrapped, iv, hash []byte
	var encryptionVersion, aadVersion int
	var messageSeq int64
	var wrappedKeyAlg string
	err := conn.QueryRow(ctx, `
		SELECT storage_object_id, content_key_hpke_wrapped, encryption_iv,
		       aad_version, bundle_hash, encryption_version, message_seq,
		       COALESCE(wrapped_key_algorithm, 'HPKE-X25519-AES256GCM-v1')
		FROM message_metadata
		WHERE id=$1 AND mailbox_id=$2
	`, messageID, mailboxID).Scan(&storageObjectID, &wrapped, &iv, &aadVersion, &hash, &encryptionVersion, &messageSeq, &wrappedKeyAlg)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &messageBodyLoadError{status: http.StatusNotFound, msg: "message not found", err: err}
		}
		return nil, &messageBodyLoadError{status: http.StatusNotFound, msg: "message not found", err: err}
	}

	if wrappedKeyAlg != "HPKE-XWing-AES256GCM-v1" && wrappedKeyAlg != "HPKE-X25519-AES256GCM-v1" && wrappedKeyAlg != "byos-draft-v1" && wrappedKeyAlg != "byos-imported-v1" {
		return nil, &messageBodyLoadError{status: http.StatusInternalServerError, msg: `{"error":"unknown_wrapped_key_algorithm"}`, err: fmt.Errorf("unknown wrapped_key_algorithm: %s", wrappedKeyAlg)}
	}

	storageURL := storageWorkerURL()
	retrieveReq := map[string]string{
		"object_key": storageObjectID,
		"mailbox_id": mailboxID,
	}
	reqBody, _ := json.Marshal(retrieveReq)
	req, err := http.NewRequestWithContext(ctx, "POST", storageURL+"/api/retrieve", bytes.NewReader(reqBody))
	if err != nil {
		return nil, &messageBodyLoadError{status: http.StatusInternalServerError, msg: "failed to create storage request", err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	if k := storageInternalKey(); k != "" {
		req.Header.Set("X-Internal-Key", k)
	}
	setStorageCapabilityAuth(req, "retrieve", "message-body-load", mailboxID, "mailboxes/"+mailboxID+"/")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, &messageBodyLoadError{status: http.StatusBadGateway, msg: "failed to retrieve from storage", err: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, &messageBodyLoadError{status: http.StatusBadGateway, msg: "storage retrieval failed", err: fmt.Errorf("storage status %d", resp.StatusCode)}
	}

	rawBody, _, err := decodeStorageRetrieveBody(resp.Body)
	if err != nil {
		return nil, &messageBodyLoadError{status: http.StatusBadGateway, msg: "storage returned invalid payload", err: err}
	}

	if wrappedKeyAlg == "HPKE-XWing-AES256GCM-v1" && len(wrapped) == 0 {
		return &MessageBodyResponse{
			XWingEnvelopeJSON: string(rawBody),
			AADVersion:        aadVersion,
			EncryptionVersion: encryptionVersion,
			MessageSeq:        messageSeq,
		}, nil
	}

	return &MessageBodyResponse{
		EncryptedBody:         base64.StdEncoding.EncodeToString(rawBody),
		ContentKeyHPKEWrapped: base64.StdEncoding.EncodeToString(wrapped),
		EncryptionIV:          base64.StdEncoding.EncodeToString(iv),
		AADVersion:            aadVersion,
		BundleHash:            base64.StdEncoding.EncodeToString(hash),
		EncryptionVersion:     encryptionVersion,
		MessageSeq:            messageSeq,
	}, nil
}

func messageBodyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	mailboxID := r.PathValue("mailbox_id")
	messageID := r.PathValue("message_id")
	if _, err := uuid.Parse(mailboxID); err != nil {
		http.Error(w, "invalid mailbox_id UUID", http.StatusBadRequest)
		return
	}
	if _, err := uuid.Parse(messageID); err != nil {
		http.Error(w, "invalid message_id UUID", http.StatusBadRequest)
		return
	}
	userID, ok := getAuthenticatedUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close(ctx)

	if status, errMsg, authOk := verifyMailboxSession(r, userID, mailboxID, conn, ctx); !authOk {
		http.Error(w, errMsg, status)
		return
	}

	response, err := loadEncryptedMessageBody(ctx, conn, mailboxID, messageID)
	if err != nil {
		var loadErr *messageBodyLoadError
		if errors.As(err, &loadErr) {
			if strings.HasPrefix(loadErr.msg, "{") {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(loadErr.status)
				_, _ = w.Write([]byte(loadErr.msg))
				return
			}
			http.Error(w, loadErr.msg, loadErr.status)
			return
		}
		http.Error(w, "message not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

type UpdateMessageFolderRequest struct {
	Folder   *string `json:"folder"`
	FolderID *string `json:"folder_id"`
}

func messageFolderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close(ctx)

	_, _, _, mailboxID, ok := resolveDraftMailbox(w, r, conn, ctx)
	if !ok {
		return
	}

	messageID := r.PathValue("message_id")
	if _, err := uuid.Parse(messageID); err != nil {
		http.Error(w, "invalid message_id UUID", http.StatusBadRequest)
		return
	}

	var req UpdateMessageFolderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	folder := "inbox"
	if req.Folder != nil && strings.TrimSpace(*req.Folder) != "" {
		folder = strings.ToLower(strings.TrimSpace(*req.Folder))
	}

	var folderUUID *string
	if req.FolderID != nil && strings.TrimSpace(*req.FolderID) != "" {
		fID := strings.TrimSpace(*req.FolderID)
		if _, err := uuid.Parse(fID); err != nil {
			http.Error(w, "folder_id must be valid UUID", http.StatusBadRequest)
			return
		}
		var checkID string
		err := conn.QueryRow(ctx, `SELECT id::text FROM mailbox_folders WHERE id=$1 AND mailbox_id=$2`, fID, mailboxID).Scan(&checkID)
		if err != nil {
			http.Error(w, "folder not found in this mailbox", http.StatusBadRequest)
			return
		}
		folderUUID = &fID
		folder = "custom"
	}

	var oldFolder string
	var isRead bool
	err = conn.QueryRow(ctx, `SELECT COALESCE(folder, 'inbox'), COALESCE(is_read, false) FROM message_metadata WHERE id=$1 AND mailbox_id=$2`, messageID, mailboxID).Scan(&oldFolder, &isRead)
	if err == nil && oldFolder == "sent" && folder != "trash" {
		http.Error(w, "sent messages cannot be moved to another folder", http.StatusBadRequest)
		return
	}

	tag, err := conn.Exec(ctx, `
		UPDATE message_metadata
		SET folder = $1, folder_id = $2
		WHERE id = $3 AND mailbox_id = $4`,
		folder, folderUUID, messageID, mailboxID)
	if err != nil {
		http.Error(w, "failed to update message folder", http.StatusInternalServerError)
		return
	}
	if tag.RowsAffected() == 0 {
		// Check if target is in drafts table
		var draftOldFolder string
		err := conn.QueryRow(ctx, `SELECT COALESCE(folder, 'drafts') FROM drafts WHERE id=$1 AND mailbox_id=$2`, messageID, mailboxID).Scan(&draftOldFolder)
		if err == pgx.ErrNoRows {
			http.Error(w, "message not found", http.StatusNotFound)
			return
		} else if err != nil {
			http.Error(w, "failed to query draft", http.StatusInternalServerError)
			return
		}

		draftTag, err := conn.Exec(ctx, `
			UPDATE drafts
			SET folder = $1, folder_id = $2, updated_at = now()
			WHERE id = $3 AND mailbox_id = $4`,
			folder, folderUUID, messageID, mailboxID)
		if err != nil {
			http.Error(w, "failed to update draft folder", http.StatusInternalServerError)
			return
		}
		if draftTag.RowsAffected() == 0 {
			http.Error(w, "message not found", http.StatusNotFound)
			return
		}

		if draftOldFolder != "" && draftOldFolder != folder {
			publishMailboxEvent(ctx, MailboxEvent{
				Type:        "message.moved",
				MailboxID:   mailboxID,
				Folder:      draftOldFolder,
				MessageID:   messageID,
				UnreadDelta: 0,
			})
		}
		publishMailboxEvent(ctx, MailboxEvent{
			Type:        "message.moved",
			MailboxID:   mailboxID,
			Folder:      folder,
			MessageID:   messageID,
			UnreadDelta: 0,
		})

		resp := map[string]interface{}{
			"status":     "ok",
			"message_id": messageID,
			"folder":     folder,
		}
		if folderUUID != nil {
			resp["folder_id"] = *folderUUID
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
		return
	}

	if oldFolder != "" && oldFolder != folder {
		oldDelta := 0
		if !isRead {
			oldDelta = -1
		}
		publishMailboxEvent(ctx, MailboxEvent{
			Type:        "message.moved",
			MailboxID:   mailboxID,
			Folder:      oldFolder,
			MessageID:   messageID,
			UnreadDelta: oldDelta,
		})
	}
	newDelta := 0
	if !isRead {
		newDelta = 1
	}
	publishMailboxEvent(ctx, MailboxEvent{
		Type:        "message.moved",
		MailboxID:   mailboxID,
		Folder:      folder,
		MessageID:   messageID,
		UnreadDelta: newDelta,
	})

	resp := map[string]interface{}{
		"status":     "ok",
		"message_id": messageID,
		"folder":     folder,
	}
	if folderUUID != nil {
		resp["folder_id"] = *folderUUID
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type MessageLabelRequest struct {
	LabelID string `json:"label_id"`
}

func messageLabelsHandler(w http.ResponseWriter, r *http.Request) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close(ctx)

	_, _, _, mailboxID, ok := resolveDraftMailbox(w, r, conn, ctx)
	if !ok {
		return
	}

	messageID := r.PathValue("message_id")
	if _, err := uuid.Parse(messageID); err != nil {
		http.Error(w, "invalid message_id UUID", http.StatusBadRequest)
		return
	}

	var checkMsgID string
	if err := conn.QueryRow(ctx, `SELECT id::text FROM message_metadata WHERE id=$1 AND mailbox_id=$2`, messageID, mailboxID).Scan(&checkMsgID); err != nil {
		http.Error(w, "message not found", http.StatusNotFound)
		return
	}

	switch r.Method {
	case http.MethodPost:
		var req MessageLabelRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		labelID := strings.TrimSpace(req.LabelID)
		if _, err := uuid.Parse(labelID); err != nil {
			http.Error(w, "invalid label_id UUID", http.StatusBadRequest)
			return
		}
		var checkLabelID string
		if err := conn.QueryRow(ctx, `SELECT id::text FROM mailbox_labels WHERE id=$1 AND mailbox_id=$2`, labelID, mailboxID).Scan(&checkLabelID); err != nil {
			http.Error(w, "label not found in mailbox", http.StatusBadRequest)
			return
		}
		_, err = conn.Exec(ctx, `
			INSERT INTO message_labels (message_id, label_id)
			VALUES ($1, $2)
			ON CONFLICT (message_id, label_id) DO NOTHING`, messageID, labelID)
		if err != nil {
			http.Error(w, "failed to attach label", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"status": "ok", "message_id": messageID, "label_id": labelID})

	case http.MethodDelete:
		labelID := r.PathValue("label_id")
		if labelID == "" {
			labelID = r.URL.Query().Get("label_id")
		}
		if _, err := uuid.Parse(labelID); err != nil {
			http.Error(w, "invalid label_id UUID", http.StatusBadRequest)
			return
		}
		_, err = conn.Exec(ctx, `DELETE FROM message_labels WHERE message_id=$1 AND label_id=$2`, messageID, labelID)
		if err != nil {
			http.Error(w, "failed to detach label", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// messageReadHandler handles PUT /v1/mailboxes/{mailbox_id}/messages/{message_id}/read
// Body: {"read": true|false}
func messageReadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	mailboxID := r.PathValue("mailbox_id")
	messageID := r.PathValue("message_id")
	if _, err := uuid.Parse(mailboxID); err != nil {
		http.Error(w, "invalid mailbox_id", http.StatusBadRequest)
		return
	}
	if _, err := uuid.Parse(messageID); err != nil {
		http.Error(w, "invalid message_id", http.StatusBadRequest)
		return
	}
	userID, ok := getAuthenticatedUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var body struct {
		Read bool `json:"read"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		http.Error(w, "database connection failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close(ctx)

	// Verify session authorization for target mailbox
	if status, errMsg, authOk := verifyUserMailboxSession(r, userID, mailboxID, conn, ctx); !authOk {
		http.Error(w, errMsg, status)
		return
	}

	var oldRead bool
	var folder string
	_ = conn.QueryRow(ctx, `SELECT COALESCE(is_read, false), COALESCE(folder, 'inbox') FROM message_metadata WHERE id=$1 AND mailbox_id=$2`, messageID, mailboxID).Scan(&oldRead, &folder)

	_, err = conn.Exec(ctx,
		`UPDATE message_metadata SET is_read=$1 WHERE id=$2 AND mailbox_id=$3`,
		body.Read, messageID, mailboxID)
	if err != nil {
		http.Error(w, "failed to update read state", http.StatusInternalServerError)
		return
	}
	unreadDelta := 0
	if oldRead != body.Read {
		if body.Read {
			unreadDelta = -1
		} else {
			unreadDelta = 1
		}
	}
	publishMailboxEvent(ctx, MailboxEvent{
		Type:        "message.updated",
		MailboxID:   mailboxID,
		Folder:      folder,
		MessageID:   messageID,
		UnreadDelta: unreadDelta,
	})
	w.WriteHeader(http.StatusNoContent)
}

// PATCH /v1/mailboxes/{mailbox_id}/messages/{message_id}/star
// Body: { "starred": true | false }
// Returns: { "is_starred": bool }
func messageStarHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := getAuthenticatedUserID(r)
	if !ok {
		writeInternalSendError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if !allowPerUser(userID) {
		writeInternalSendError(w, http.StatusTooManyRequests, "rate_limited")
		return
	}

	mailboxID := r.PathValue("mailbox_id")
	messageID := r.PathValue("message_id")

	var req struct {
		Starred bool `json:"starred"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeInternalSendError(w, http.StatusBadRequest, "invalid_request")
		return
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		writeInternalSendError(w, http.StatusInternalServerError, "database_connection_failed")
		return
	}
	defer conn.Close(ctx)

	// Verify mailbox authorization
	if status, errMsg, authOk := verifyMailboxSession(r, userID, mailboxID, conn, ctx); !authOk {
		writeInternalSendError(w, status, errMsg)
		return
	}

	// Update star
	cmdTag, err := conn.Exec(ctx, `
		UPDATE message_metadata
		SET is_starred = $1
		WHERE id = $2 AND mailbox_id = $3
	`, req.Starred, messageID, mailboxID)
	if err != nil {
		writeInternalSendError(w, http.StatusInternalServerError, "update_failed")
		return
	}
	if cmdTag.RowsAffected() == 0 {
		writeInternalSendError(w, http.StatusNotFound, "message_not_found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]bool{"is_starred": req.Starred})
}

func computeDeliveryIdentity(envelopeFrom string, recipients []string, rawMessage []byte) [32]byte {
	msg, err := mail.ReadMessage(bytes.NewReader(rawMessage))
	if err != nil {
		return deliveryIdentityFallback(envelopeFrom, recipients, rawMessage)
	}

	messageID := msg.Header.Get("Message-ID")
	normalizedMessageID := normalizeMessageID(messageID)
	normalizedSender := strings.ToLower(strings.TrimSpace(envelopeFrom))

	normalizedRecipients := make([]string, len(recipients))
	for i, r := range recipients {
		normalizedRecipients[i] = strings.ToLower(strings.TrimSpace(r))
	}
	sort.Strings(normalizedRecipients)
	normalizedSortedRecipients := strings.Join(normalizedRecipients, "")

	h := sha256.New()
	if normalizedMessageID != "" {
		h.Write([]byte(normalizedMessageID))
		h.Write([]byte{0})
		h.Write([]byte(normalizedSender))
		h.Write([]byte{0})
		h.Write([]byte(normalizedSortedRecipients))
	} else {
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

func normalizeMessageID(messageID string) string {
	if messageID == "" {
		return ""
	}
	messageID = strings.TrimSpace(messageID)
	messageID = strings.Trim(messageID, "<>")
	return strings.ToLower(strings.TrimSpace(messageID))
}

func deliveryIdentityFallback(envelopeFrom string, recipients []string, rawMessage []byte) [32]byte {
	h := sha256.New()
	h.Write([]byte(strings.ToLower(strings.TrimSpace(envelopeFrom))))
	h.Write([]byte{0})

	normalizedRecipients := make([]string, len(recipients))
	for i, r := range recipients {
		normalizedRecipients[i] = strings.ToLower(strings.TrimSpace(r))
	}
	sort.Strings(normalizedRecipients)
	h.Write([]byte(strings.Join(normalizedRecipients, ",")))
	h.Write([]byte{0})
	h.Write(rawMessage)

	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// POST /v1/mailboxes/{mailbox_id}/messages/import
// Body: {"raw_eml": "<base64>", "folder": "inbox", "is_read": false}
func messageImportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	mailboxID := r.PathValue("mailbox_id")
	if _, err := uuid.Parse(mailboxID); err != nil {
		http.Error(w, "invalid mailbox_id UUID", http.StatusBadRequest)
		return
	}
	userID, ok := getAuthenticatedUserID(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 35<<20)
	var req struct {
		RawEml string `json:"raw_eml"`
		Folder string `json:"folder"`
		IsRead bool   `json:"is_read"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.RawEml) == "" {
		http.Error(w, "raw_eml is required", http.StatusBadRequest)
		return
	}

	rawMessage, err := base64.StdEncoding.DecodeString(req.RawEml)
	if err != nil || len(rawMessage) == 0 {
		http.Error(w, "invalid or empty raw_eml base64 payload", http.StatusBadRequest)
		return
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		http.Error(w, "database connection failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close(ctx)

	// Verify session authorization for target mailbox
	if status, errMsg, authOk := verifyUserMailboxSession(r, userID, mailboxID, conn, ctx); !authOk {
		http.Error(w, errMsg, status)
		return
	}

	var domainID, orgID, localPart, domainName, objectPrefix string
	var mailboxPK []byte
	var mailboxSKVersion int32
	err = conn.QueryRow(ctx, `
		SELECT m.domain_id::text, m.org_id::text, m.local_part, d.name, m.mailbox_pk, m.mailbox_sk_version, COALESCE(ms.object_prefix, '')
		FROM mailboxes m
		JOIN domains d ON d.id = m.domain_id
		LEFT JOIN mailbox_storage ms ON ms.mailbox_id = m.id AND ms.status = 'active'
		WHERE m.id = $1 AND m.is_active = true`,
		mailboxID,
	).Scan(&domainID, &orgID, &localPart, &domainName, &mailboxPK, &mailboxSKVersion, &objectPrefix)
	if err != nil {
		log.Printf("messageImportHandler: mailbox lookup error: %v (mailbox=%s, user=%s)", err, mailboxID, userID)
		http.Error(w, "forbidden or mailbox not found", http.StatusForbidden)
		return
	}
	if len(mailboxPK) == 0 {
		http.Error(w, "mailbox public key not initialized", http.StatusBadRequest)
		return
	}

	msg, parseErr := mail.ReadMessage(bytes.NewReader(rawMessage))
	var sender string
	var recipients []string
	receivedAt := time.Now().UTC()
	var hasAttachments bool
	var attachmentCount int

	var msgID, inReplyTo, references string
	if parseErr == nil && msg != nil {
		msgID = normalizeMsgID(msg.Header.Get("Message-ID"))
		inReplyTo = normalizeMsgID(msg.Header.Get("In-Reply-To"))
		references = msg.Header.Get("References")

		if fromHdr := msg.Header.Get("From"); fromHdr != "" {
			if parsedAddr, err := mail.ParseAddress(fromHdr); err == nil {
				sender = parsedAddr.Address
			} else {
				sender = strings.TrimSpace(fromHdr)
			}
		}

		for _, hdrName := range []string{"To", "Cc", "Bcc"} {
			if val := msg.Header.Get(hdrName); val != "" {
				if addrs, err := mail.ParseAddressList(val); err == nil {
					for _, a := range addrs {
						recipients = append(recipients, a.Address)
					}
				} else {
					for _, part := range strings.Split(val, ",") {
						if p := strings.TrimSpace(part); p != "" {
							recipients = append(recipients, p)
						}
					}
				}
			}
		}

		if dateHdr := msg.Header.Get("Date"); dateHdr != "" {
			if parsedDate, err := mail.ParseDate(dateHdr); err == nil {
				receivedAt = parsedDate.UTC()
			}
		}

		ct := strings.ToLower(msg.Header.Get("Content-Type"))
		if strings.Contains(ct, "multipart/mixed") || strings.Contains(ct, "multipart/related") {
			hasAttachments = true
			attachmentCount = 1
		}
	}

	if sender == "" {
		sender = "unknown@imported.local"
	}
	if len(recipients) == 0 {
		recipients = []string{strings.ToLower(localPart + "@" + domainName)}
	}

	deliveryID := computeDeliveryIdentity(sender, recipients, rawMessage)

	// Check deduplication
	var existingID, existingStorageObj string
	err = conn.QueryRow(ctx, `
		SELECT id::text, storage_object_id
		FROM message_metadata
		WHERE mailbox_id = $1 AND delivery_identity = $2`,
		mailboxID, deliveryID[:],
	).Scan(&existingID, &existingStorageObj)
	if err == nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":            "already_imported",
			"message_id":        existingID,
			"storage_object_id": existingStorageObj,
		})
		return
	} else if !errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "deduplication check failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var messageSeq int64
	if err := conn.QueryRow(ctx, "SELECT nextval('mailbox_message_seq')").Scan(&messageSeq); err != nil {
		http.Error(w, "failed to allocate message sequence", http.StatusInternalServerError)
		return
	}

	storageObjectID := fmt.Sprintf("mailboxes/%s/%020d.eml.enc", mailboxID, messageSeq)

	// Encrypt via crypto-worker
	cryptoPayload := map[string]interface{}{
		"mailbox_id":         mailboxID,
		"message_seq":        messageSeq,
		"mailbox_public_key": base64.StdEncoding.EncodeToString(mailboxPK),
		"plaintext":          base64.StdEncoding.EncodeToString(rawMessage),
		"storage_object_id":  storageObjectID,
		"mailbox_sk_version": mailboxSKVersion,
	}
	cryptoJSON, err := json.Marshal(cryptoPayload)
	if err != nil {
		http.Error(w, "failed to marshal crypto request", http.StatusInternalServerError)
		return
	}

	cryptoReq, err := http.NewRequestWithContext(ctx, http.MethodPost, getCryptoWorkerURL()+"/v1/encrypt", bytes.NewReader(cryptoJSON))
	if err != nil {
		http.Error(w, "failed to create crypto request", http.StatusInternalServerError)
		return
	}
	cryptoReq.Header.Set("Content-Type", "application/json")
	setCryptoInternalAuth(cryptoReq)

	cryptoClient := &http.Client{Timeout: 30 * time.Second}
	cryptoResp, err := cryptoClient.Do(cryptoReq)
	if err != nil || cryptoResp.StatusCode != http.StatusOK {
		if cryptoResp != nil {
			cryptoResp.Body.Close()
		}
		http.Error(w, "crypto worker unavailable", http.StatusServiceUnavailable)
		return
	}
	defer cryptoResp.Body.Close()

	var cryptoResult struct {
		Ciphertext            string `json:"ciphertext"`
		ContentKeyHPKEWrapped string `json:"content_key_hpke_wrapped"`
		EncryptionIV          string `json:"encryption_iv"`
		BundleHash            string `json:"bundle_hash"`
		EncryptionVersion     int    `json:"encryption_version"`
		AADVersion            int    `json:"aad_version"`
	}
	if err := json.NewDecoder(cryptoResp.Body).Decode(&cryptoResult); err != nil {
		http.Error(w, "failed to decode crypto response", http.StatusBadGateway)
		return
	}

	ciphertextBytes, err := base64.StdEncoding.DecodeString(cryptoResult.Ciphertext)
	if err != nil {
		http.Error(w, "invalid ciphertext from crypto worker", http.StatusBadGateway)
		return
	}
	wrappedKeyBytes, _ := base64.StdEncoding.DecodeString(cryptoResult.ContentKeyHPKEWrapped)
	ivBytes, _ := base64.StdEncoding.DecodeString(cryptoResult.EncryptionIV)
	bundleHashBytes, _ := base64.StdEncoding.DecodeString(cryptoResult.BundleHash)

	// Store in storage-worker
	storagePayload := map[string]interface{}{
		"object_key": storageObjectID,
		"mailbox_id": mailboxID,
		"data":       ciphertextBytes,
		"metadata": map[string]string{
			"mailbox_id":   mailboxID,
			"message_seq":  fmt.Sprintf("%d", messageSeq),
			"content_type": "application/octet-stream",
		},
	}
	storageJSON, err := json.Marshal(storagePayload)
	if err != nil {
		http.Error(w, "failed to marshal storage request", http.StatusInternalServerError)
		return
	}

	storageReq, err := http.NewRequestWithContext(ctx, http.MethodPost, storageWorkerURL()+"/api/store", bytes.NewReader(storageJSON))
	if err != nil {
		http.Error(w, "failed to create storage request", http.StatusInternalServerError)
		return
	}
	storageReq.Header.Set("Content-Type", "application/json")
	if k := storageInternalKey(); k != "" {
		storageReq.Header.Set("X-Internal-Key", k)
	}
	setStorageCapabilityAuth(storageReq, "store", userID, mailboxID, "mailboxes/"+mailboxID+"/")

	storageClient := &http.Client{Timeout: 30 * time.Second}
	storageResp, err := storageClient.Do(storageReq)
	if err != nil || storageResp.StatusCode != http.StatusOK {
		var respBody string
		if storageResp != nil {
			b, _ := io.ReadAll(storageResp.Body)
			respBody = string(b)
			storageResp.Body.Close()
		}
		log.Printf("messageImportHandler: storage store failed: err=%v status=%v body=%s (objectKey=%s)", err, storageResp.Status, respBody, storageObjectID)
		http.Error(w, "storage worker store failed: "+respBody, http.StatusBadGateway)
		return
	}
	storageResp.Body.Close()

	sizeBytes := int64(len(rawMessage))
	folder := strings.TrimSpace(req.Folder)
	if folder == "" {
		folder = "inbox"
	}
	folder = strings.ToLower(folder)
	if len(folder) > 32 {
		folder = folder[:32]
	}
	isRead := req.IsRead

	tx, err := conn.Begin(ctx)
	if err != nil {
		http.Error(w, "database transaction failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	threadID, err := ComputeThreadID(ctx, tx, mailboxID, inReplyTo, references)
	if err != nil {
		log.Printf("[WARN] compute thread_id failed: %v", err)
		threadID = ""
	}

	folderOverride, labelIDs, ruleMarkRead, deleteMessage, categoryOverride, ruleErr := EvaluateRules(
		ctx, tx, mailboxID, sender, recipients, sizeBytes, hasAttachments,
	)
	if ruleErr != nil {
		log.Printf("[WARN] EvaluateRules failed for mailbox=%s: %v", mailboxID, ruleErr)
	} else {
		if deleteMessage {
			folder = "trash"
		} else if folderOverride != "" {
			folder = folderOverride
		}
		if ruleMarkRead {
			isRead = true
		}
	}

	var messageID string
	err = tx.QueryRow(ctx, `
		INSERT INTO message_metadata (
			mailbox_id, domain_id, message_seq, direction, delivery_identity, sender, recipients,
			has_attachments, attachment_count, storage_object_id, content_key_hpke_wrapped,
			mailbox_sk_version, encryption_version, encryption_iv, aad_version, bundle_hash,
			received_at, status, folder, is_read,
			message_id, in_reply_to, thread_id,
			size_bytes, category_override
		) VALUES (
			$1, $2, $3, 'received', $4, $5, $6,
			$7, $8, $9, $10,
			$11, $12, $13, $14, $15,
			$16, 'received', $17, $18,
			NULLIF($19, ''), NULLIF($20, ''), COALESCE(NULLIF($21, '')::uuid, gen_random_uuid()),
			$22, NULLIF($23, '')
		) RETURNING id::text`,
		mailboxID, domainID, messageSeq, deliveryID[:], strings.ToLower(strings.TrimSpace(sender)), recipients,
		hasAttachments, attachmentCount, storageObjectID, wrappedKeyBytes,
		mailboxSKVersion, cryptoResult.EncryptionVersion, ivBytes, cryptoResult.AADVersion, bundleHashBytes,
		receivedAt, folder, isRead,
		msgID, inReplyTo, threadID,
		sizeBytes, categoryOverride,
	).Scan(&messageID)
	if err != nil {
		http.Error(w, "failed to insert message metadata: "+err.Error(), http.StatusInternalServerError)
		return
	}

	for _, labelID := range labelIDs {
		_, _ = tx.Exec(ctx, `INSERT INTO message_labels (message_id, label_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, messageID, labelID)
	}

	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "failed to commit message metadata: "+err.Error(), http.StatusInternalServerError)
		return
	}

	auditLog(ctx, conn, orgID, userID, "import_message", "message", messageID, map[string]interface{}{
		"mailbox_id":  mailboxID,
		"message_seq": messageSeq,
		"folder":      folder,
		"sender":      sender,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":            "imported",
		"message_id":        messageID,
		"message_seq":       messageSeq,
		"storage_object_id": storageObjectID,
	})
}

func messageItemHandler(w http.ResponseWriter, r *http.Request) {
	messageID := r.PathValue("message_id")
	if messageID == "trash" {
		emptyTrashHandler(w, r)
		return
	}
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, err := uuid.Parse(messageID); err != nil {
		http.Error(w, "invalid message_id UUID", http.StatusBadRequest)
		return
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close(ctx)

	userID, _, mailboxOrgID, mailboxID, ok := resolveDraftMailbox(w, r, conn, ctx)
	if !ok {
		return
	}

	var storageObjectID string
	var folder string
	err = conn.QueryRow(ctx, `SELECT COALESCE(storage_object_id, ''), COALESCE(folder, 'inbox') FROM message_metadata WHERE id=$1 AND mailbox_id=$2`, messageID, mailboxID).Scan(&storageObjectID, &folder)
	if err == nil {
		_, _ = conn.Exec(ctx, `DELETE FROM attachments WHERE mailbox_id=$1 AND message_id=$2`, mailboxID, messageID)
		_, _ = conn.Exec(ctx, `DELETE FROM message_labels WHERE message_id=$1`, messageID)
		_, _ = conn.Exec(ctx, `DELETE FROM masked_alias_reply_map WHERE message_id=$1`, messageID)
		_, err = conn.Exec(ctx, `DELETE FROM message_metadata WHERE id=$1 AND mailbox_id=$2`, messageID, mailboxID)
		if err != nil {
			http.Error(w, "failed to delete message", http.StatusInternalServerError)
			return
		}

		if storageObjectID != "" && !strings.HasPrefix(storageObjectID, "local") {
			delPayload, _ := json.Marshal(map[string]string{
				"object_key": storageObjectID,
				"mailbox_id": mailboxID,
			})
			delReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, storageWorkerURL()+"/api/delete", bytes.NewReader(delPayload))
			if delReq != nil {
				delReq.Header.Set("Content-Type", "application/json")
				setStorageInternalAuth(delReq)
				setStorageCapabilityAuth(delReq, "delete", userID, mailboxID, "mailboxes/"+mailboxID+"/")
				_, _ = (&http.Client{Timeout: 5 * time.Second}).Do(delReq)
			}
		}

		auditLog(ctx, conn, mailboxOrgID, userID, "message_delete_permanent", "message", messageID, map[string]interface{}{"mailbox_id": mailboxID, "folder": folder})
		publishMailboxEvent(ctx, MailboxEvent{
			Type:        "message.deleted",
			MailboxID:   mailboxID,
			Folder:      folder,
			MessageID:   messageID,
			UnreadDelta: 0,
		})
		w.WriteHeader(http.StatusNoContent)
		return
	} else if err != pgx.ErrNoRows {
		http.Error(w, "failed to query message", http.StatusInternalServerError)
		return
	}

	// Check drafts table
	var draftFolder string
	err = conn.QueryRow(ctx, `DELETE FROM drafts WHERE id=$1 AND mailbox_id=$2 RETURNING COALESCE(folder, 'drafts')`, messageID, mailboxID).Scan(&draftFolder)
	if err == nil {
		auditLog(ctx, conn, mailboxOrgID, userID, "draft_delete_permanent", "draft", messageID, map[string]interface{}{"mailbox_id": mailboxID, "folder": draftFolder})
		publishMailboxEvent(ctx, MailboxEvent{
			Type:        "message.deleted",
			MailboxID:   mailboxID,
			Folder:      draftFolder,
			MessageID:   messageID,
			UnreadDelta: 0,
		})
		w.WriteHeader(http.StatusNoContent)
		return
	} else if err == pgx.ErrNoRows {
		http.Error(w, "message not found", http.StatusNotFound)
		return
	} else {
		http.Error(w, "failed to delete draft", http.StatusInternalServerError)
		return
	}
}

func emptyTrashHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://byos:byos_dev_password@localhost:5432/byos?sslmode=disable"
	}
	ctx := r.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		http.Error(w, "Database connection failed", http.StatusInternalServerError)
		return
	}
	defer conn.Close(ctx)

	userID, _, mailboxOrgID, mailboxID, ok := resolveDraftMailbox(w, r, conn, ctx)
	if !ok {
		return
	}

	rows, err := conn.Query(ctx, `SELECT id::text, COALESCE(storage_object_id, '') FROM message_metadata WHERE mailbox_id=$1 AND folder='trash'`, mailboxID)
	var msgIDs []string
	var storageKeys []string
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var mID, sKey string
			if err := rows.Scan(&mID, &sKey); err == nil {
				msgIDs = append(msgIDs, mID)
				if sKey != "" && !strings.HasPrefix(sKey, "local") {
					storageKeys = append(storageKeys, sKey)
				}
			}
		}
	}

	if len(msgIDs) > 0 {
		_, _ = conn.Exec(ctx, `DELETE FROM attachments WHERE mailbox_id=$1 AND message_id = ANY($2)`, mailboxID, msgIDs)
		_, _ = conn.Exec(ctx, `DELETE FROM message_labels WHERE message_id = ANY($1)`, msgIDs)
		_, _ = conn.Exec(ctx, `DELETE FROM masked_alias_reply_map WHERE message_id = ANY($1)`, msgIDs)
	}

	tagMsg, _ := conn.Exec(ctx, `DELETE FROM message_metadata WHERE mailbox_id=$1 AND folder='trash'`, mailboxID)
	tagDraft, _ := conn.Exec(ctx, `DELETE FROM drafts WHERE mailbox_id=$1 AND folder='trash'`, mailboxID)
	deletedCount := tagMsg.RowsAffected() + tagDraft.RowsAffected()

	for _, key := range storageKeys {
		delPayload, _ := json.Marshal(map[string]string{
			"object_key": key,
			"mailbox_id": mailboxID,
		})
		delReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, storageWorkerURL()+"/api/delete", bytes.NewReader(delPayload))
		if delReq != nil {
			delReq.Header.Set("Content-Type", "application/json")
			setStorageInternalAuth(delReq)
			setStorageCapabilityAuth(delReq, "delete", userID, mailboxID, "mailboxes/"+mailboxID+"/")
			_, _ = (&http.Client{Timeout: 5 * time.Second}).Do(delReq)
		}
	}

	auditLog(ctx, conn, mailboxOrgID, userID, "empty_trash", "mailbox", mailboxID, map[string]interface{}{"deleted_count": deletedCount})
	publishMailboxEvent(ctx, MailboxEvent{
		Type:        "message.deleted",
		MailboxID:   mailboxID,
		Folder:      "trash",
		UnreadDelta: 0,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":        "ok",
		"deleted_count": deletedCount,
	})
}

