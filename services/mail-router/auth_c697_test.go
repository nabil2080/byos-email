package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestC697_MailRouterSendsCryptoAndStorageInternalKeysAndMailboxID(t *testing.T) {
	var gotCryptoKey string
	cryptoSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCryptoKey = r.Header.Get("X-Internal-Key")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(cryptoEncryptResponse{
			Ciphertext:            "Y2lwaGVydGV4dA==",
			ContentKeyHPKEWrapped: "d3JhcHBlZA==",
			EncryptionIV:          "aXY=",
			BundleHash:            "aGFzaA==",
			EncryptionVersion:     1,
			AADVersion:            1,
			WrappedKeyAlgorithm:   "HPKE-X25519-AES256GCM-v1",
		})
	}))
	defer cryptoSrv.Close()

	var gotStorageKey string
	var gotStorageCap string
	var gotStoreReq storageStoreRequest
	storageSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotStorageKey = r.Header.Get("X-Internal-Key")
		gotStorageCap = r.Header.Get("X-Storage-Capability")
		_ = json.NewDecoder(r.Body).Decode(&gotStoreReq)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "stored"})
	}))
	defer storageSrv.Close()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("ed25519 keygen: %v", err)
	}
	_ = pub
	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY", base64.StdEncoding.EncodeToString(priv.Seed()))

	keyFile := filepath.Join(t.TempDir(), "crypto_internal_key")
	if err := os.WriteFile(keyFile, []byte("c697-mail-router-crypto-key\n"), 0600); err != nil {
		t.Fatalf("write key file: %v", err)
	}
	t.Setenv("CRYPTO_WORKER_INTERNAL_KEY", "")
	t.Setenv("CRYPTO_WORKER_INTERNAL_KEY_FILE", keyFile)

	app := &App{
		cfg: Config{
			CryptoWorkerURL:    cryptoSrv.URL,
			CryptoInternalKey:  loadCryptoInternalKey(),
			StorageWorkerURL:   storageSrv.URL,
			StorageInternalKey: "c697-mail-router-storage-key",
		},
		httpClient: &http.Client{},
	}

	route := mailboxRoute{
		MailboxID:        "550e8400-e29b-41d4-a716-446655440000",
		MailboxPK:        make([]byte, 32),
		MailboxSKVersion: 1,
	}
	if _, err := app.encryptMessage(context.Background(), route, 1, "mailboxes/"+route.MailboxID+"/messages/1", []byte("hello")); err != nil {
		t.Fatalf("encryptMessage: %v", err)
	}
	if gotCryptoKey != "c697-mail-router-crypto-key" {
		t.Fatalf("crypto X-Internal-Key = %q, want %q", gotCryptoKey, "c697-mail-router-crypto-key")
	}

	objKey := "mailboxes/" + route.MailboxID + "/messages/1"
	if err := app.storeCiphertext(context.Background(), objKey, []byte("cipher"), route.MailboxID, 1); err != nil {
		t.Fatalf("storeCiphertext: %v", err)
	}
	if gotStorageKey != "c697-mail-router-storage-key" {
		t.Fatalf("storage X-Internal-Key = %q, want %q", gotStorageKey, "c697-mail-router-storage-key")
	}
	if gotStorageCap == "" {
		t.Fatal("expected X-Storage-Capability header from mail-router")
	}
	if gotStoreReq.MailboxID != route.MailboxID {
		t.Fatalf("storageStoreRequest.MailboxID = %q, want %q", gotStoreReq.MailboxID, route.MailboxID)
	}
	if gotStoreReq.ObjectKey != objKey {
		t.Fatalf("storageStoreRequest.ObjectKey = %q, want %q", gotStoreReq.ObjectKey, objKey)
	}
}

func TestC697_3_MailRouterStartupValidationAndFailClosedStore(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}

	t.Setenv("BYOS_ENV", "production")
	t.Setenv("STORAGE_CAPABILITY_REQUIRED", "false")
	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY", "")
	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY_FILE", "/nonexistent/c697_3/mr_sk")
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("missing signing key in production must fail startup")
	}

	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY", "not-base64!!!")
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("invalid signing key in production must fail startup")
	}

	// storeCiphertext must fail closed without hitting storage-worker when signing fails in required mode
	calledStorage := false
	storageSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calledStorage = true
		w.WriteHeader(http.StatusOK)
	}))
	defer storageSrv.Close()

	app := &App{
		cfg: Config{
			StorageWorkerURL:   storageSrv.URL,
			StorageInternalKey: "key",
		},
		httpClient: &http.Client{},
	}
	mbID := "11111111-1111-4111-8111-111111111111"
	if err := app.storeCiphertext(context.Background(), "mailboxes/"+mbID+"/messages/1", []byte("ct"), mbID, 1); err == nil {
		t.Fatal("expected storeCiphertext to fail closed when capability signing fails")
	}
	if calledStorage {
		t.Fatal("storeCiphertext must not call storage-worker when capability signing fails")
	}

	t.Setenv("STORAGE_CAPABILITY_SIGNING_KEY", base64.StdEncoding.EncodeToString(priv.Seed()))
	if err := ValidateStorageCapabilityStartup(); err != nil {
		t.Fatalf("valid signing key in production failed: %v", err)
	}
}
