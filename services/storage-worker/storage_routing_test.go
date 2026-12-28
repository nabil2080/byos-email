package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
)

type routingTestStorage struct {
	calls atomic.Int64
	err   error
}

func (s *routingTestStorage) PutObject(context.Context, string, string, io.Reader, int64) error {
	s.calls.Add(1)
	return s.err
}
func (s *routingTestStorage) GetObject(context.Context, string, string) (io.ReadCloser, error) {
	s.calls.Add(1)
	if s.err != nil {
		return nil, s.err
	}
	return io.NopCloser(bytes.NewReader(nil)), nil
}
func (s *routingTestStorage) DeleteObject(context.Context, string, string) error {
	s.calls.Add(1)
	return s.err
}
func (s *routingTestStorage) HeadObject(context.Context, string, string) (ObjectInfo, error) {
	s.calls.Add(1)
	return ObjectInfo{}, s.err
}
func (s *routingTestStorage) ListObjects(context.Context, string, string) ([]ObjectInfo, error) {
	s.calls.Add(1)
	return nil, s.err
}
func (*routingTestStorage) TestConnection(context.Context) error { return nil }

func configureTestStorageRouting(t *testing.T, worker *StorageWorker, adapter Storage, bucket string) {
	t.Helper()
	dek := bytes.Repeat([]byte{0x42}, 32)
	dekPath := filepath.Join(t.TempDir(), "storage-dek")
	if err := os.WriteFile(dekPath, []byte(base64.StdEncoding.EncodeToString(dek)), 0600); err != nil {
		t.Fatalf("write temporary test DEK: %v", err)
	}
	t.Setenv("STORAGE_DEK_FILE", dekPath)
	providerConfig, err := json.Marshal(map[string]string{
		"root":   filepath.Join(t.TempDir(), "assigned-storage"),
		"bucket": bucket,
	})
	if err != nil {
		t.Fatalf("marshal test provider config: %v", err)
	}
	ciphertext, err := encryptWithDEK(providerConfig, dek)
	if err != nil {
		t.Fatalf("encrypt test provider config: %v", err)
	}
	connectionConfig, err := json.Marshal(map[string]string{"ciphertext": ciphertext})
	if err != nil {
		t.Fatalf("marshal encrypted test provider config: %v", err)
	}
	worker.routeLookup = func(_ context.Context, _ string) (mailboxStorageRoute, error) {
		return mailboxStorageRoute{
			MailboxOrgID:     "test-org",
			MappingStatus:    "active",
			ConnectionOrgID:  "test-org",
			ConnectionStatus: "active",
			ConnectionActive: true,
			Provider:         "google_drive_mock",
			ConfigBytes:      connectionConfig,
			Encrypted:        true,
			BucketName:       bucket,
		}, nil
	}
	worker.storageFactory = func(string, map[string]interface{}) (Storage, error) {
		return adapter, nil
	}
}

func TestStorageRoutingRejectsLookupAndAssignmentFailuresWithoutAdapterCall(t *testing.T) {
	t.Setenv("STORAGE_WORKER_INTERNAL_KEY", "routing-test-key")
	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", testCapPublicKeysJSON())
	const mailboxID = "550e8400-e29b-41d4-a716-446655440000"
	const otherMailboxID = "660e8400-e29b-41d4-a716-446655440001"

	tests := []struct {
		name     string
		lookup   func(context.Context, string) (mailboxStorageRoute, error)
		wantCode string
	}{
		{name: "database failure", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			return mailboxStorageRoute{}, errors.New("db down")
		}, wantCode: "storage_routing_unavailable"},
		{name: "query timeout", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			return mailboxStorageRoute{}, context.DeadlineExceeded
		}, wantCode: "storage_routing_unavailable"},
		{name: "missing mapping", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			return mailboxStorageRoute{}, pgx.ErrNoRows
		}, wantCode: "storage_not_configured"},
		{name: "invalid connection", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			r := activeTestRoute()
			r.ConnectionOrgID = ""
			return r, nil
		}, wantCode: "storage_assignment_invalid"},
		{name: "cross organization", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			r := activeTestRoute()
			r.ConnectionOrgID = "other-org"
			return r, nil
		}, wantCode: "storage_assignment_invalid"},
		{name: "connection assigned to another mailbox", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			r := activeTestRoute()
			r.ConnectionMailboxID = otherMailboxID
			return r, nil
		}, wantCode: "storage_assignment_invalid"},
		{name: "pending mapping", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			r := activeTestRoute()
			r.MappingStatus = "pending"
			return r, nil
		}, wantCode: "storage_disconnected"},
		{name: "unknown mapping status", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			r := activeTestRoute()
			r.MappingStatus = "future"
			return r, nil
		}, wantCode: "storage_disconnected"},
		{name: "pending connection", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			r := activeTestRoute()
			r.ConnectionStatus = "pending"
			return r, nil
		}, wantCode: "storage_disconnected"},
		{name: "disabled connection", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			r := activeTestRoute()
			r.ConnectionActive = false
			return r, nil
		}, wantCode: "storage_disconnected"},
		{name: "revoked connection", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			r := activeTestRoute()
			r.ConnectionStatus = "revoked"
			return r, nil
		}, wantCode: "storage_disconnected"},
		{name: "unknown connection status", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			r := activeTestRoute()
			r.ConnectionStatus = "future"
			return r, nil
		}, wantCode: "storage_disconnected"},
		{name: "deleted connection", lookup: func(context.Context, string) (mailboxStorageRoute, error) {
			r := activeTestRoute()
			r.ConnectionStatus = "deleted"
			return r, nil
		}, wantCode: "storage_disconnected"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adapter := &routingTestStorage{}
			worker := &StorageWorker{routeLookup: tt.lookup, platformStorage: adapter}
			configureTestStorageRouting(t, worker, adapter, "assigned-bucket")
			worker.routeLookup = tt.lookup
			rec := doStore(t, worker, mailboxID, "mailboxes/"+mailboxID+"/message.enc", []byte("ciphertext"), "routing-test-key")
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("status=%d, want 503; body=%s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tt.wantCode) {
				t.Fatalf("response code missing %q: %s", tt.wantCode, rec.Body.String())
			}
			if got := adapter.calls.Load(); got != 0 {
				t.Fatalf("storage adapter calls=%d, want 0", got)
			}
		})
	}
}

