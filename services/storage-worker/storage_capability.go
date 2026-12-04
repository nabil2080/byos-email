package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	StorageCapabilityHeader   = "X-Storage-Capability"
	StorageCapabilityAudience = "storage-worker"
	MaxCapabilityTTLSeconds   = 300
	ClockSkewSeconds          = 10
)

type StorageCapabilityClaims struct {
	V         int    `json:"v"`
	JTI       string `json:"jti"`
	Iss       string `json:"iss"`
	Aud       string `json:"aud"`
	Sub       string `json:"sub,omitempty"`
	MailboxID string `json:"mailbox_id"`
	Op        string `json:"op"`
	Prefix    string `json:"prefix"`
	Iat       int64  `json:"iat"`
	Exp       int64  `json:"exp"`
}

var issuerAllowedOps = map[string]map[string]bool{
	"api": {
		"store":           true,
		"retrieve":        true,
		"retrieve_stream": true,
		"delete":          true,
		"list":            true,
		"head":            true,
		"system:migrate":  true,
	},
	"mail-router": {
		"store": true,
	},
}

type capabilityReplayCache struct {
	mu   sync.Mutex
	seen map[string]int64
}

func (c *capabilityReplayCache) checkAndRecord(key string, exp int64, now int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen == nil {
		c.seen = make(map[string]int64)
	}
	if len(c.seen) > 10000 {
		for k, v := range c.seen {
			if v+ClockSkewSeconds < now {
				delete(c.seen, k)
			}
		}
	}
	if prevExp, exists := c.seen[key]; exists && prevExp+ClockSkewSeconds >= now {
		return false
	}
	c.seen[key] = exp
	return true
}

var globalCapabilityReplayCache = &capabilityReplayCache{}

func isStorageCapabilityRequired() bool {
	if !strings.EqualFold(strings.TrimSpace(os.Getenv("BYOS_ENV")), "development") {
		return true
	}
	v := strings.TrimSpace(os.Getenv("STORAGE_CAPABILITY_REQUIRED"))
	if b, err := strconv.ParseBool(v); err == nil {
		return b
	}
	return strings.EqualFold(v, "yes")
}

