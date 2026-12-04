package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestC697_CryptoWorkerInternalKeyLoading(t *testing.T) {
	// 1. Direct env var takes precedence
	t.Setenv("CRYPTO_WORKER_INTERNAL_KEY", "c697-env-key")
	if got := cryptoWorkerInternalKey(); got != "c697-env-key" {
		t.Fatalf("env cryptoWorkerInternalKey = %q, want %q", got, "c697-env-key")
	}

	// 2. File-based secret fallback
	t.Setenv("CRYPTO_WORKER_INTERNAL_KEY", "")
	keyFile := filepath.Join(t.TempDir(), "crypto_worker_internal_key")
	if err := os.WriteFile(keyFile, []byte("c697-file-key\n"), 0600); err != nil {
		t.Fatalf("write key file: %v", err)
	}
	t.Setenv("CRYPTO_WORKER_INTERNAL_KEY_FILE", keyFile)
	if got := cryptoWorkerInternalKey(); got != "c697-file-key" {
		t.Fatalf("file cryptoWorkerInternalKey = %q, want %q", got, "c697-file-key")
	}

	// 3. Attaches X-Internal-Key header on outgoing requests
	req := httptest.NewRequest(http.MethodPost, "http://crypto-worker:8084/v1/encrypt", nil)
	setCryptoInternalAuth(req)
	if got := req.Header.Get("X-Internal-Key"); got != "c697-file-key" {
		t.Fatalf("X-Internal-Key header = %q, want %q", got, "c697-file-key")
	}
}

func TestC697_1_StorageCapabilityMinting(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("ed25519 keygen: %v", err)
	}
	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY", base64.StdEncoding.EncodeToString(priv.Seed()))

	mbID := "11111111-1111-4111-8111-111111111111"
	req := httptest.NewRequest(http.MethodPost, "http://storage-worker:8083/api/retrieve", nil)
	setStorageCapabilityAuth(req, "retrieve", "user-alice", mbID, "mailboxes/"+mbID+"/")
	tok := req.Header.Get("X-Storage-Capability")
	if tok == "" {
		t.Fatal("expected X-Storage-Capability header")
	}
	parts := strings.Split(tok, ".")
	if len(parts) != 2 {
		t.Fatalf("malformed capability token: %q", tok)
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || !ed25519.Verify(pub, []byte(parts[0]), sig) {
		t.Fatal("ed25519 signature verification failed")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	var claims storageCapabilityClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatalf("unmarshal claims: %v", err)
	}
	if claims.Iss != "api" || claims.Aud != "storage-worker" || claims.Op != "retrieve" || claims.MailboxID != mbID {
		t.Fatalf("unexpected capability claims: %+v", claims)
	}
}

func TestC697_3_APIStartupValidationAndFailClosedSigning(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}

	t.Setenv("BYOS_ENV", "production")
	t.Setenv("STORAGE_CAPABILITY_REQUIRED", "false")
	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY", "")
	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY_FILE", "/nonexistent/c697_3/api_sk")
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("missing signing key in production must fail startup")
	}

	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY", "   ")
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("empty signing key in production must fail startup")
	}

	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY", "not-base64!!!")
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("invalid signing key in production must fail startup")
	}

	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY", base64.StdEncoding.EncodeToString(make([]byte, ed25519.SeedSize)))
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("all-zero signing seed in production must fail startup")
	}

	// Signing failure clears any stale header and never emits an unsigned bypass
	req := httptest.NewRequest(http.MethodPost, "http://storage-worker:8083/api/retrieve", nil)
	req.Header.Set("X-Storage-Capability", "stale-header")
	setStorageCapabilityAuth(req, "retrieve", "alice", "11111111-1111-4111-8111-111111111111", "mailboxes/11111111-1111-4111-8111-111111111111/")
	if got := req.Header.Get("X-Storage-Capability"); got != "" {
		t.Fatalf("expected stale header to be cleared on signing failure, got %q", got)
	}

	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY", base64.StdEncoding.EncodeToString(priv.Seed()))
	if err := ValidateStorageCapabilityStartup(); err != nil {
		t.Fatalf("valid signing key in production failed: %v", err)
	}
}