func TestStorageRoutingAllowsOnlyExplicitSameOrganizationAssignments(t *testing.T) {
	t.Setenv("STORAGE_WORKER_INTERNAL_KEY", "routing-test-key")
	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", testCapPublicKeysJSON())
	const mailboxID = "550e8400-e29b-41d4-a716-446655440000"

	for _, tt := range []struct {
		name              string
		connectionMailbox string
	}{
		{name: "individual mailbox connection", connectionMailbox: mailboxID},
		{name: "explicitly mapped company shared connection", connectionMailbox: ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			adapter := &routingTestStorage{}
			worker := &StorageWorker{}
			configureTestStorageRouting(t, worker, adapter, "assigned-bucket")
			priorLookup := worker.routeLookup
			worker.routeLookup = func(ctx context.Context, id string) (mailboxStorageRoute, error) {
				route, err := priorLookup(ctx, id)
				route.ConnectionMailboxID = tt.connectionMailbox
				return route, err
			}
			rec := doStore(t, worker, mailboxID, "mailboxes/"+mailboxID+"/message.enc", []byte("ciphertext"), "routing-test-key")
			if rec.Code != http.StatusOK {
				t.Fatalf("status=%d, want 200; body=%s", rec.Code, rec.Body.String())
			}
			if got := adapter.calls.Load(); got != 1 {
				t.Fatalf("storage adapter calls=%d, want 1", got)
			}
		})
	}
}

func TestStorageRoutingDoesNotInheritGlobalProviderConfiguration(t *testing.T) {
	t.Setenv("BYOS_ENV", "development")
	t.Setenv("MINIO_ENDPOINT", "global-endpoint.invalid")
	t.Setenv("MINIO_ACCESS_KEY", "global-access")
	t.Setenv("MINIO_SECRET_KEY", "global-secret")
	t.Setenv("MINIO_BUCKET", "global-bucket")
	t.Setenv("BYOS_GOOGLE_DRIVE_MOCK_ROOT", filepath.Join(t.TempDir(), "global-root"))

	cases := []struct {
		name   string
		config map[string]interface{}
	}{
		{name: "missing endpoint", config: map[string]interface{}{"bucket": "explicit-bucket", "access_key": "a", "secret_key": "s"}},
		{name: "missing bucket", config: map[string]interface{}{"endpoint": "localhost:9000", "access_key": "a", "secret_key": "s"}},
		{name: "missing access key", config: map[string]interface{}{"endpoint": "localhost:9000", "bucket": "explicit-bucket", "secret_key": "s"}},
		{name: "missing secret key", config: map[string]interface{}{"endpoint": "localhost:9000", "bucket": "explicit-bucket", "access_key": "a"}},
		{name: "missing mock root", config: map[string]interface{}{"bucket": "explicit-bucket"}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			provider := "s3"
			if tt.name == "missing mock root" {
				provider = "google_drive_mock"
			}
			if _, err := storageFromConfig(provider, tt.config); err == nil {
				t.Fatal("incomplete provider configuration was accepted")
			} else if strings.Contains(err.Error(), "global-") {
				t.Fatalf("error contains global configuration marker: %v", err)
			}
		})
	}
	if _, err := storageFromConfig("google_drive", map[string]interface{}{"bucket": "explicit-bucket"}); err == nil {
		t.Fatal("missing Google Drive token/folder was accepted")
	}
}