func decodeStrictJSONStringMap(raw string) (map[string]string, error) {
	dec := json.NewDecoder(strings.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil, errors.New("expected JSON object")
	}
	out := make(map[string]string)
	for dec.More() {
		kTok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, ok := kTok.(string)
		if !ok {
			return nil, errors.New("expected string issuer key")
		}
		cleanKey := strings.TrimSpace(key)
		if cleanKey == "" {
			return nil, errors.New("empty issuer key")
		}
		if _, dup := out[cleanKey]; dup {
			return nil, fmt.Errorf("duplicate issuer key: %s", cleanKey)
		}
		var val string
		if err := dec.Decode(&val); err != nil {
			return nil, err
		}
		out[cleanKey] = val
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	return out, nil
}

func loadStorageCapabilityPublicKeys() (map[string]ed25519.PublicKey, error) {
	raw := strings.TrimSpace(os.Getenv("STORAGE_CAPABILITY_PUBLIC_KEYS"))
	if raw == "" {
		path := strings.TrimSpace(os.Getenv("STORAGE_CAPABILITY_PUBLIC_KEYS_FILE"))
		if path == "" {
			path = "/run/secrets/storage_capability_public_keys.json"
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		raw = strings.TrimSpace(string(b))
	}
	if raw == "" {
		return nil, errors.New("empty storage capability public keys")
	}
	encoded, err := decodeStrictJSONStringMap(raw)
	if err != nil {
		return nil, err
	}
	keys := make(map[string]ed25519.PublicKey, len(encoded))
	for iss, b64 := range encoded {
		if _, supported := issuerAllowedOps[iss]; !supported {
			return nil, fmt.Errorf("unsupported capability issuer: %s", iss)
		}
		pkBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
		if err != nil {
			pkBytes, err = base64.RawURLEncoding.DecodeString(strings.TrimSpace(b64))
			if err != nil {
				return nil, errors.New("invalid ed25519 public key encoding")
			}
		}
		if len(pkBytes) != ed25519.PublicKeySize {
			return nil, errors.New("invalid ed25519 public key length")
		}
		if bytes.Equal(pkBytes, make([]byte, ed25519.PublicKeySize)) {
			return nil, errors.New("all-zero ed25519 public key rejected")
		}
		keys[iss] = ed25519.PublicKey(pkBytes)
	}
	if len(keys) == 0 {
		return nil, errors.New("no storage capability public keys configured")
	}
	return keys, nil
}

func ValidateStorageCapabilityStartup() error {
	keys, err := loadStorageCapabilityPublicKeys()
	if err != nil {
		if isStorageCapabilityRequired() {
			return fmt.Errorf("storage capability public keys required: %w", err)
		}
		return nil
	}
	if len(keys) == 0 && isStorageCapabilityRequired() {
		return errors.New("storage capability public keys required")
	}
	return nil
}

func verifyStorageCapabilityAt(token, expectedOp, expectedMailboxID, targetKeyOrPrefix string, now int64) (*StorageCapabilityClaims, int, string) {
	keys, err := loadStorageCapabilityPublicKeys()
	if err != nil {
		return nil, http.StatusServiceUnavailable, "storage capability verification not configured"
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, http.StatusUnauthorized, "missing X-Storage-Capability"
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, http.StatusUnauthorized, "malformed storage capability token"
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, http.StatusUnauthorized, "invalid capability payload encoding"
	}
	sigBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		return nil, http.StatusUnauthorized, "invalid capability signature encoding"
	}
	var claims StorageCapabilityClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, http.StatusUnauthorized, "invalid capability claims JSON"
	}
	pubKey, ok := keys[claims.Iss]
	if !ok {
		return nil, http.StatusForbidden, "unauthorized capability issuer"
	}
	if !ed25519.Verify(pubKey, []byte(parts[0]), sigBytes) {
		return nil, http.StatusUnauthorized, "invalid capability signature"
	}
	if claims.V != 1 {
		return nil, http.StatusForbidden, "unsupported capability version"
	}
	if claims.Aud != StorageCapabilityAudience {
		return nil, http.StatusForbidden, "invalid capability audience"
	}
	if claims.Iat <= 0 || claims.Exp <= claims.Iat {
		return nil, http.StatusUnauthorized, "invalid capability timestamps"
	}
	if claims.Exp-claims.Iat > MaxCapabilityTTLSeconds {
		return nil, http.StatusForbidden, "capability TTL exceeds maximum"
	}
	if now > claims.Exp {
		return nil, http.StatusUnauthorized, "expired capability"
	}
	if claims.Iat > now+ClockSkewSeconds {
		return nil, http.StatusUnauthorized, "capability issued in the future"
	}
	if claims.Op != expectedOp {
		return nil, http.StatusForbidden, "capability operation mismatch"
	}
	allowedOps, ok := issuerAllowedOps[claims.Iss]
	if !ok || !allowedOps[claims.Op] {
		return nil, http.StatusForbidden, "issuer not authorized for operation"
	}
	if expectedOp == "system:migrate" {
		if claims.MailboxID != "" {
			return nil, http.StatusForbidden, "system capability must not bind mailbox_id"
		}
		if claims.Prefix != targetKeyOrPrefix {
			return nil, http.StatusForbidden, "system capability prefix mismatch"
		}
	} else {
		if claims.MailboxID == "" || claims.MailboxID != expectedMailboxID {
			return nil, http.StatusForbidden, "capability mailbox_id mismatch"
		}
		expectedRoot := "mailboxes/" + expectedMailboxID + "/"
		if !strings.HasPrefix(claims.Prefix, expectedRoot) {
			return nil, http.StatusForbidden, "capability prefix outside mailbox scope"
		}
		if !strings.HasPrefix(targetKeyOrPrefix, claims.Prefix) {
			return nil, http.StatusForbidden, "target outside capability prefix"
		}
	}
	if strings.TrimSpace(claims.JTI) == "" {
		return nil, http.StatusUnauthorized, "missing capability jti"
	}
	replayKey := claims.Iss + ":" + claims.JTI
	if !globalCapabilityReplayCache.checkAndRecord(replayKey, claims.Exp, now) {
		return nil, http.StatusUnauthorized, "capability replay detected"
	}
	return &claims, http.StatusOK, ""
}

func requireStorageCapability(resp http.ResponseWriter, req *http.Request, expectedOp, expectedMailboxID, targetKeyOrPrefix string) bool {
	_, status, msg := verifyStorageCapabilityAt(
		req.Header.Get(StorageCapabilityHeader),
		expectedOp,
		expectedMailboxID,
		targetKeyOrPrefix,
		time.Now().Unix(),
	)
	if status != http.StatusOK {
		http.Error(resp, msg, status)
		return false
	}
	return true
}