func TestStorageRoutingDecryptionAndProviderFailuresDoNotSelectAnotherAdapter(t *testing.T) {
	t.Setenv("STORAGE_WORKER_INTERNAL_KEY", "routing-test-key")
	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", testCapPublicKeysJSON())
	const mailboxID = "550e8400-e29b-41d4-a716-446655440000"

	adapter := &routingTestStorage{}
	platform := &routingTestStorage{}
	worker := &StorageWorker{platformStorage: platform}
	configureTestStorageRouting(t, worker, adapter, "assigned-bucket")
	priorLookup := worker.routeLookup
	worker.routeLookup = func(ctx context.Context, id string) (mailboxStorageRoute, error) {
		route, err := priorLookup(ctx, id)
		if err == nil {
			route.ConfigBytes = []byte(`{"ciphertext":"not-valid-base64"}`)
		}
		return route, err
	}
	rec := doStore(t, worker, mailboxID, "mailboxes/"+mailboxID+"/bad-dek.enc", []byte("ciphertext"), "routing-test-key")
	if rec.Code != http.StatusServiceUnavailable || adapter.calls.Load() != 0 || platform.calls.Load() != 0 {
		t.Fatalf("decryption failure status=%d adapter=%d platform=%d", rec.Code, adapter.calls.Load(), platform.calls.Load())
	}

	providerFailure := errors.New("provider unavailable")
	adapter = &routingTestStorage{err: providerFailure}
	worker = &StorageWorker{platformStorage: platform}
	configureTestStorageRouting(t, worker, adapter, "assigned-bucket")
	rec = doStore(t, worker, mailboxID, "mailboxes/"+mailboxID+"/provider-failure.enc", []byte("ciphertext"), "routing-test-key")
	if rec.Code != http.StatusBadGateway || adapter.calls.Load() != 1 || platform.calls.Load() != 0 {
		t.Fatalf("provider failure status=%d adapter=%d platform=%d", rec.Code, adapter.calls.Load(), platform.calls.Load())
	}
}

func TestStorageWorkerDatabaseURLRequiresSecretFile(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://must-not-be-used")
	t.Setenv("DATABASE_URL_FILE", "")
	if _, err := loadStorageWorkerDatabaseURL(); err == nil || !strings.Contains(err.Error(), "DATABASE_URL_FILE is required") {
		t.Fatalf("direct DATABASE_URL was accepted without a secret file")
	}

	secretPath := filepath.Join(t.TempDir(), "database-url")
	if err := os.WriteFile(secretPath, []byte(" postgres://storage_worker_login:test-only@db.example/byos \n"), 0600); err != nil {
		t.Fatalf("write test database URL file: %v", err)
	}
	t.Setenv("DATABASE_URL_FILE", secretPath)
	got, err := loadStorageWorkerDatabaseURL()
	if err != nil || got != "postgres://storage_worker_login:test-only@db.example/byos" {
		t.Fatalf("secret-file URL load returned unexpected result (err=%v)", err)
	}

	for name, contents := range map[string]string{
		"malformed URL":        "not a postgres URL",
		"wrong role":           "postgres://byos:test-only@db.example/byos",
		"missing database":     "postgres://storage_worker_login:test-only@db.example/",
		"missing URL username": "postgres://db.example/byos",
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(secretPath, []byte(contents), 0600); err != nil {
				t.Fatalf("write test database URL file: %v", err)
			}
			if _, err := loadStorageWorkerDatabaseURL(); err == nil || strings.Contains(err.Error(), "test-only") {
				t.Fatalf("invalid or non-dedicated database URL was accepted or exposed: %v", err)
			}
		})
	}

	if err := os.WriteFile(secretPath, []byte(" \n\t"), 0600); err != nil {
		t.Fatalf("write empty test database URL file: %v", err)
	}
	if _, err := loadStorageWorkerDatabaseURL(); err == nil {
		t.Fatalf("empty secret file was accepted")
	}

	t.Setenv("DATABASE_URL_FILE", filepath.Join(t.TempDir(), "missing"))
	if _, err := loadStorageWorkerDatabaseURL(); err == nil || strings.Contains(err.Error(), "test-role") {
		t.Fatalf("missing secret file was not rejected with a sanitized error")
	}
}

func activeTestRoute() mailboxStorageRoute {
	return mailboxStorageRoute{
		MailboxOrgID: "test-org", MappingStatus: "active", ConnectionOrgID: "test-org",
		ConnectionStatus: "active", ConnectionActive: true, Provider: "google_drive_mock",
		Encrypted: true, BucketName: "assigned-bucket",
	}
}
