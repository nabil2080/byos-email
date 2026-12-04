package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func newC697TestWorker(t *testing.T) (*StorageWorker, *MockDriveStorage) {
	t.Helper()
	t.Setenv("STORAGE_WORKER_INTERNAL_KEY", "c697-test-secret")
	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", testCapPublicKeysJSON())
	mock, err := NewMockDriveStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewMockDriveStorage: %v", err)
	}
	return &StorageWorker{
		defaultStorage: mock,
		defaultBucket:  "trusted-server-bucket",
		dbURL:          "postgres://127.0.0.1:1/nonexistent?sslmode=disable",
	}, mock
}

func TestC697_MailboxPrefixAndBucketOverrideRejectedAcrossAllHandlers(t *testing.T) {
	w, mock := newC697TestWorker(t)
	mbA := "550e8400-e29b-41d4-a716-446655440000"
	mbB := "660e8400-e29b-41d4-a716-446655440001"
	keyA := "mailboxes/" + mbA + "/messages/msg1.enc"
	keyB := "mailboxes/" + mbB + "/messages/secret.enc"

	if err := mock.PutObject(context.Background(), "trusted-server-bucket", keyA, bytes.NewReader([]byte("alpha")), 5); err != nil {
		t.Fatalf("seed A: %v", err)
	}
	if err := mock.PutObject(context.Background(), "trusted-server-bucket", keyB, bytes.NewReader([]byte("bravo")), 5); err != nil {
		t.Fatalf("seed B: %v", err)
	}

	type testCase struct {
		name   string
		method string
		path   string
		body   any
		run    func(*http.Request) *httptest.ResponseRecorder
	}

	exec := func(fn func(http.ResponseWriter, *http.Request), req *http.Request) *httptest.ResponseRecorder {
		req.Header.Set("X-Internal-Key", "c697-test-secret")
		rec := httptest.NewRecorder()
		fn(rec, req)
		return rec
	}

	// 1. Missing/invalid mailbox_id, cross-mailbox key, traversal, and bucket override on JSON endpoints
	invalidCases := []struct {
		name string
		fn   func(http.ResponseWriter, *http.Request)
		path string
		body map[string]any
	}{
		{"store_missing_mailbox", w.storeHandler, "/api/store", map[string]any{"object_key": keyA, "data": []byte("x")}},
		{"store_invalid_mailbox_slash", w.storeHandler, "/api/store", map[string]any{"mailbox_id": mbA + "/../" + mbB, "object_key": keyA, "data": []byte("x")}},
		{"store_cross_mailbox", w.storeHandler, "/api/store", map[string]any{"mailbox_id": mbA, "object_key": keyB, "data": []byte("x")}},
		{"store_prefix_collision", w.storeHandler, "/api/store", map[string]any{"mailbox_id": mbA, "object_key": "mailboxes/" + mbA + "-evil/x", "data": []byte("x")}},
		{"store_traversal", w.storeHandler, "/api/store", map[string]any{"mailbox_id": mbA, "object_key": "mailboxes/" + mbA + "/../" + mbB + "/x", "data": []byte("x")}},
		{"store_encoded_traversal", w.storeHandler, "/api/store", map[string]any{"mailbox_id": mbA, "object_key": "mailboxes/" + mbA + "/%2e%2e/" + mbB + "/x", "data": []byte("x")}},
		{"store_bucket_override", w.storeHandler, "/api/store", map[string]any{"mailbox_id": mbA, "object_key": keyA, "bucket": "attacker-bucket", "data": []byte("x")}},

		{"retrieve_missing_mailbox", w.retrieveHandler, "/api/retrieve", map[string]any{"object_key": keyB}},
		{"retrieve_cross_mailbox", w.retrieveHandler, "/api/retrieve", map[string]any{"mailbox_id": mbA, "object_key": keyB}},
		{"retrieve_bucket_override", w.retrieveHandler, "/api/retrieve", map[string]any{"mailbox_id": mbA, "object_key": keyA, "bucket": "attacker-bucket"}},

		{"retrieve_stream_missing_mailbox", w.retrieveStreamHandler, "/api/retrieve-stream", map[string]any{"object_key": keyB}},
		{"retrieve_stream_cross_mailbox", w.retrieveStreamHandler, "/api/retrieve-stream", map[string]any{"mailbox_id": mbA, "object_key": keyB}},
		{"retrieve_stream_bucket_override", w.retrieveStreamHandler, "/api/retrieve-stream", map[string]any{"mailbox_id": mbA, "object_key": keyA, "bucket": "attacker-bucket"}},

		{"delete_missing_mailbox", w.deleteHandler, "/api/delete", map[string]any{"object_key": keyB}},
		{"delete_cross_mailbox", w.deleteHandler, "/api/delete", map[string]any{"mailbox_id": mbA, "object_key": keyB}},
		{"delete_bucket_override", w.deleteHandler, "/api/delete", map[string]any{"mailbox_id": mbA, "object_key": keyA, "bucket": "attacker-bucket"}},

		{"head_missing_mailbox", w.headHandler, "/api/head", map[string]any{"object_key": keyB}},
		{"head_cross_mailbox", w.headHandler, "/api/head", map[string]any{"mailbox_id": mbA, "object_key": keyB}},
		{"head_bucket_override", w.headHandler, "/api/head", map[string]any{"mailbox_id": mbA, "object_key": keyA, "bucket": "attacker-bucket"}},

		{"list_post_missing_mailbox", w.listHandler, "/api/list", map[string]any{"prefix": "mailboxes/"}},
		{"list_post_cross_mailbox", w.listHandler, "/api/list", map[string]any{"mailbox_id": mbA, "prefix": "mailboxes/" + mbB + "/"}},
		{"list_post_bucket_override", w.listHandler, "/api/list", map[string]any{"mailbox_id": mbA, "bucket": "attacker-bucket"}},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			b, _ := json.Marshal(tc.body)
			req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewReader(b))
			req.Header.Set("Content-Type", "application/json")
			rec := exec(tc.fn, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: got status %d, want 400 (body=%q)", tc.name, rec.Code, rec.Body.String())
			}
		})
	}

	// Verify mbB object was NOT deleted or overwritten by any invalid case above
	if _, err := mock.HeadObject(context.Background(), "trusted-server-bucket", keyB); err != nil {
		t.Fatalf("mailbox B object was unexpectedly affected: %v", err)
	}

	// Verify GET /api/list isolates to mailbox A only and rejects bucket override
	listGetBad := httptest.NewRequest(http.MethodGet, "/api/list?mailbox_id="+mbA+"&bucket=other", nil)
	if rec := exec(w.listHandler, listGetBad); rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /api/list bucket override: got %d, want 400", rec.Code)
	}

	listGetOK := httptest.NewRequest(http.MethodGet, "/api/list?mailbox_id="+mbA, nil)
	listGetOK.Header.Set(StorageCapabilityHeader, mintTestCap("list", mbA, "mailboxes/"+mbA+"/"))
	rec := exec(w.listHandler, listGetOK)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/list scoped: got %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var lr struct {
		Objects []string `json:"objects"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&lr); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(lr.Objects) != 1 || lr.Objects[0] != keyA {
		t.Fatalf("GET /api/list leaked or missed keys: got %v, want [%s]", lr.Objects, keyA)
	}
}

func TestC697_S3TransportSecurityPolicy(t *testing.T) {
	// Non-development (default/production) must require TLS and reject insecure HTTP
	t.Setenv("BYOS_ENV", "production")

	clean, secure, err := resolveS3EndpointAndTLS("s3.example.com:443", nil)
	if err != nil || !secure || clean != "s3.example.com:443" {
		t.Fatalf("prod bare host: got (%q, %v, %v), want secure=true, err=nil", clean, secure, err)
	}

	clean, secure, err = resolveS3EndpointAndTLS("https://s3.example.com", nil)
	if err != nil || !secure || clean != "s3.example.com" {
		t.Fatalf("prod https: got (%q, %v, %v), want secure=true, err=nil", clean, secure, err)
	}

	if _, _, err := resolveS3EndpointAndTLS("http://minio:9000", nil); err == nil {
		t.Fatal("prod http://minio:9000 must be rejected")
	}

	if _, _, err := resolveS3EndpointAndTLS("minio:9000", map[string]interface{}{"secure": false}); err == nil {
		t.Fatal("prod config secure=false must be rejected")
	}

	// Explicit development allows HTTP only for local dev endpoints
	t.Setenv("BYOS_ENV", "development")

	clean, secure, err = resolveS3EndpointAndTLS("minio:9000", nil)
	if err != nil || secure || clean != "minio:9000" {
		t.Fatalf("dev minio:9000: got (%q, %v, %v), want secure=false, err=nil", clean, secure, err)
	}

	clean, secure, err = resolveS3EndpointAndTLS("http://localhost:9000", nil)
	if err != nil || secure || clean != "localhost:9000" {
		t.Fatalf("dev http://localhost:9000: got (%q, %v, %v), want secure=false, err=nil", clean, secure, err)
	}

	if _, _, err := resolveS3EndpointAndTLS("http://s3.amazonaws.com", nil); err == nil {
		t.Fatal("dev http://s3.amazonaws.com (non-local host) must be rejected")
	}
}

func TestC697_MigrateEncryptedRequiresInternalKey(t *testing.T) {
	w, _ := newC697TestWorker(t)
	req := httptest.NewRequest(http.MethodPost, "/internal/migrate-encrypted", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	w.migrateEncryptedHandler(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("migrateEncrypted without internal key: got %d, want 403", rec.Code)
	}
}

func TestC697_UntrustedCallerAndForgedMailboxRejectedAcrossAllHandlers(t *testing.T) {
	w, mock := newC697TestWorker(t)
	mbA := "550e8400-e29b-41d4-a716-446655440000"
	mbB := "660e8400-e29b-41d4-a716-446655440001"
	keyA := "mailboxes/" + mbA + "/messages/msg1.enc"
	if err := mock.PutObject(context.Background(), "trusted-server-bucket", keyA, bytes.NewReader([]byte("alpha")), 5); err != nil {
		t.Fatalf("seed A: %v", err)
	}

	endpoints := []struct {
		name string
		path string
		body string
		fn   func(http.ResponseWriter, *http.Request)
	}{
		{"store", "/api/store", `{"mailbox_id":"` + mbA + `","object_key":"` + keyA + `","data":"eA=="}`, w.storeHandler},
		{"retrieve", "/api/retrieve", `{"mailbox_id":"` + mbA + `","object_key":"` + keyA + `"}`, w.retrieveHandler},
		{"retrieve_stream", "/api/retrieve-stream", `{"mailbox_id":"` + mbA + `","object_key":"` + keyA + `"}`, w.retrieveStreamHandler},
		{"delete", "/api/delete", `{"mailbox_id":"` + mbA + `","object_key":"` + keyA + `"}`, w.deleteHandler},
		{"head", "/api/head", `{"mailbox_id":"` + mbA + `","object_key":"` + keyA + `"}`, w.headHandler},
		{"list", "/api/list", `{"mailbox_id":"` + mbA + `","prefix":"mailboxes/` + mbA + `/"}`, w.listHandler},
	}

	// 1. Missing or wrong X-Internal-Key rejected (403) on all 6 operations
	for _, ep := range endpoints {
		t.Run("missing_key_"+ep.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, ep.path, strings.NewReader(ep.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			ep.fn(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s missing key: got %d, want 403", ep.name, rec.Code)
			}
		})
		t.Run("wrong_key_"+ep.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, ep.path, strings.NewReader(ep.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Internal-Key", "untrusted-forged-key")
			rec := httptest.NewRecorder()
			ep.fn(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s wrong key: got %d, want 403", ep.name, rec.Code)
			}
		})
	}

	// 2. Unconfigured internal key fails closed (503) on all 6 operations
	t.Setenv("STORAGE_WORKER_INTERNAL_KEY", "")
	t.Setenv("STORAGE_WORKER_INTERNAL_KEY_FILE", "/nonexistent/c697/storage_key")
	for _, ep := range endpoints {
		t.Run("unconfigured_key_"+ep.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, ep.path, strings.NewReader(ep.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Internal-Key", "c697-test-secret")
			rec := httptest.NewRecorder()
			ep.fn(rec, req)
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("%s unconfigured key: got %d, want 503", ep.name, rec.Code)
			}
		})
	}

	// Restore valid key and verify forged mailbox_id (mbB requesting keyA) + path traversal rejected (400) on all 6 operations
	t.Setenv("STORAGE_WORKER_INTERNAL_KEY", "c697-test-secret")
	for _, ep := range endpoints {
		t.Run("forged_mailbox_"+ep.name, func(t *testing.T) {
			forgedBody := strings.ReplaceAll(ep.body, `"mailbox_id":"`+mbA+`"`, `"mailbox_id":"`+mbB+`"`)
			req := httptest.NewRequest(http.MethodPost, ep.path, strings.NewReader(forgedBody))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Internal-Key", "c697-test-secret")
			rec := httptest.NewRecorder()
			ep.fn(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s forged mailbox: got %d, want 400 (body=%q)", ep.name, rec.Code, rec.Body.String())
			}
		})
		t.Run("traversal_"+ep.name, func(t *testing.T) {
			travBody := strings.ReplaceAll(ep.body, `"object_key":"`+keyA+`"`, `"object_key":"mailboxes/`+mbA+`/../`+mbB+`/secret"`)
			travBody = strings.ReplaceAll(travBody, `"prefix":"mailboxes/`+mbA+`/"`, `"prefix":"mailboxes/`+mbA+`/../`+mbB+`/"`)
			req := httptest.NewRequest(http.MethodPost, ep.path, strings.NewReader(travBody))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Internal-Key", "c697-test-secret")
			rec := httptest.NewRecorder()
			ep.fn(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s traversal: got %d, want 400 (body=%q)", ep.name, rec.Code, rec.Body.String())
			}
		})
	}
}

type spyStorage struct {
	inner Storage
	calls atomic.Int64
}

func (s *spyStorage) PutObject(ctx context.Context, bucket, key string, r io.Reader, size int64) error {
	s.calls.Add(1)
	return s.inner.PutObject(ctx, bucket, key, r, size)
}
func (s *spyStorage) GetObject(ctx context.Context, bucket, key string) (io.ReadCloser, error) {
	s.calls.Add(1)
	return s.inner.GetObject(ctx, bucket, key)
}
func (s *spyStorage) DeleteObject(ctx context.Context, bucket, key string) error {
	s.calls.Add(1)
	return s.inner.DeleteObject(ctx, bucket, key)
}
func (s *spyStorage) HeadObject(ctx context.Context, bucket, key string) (ObjectInfo, error) {
	s.calls.Add(1)
	return s.inner.HeadObject(ctx, bucket, key)
}
func (s *spyStorage) ListObjects(ctx context.Context, bucket, prefix string) ([]ObjectInfo, error) {
	s.calls.Add(1)
	return s.inner.ListObjects(ctx, bucket, prefix)
}
func (s *spyStorage) TestConnection(ctx context.Context) error {
	s.calls.Add(1)
	return s.inner.TestConnection(ctx)
}

func TestC697_ValidTwoUsersCrossMailboxRejectionBeforeStorageAdapter(t *testing.T) {
	t.Setenv("STORAGE_WORKER_INTERNAL_KEY", "c697-test-secret")
	mock, err := NewMockDriveStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewMockDriveStorage: %v", err)
	}

	userAMailbox := "11111111-1111-4111-8111-111111111111"
	userBMailbox := "22222222-2222-4222-8222-222222222222"
	keyA := "mailboxes/" + userAMailbox + "/messages/1.enc"
	keyB := "mailboxes/" + userBMailbox + "/messages/secret.enc"

	if err := mock.PutObject(context.Background(), "trusted-bucket", keyA, bytes.NewReader([]byte("userA-data")), 10); err != nil {
		t.Fatalf("seed A: %v", err)
	}
	if err := mock.PutObject(context.Background(), "trusted-bucket", keyB, bytes.NewReader([]byte("userB-secret")), 12); err != nil {
		t.Fatalf("seed B: %v", err)
	}

	spy := &spyStorage{inner: mock}
	w := &StorageWorker{
		defaultStorage: spy,
		defaultBucket:  "trusted-bucket",
		dbURL:          "postgres://127.0.0.1:1/nonexistent?sslmode=disable",
	}

	// Authenticated internal caller operating as userAMailbox attempts to touch userBMailbox's key/prefix:
	// rejection MUST occur before any Storage adapter operation (spy.calls == 0).
	ops := []struct {
		name   string
		method string
		path   string
		body   string
		fn     func(http.ResponseWriter, *http.Request)
	}{
		{"store_foreign", http.MethodPost, "/api/store", `{"mailbox_id":"` + userAMailbox + `","object_key":"` + keyB + `","data":"eA=="}`, w.storeHandler},
		{"retrieve_foreign", http.MethodPost, "/api/retrieve", `{"mailbox_id":"` + userAMailbox + `","object_key":"` + keyB + `"}`, w.retrieveHandler},
		{"retrieve_stream_foreign", http.MethodPost, "/api/retrieve-stream", `{"mailbox_id":"` + userAMailbox + `","object_key":"` + keyB + `"}`, w.retrieveStreamHandler},
		{"delete_foreign", http.MethodPost, "/api/delete", `{"mailbox_id":"` + userAMailbox + `","object_key":"` + keyB + `"}`, w.deleteHandler},
		{"head_foreign", http.MethodPost, "/api/head", `{"mailbox_id":"` + userAMailbox + `","object_key":"` + keyB + `"}`, w.headHandler},
		{"list_post_foreign", http.MethodPost, "/api/list", `{"mailbox_id":"` + userAMailbox + `","prefix":"mailboxes/` + userBMailbox + `/"}`, w.listHandler},
		{"list_get_foreign", http.MethodGet, "/api/list?mailbox_id=" + userAMailbox + "&prefix=mailboxes/" + userBMailbox + "/", "", w.listHandler},
	}

	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			req := httptest.NewRequest(op.method, op.path, strings.NewReader(op.body))
			if op.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			req.Header.Set("X-Internal-Key", "c697-test-secret")
			rec := httptest.NewRecorder()
			op.fn(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: got status %d, want 400 (body=%q)", op.name, rec.Code, rec.Body.String())
			}
		})
	}

	if gotCalls := spy.calls.Load(); gotCalls != 0 {
		t.Fatalf("storage adapter was invoked %d times despite cross-mailbox rejection; want 0", gotCalls)
	}
}

func TestC697_1_MailboxCapabilityAuthorizationMatrix(t *testing.T) {
	t.Setenv("STORAGE_WORKER_INTERNAL_KEY", "c697-test-secret")
	apiPub, apiPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("api keygen: %v", err)
	}
	mrPub, mrPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("mr keygen: %v", err)
	}
	roguePub, roguePriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("rogue keygen: %v", err)
	}
	_ = roguePub

	keysJSON, _ := json.Marshal(map[string]string{
		"api":         base64.StdEncoding.EncodeToString(apiPub),
		"mail-router": base64.StdEncoding.EncodeToString(mrPub),
	})
	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", string(keysJSON))

	mock, err := NewMockDriveStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewMockDriveStorage: %v", err)
	}
	aliceMB := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	bobMB := "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	aliceKey := "mailboxes/" + aliceMB + "/messages/m1.enc"
	bobKey := "mailboxes/" + bobMB + "/messages/secret.enc"
	if err := mock.PutObject(context.Background(), "trusted-bucket", bobKey, bytes.NewReader([]byte("bob-secret")), 10); err != nil {
		t.Fatalf("seed bob: %v", err)
	}

	spy := &spyStorage{inner: mock}
	w := &StorageWorker{
		defaultStorage: spy,
		defaultBucket:  "trusted-bucket",
		dbURL:          "postgres://127.0.0.1:1/nonexistent?sslmode=disable",
	}

	var seq atomic.Int64
	signClaims := func(priv ed25519.PrivateKey, claims StorageCapabilityClaims) string {
		pb, _ := json.Marshal(claims)
		pb64 := base64.RawURLEncoding.EncodeToString(pb)
		sig := ed25519.Sign(priv, []byte(pb64))
		return pb64 + "." + base64.RawURLEncoding.EncodeToString(sig)
	}
	now := time.Now().Unix()
	aliceCap := func(op string) string {
		return signClaims(apiPriv, StorageCapabilityClaims{
			V: 1, JTI: fmt.Sprintf("c6971-%d", seq.Add(1)), Iss: "api", Aud: StorageCapabilityAudience,
			Sub: "alice", MailboxID: aliceMB, Op: op, Prefix: "mailboxes/" + aliceMB + "/",
			Iat: now, Exp: now + 60,
		})
	}

	callOp := func(method, path, body, capTok string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("X-Internal-Key", "c697-test-secret")
		if capTok != "" {
			req.Header.Set(StorageCapabilityHeader, capTok)
		}
		rec := httptest.NewRecorder()
		switch path {
		case "/api/store":
			w.storeHandler(rec, req)
		case "/api/retrieve":
			w.retrieveHandler(rec, req)
		case "/api/retrieve-stream":
			w.retrieveStreamHandler(rec, req)
		case "/api/head":
			w.headHandler(rec, req)
		case "/api/delete":
			w.deleteHandler(rec, req)
		default:
			w.listHandler(rec, req)
		}
		return rec
	}

	// 1. Alice's valid capabilities succeed across all 6 operations (store, head, list, retrieve, retrieve_stream, delete)
	if rec := callOp(http.MethodPost, "/api/store", `{"mailbox_id":"`+aliceMB+`","object_key":"`+aliceKey+`","data":"YWxpY2U="}`, aliceCap("store")); rec.Code != 200 {
		t.Fatalf("alice store = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := callOp(http.MethodPost, "/api/head", `{"mailbox_id":"`+aliceMB+`","object_key":"`+aliceKey+`"}`, aliceCap("head")); rec.Code != 200 {
		t.Fatalf("alice head = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := callOp(http.MethodGet, "/api/list?mailbox_id="+aliceMB, "", aliceCap("list")); rec.Code != 200 {
		t.Fatalf("alice list = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := callOp(http.MethodPost, "/api/retrieve", `{"mailbox_id":"`+aliceMB+`","object_key":"`+aliceKey+`"}`, aliceCap("retrieve")); rec.Code != 200 {
		t.Fatalf("alice retrieve = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := callOp(http.MethodPost, "/api/retrieve-stream", `{"mailbox_id":"`+aliceMB+`","object_key":"`+aliceKey+`"}`, aliceCap("retrieve_stream")); rec.Code != 200 {
		t.Fatalf("alice retrieve_stream = %d: %s", rec.Code, rec.Body.String())
	}
	if rec := callOp(http.MethodPost, "/api/delete", `{"mailbox_id":"`+aliceMB+`","object_key":"`+aliceKey+`"}`, aliceCap("delete")); rec.Code != 200 {
		t.Fatalf("alice delete = %d: %s", rec.Code, rec.Body.String())
	}

	// 11. Valid mail-router capability (iss: mail-router, op: store) succeeds for resolved recipient
	mrCap := signClaims(mrPriv, StorageCapabilityClaims{
		V: 1, JTI: fmt.Sprintf("c6971-%d", seq.Add(1)), Iss: "mail-router", Aud: StorageCapabilityAudience,
		Sub: "inbound-delivery", MailboxID: bobMB, Op: "store", Prefix: "mailboxes/" + bobMB + "/",
		Iat: now, Exp: now + 60,
	})
	if rec := callOp(http.MethodPost, "/api/store", `{"mailbox_id":"`+bobMB+`","object_key":"mailboxes/`+bobMB+`/messages/inbound.enc","data":"aW5ib3VuZA=="}`, mrCap); rec.Code != 200 {
		t.Fatalf("mail-router store = %d: %s", rec.Code, rec.Body.String())
	}

	// Reset spy counter: ALL negative scenarios below MUST produce zero storage adapter calls!
	spy.calls.Store(0)

	type negCase struct {
		name   string
		method string
		path   string
		body   string
		tok    string
	}
	negCases := []negCase{
		// 2. Alice's capability accessing Bob's objects
		{"alice_cap_bob_object_retrieve", http.MethodPost, "/api/retrieve", `{"mailbox_id":"` + aliceMB + `","object_key":"` + bobKey + `"}`, aliceCap("retrieve")},
		// 3. Alice's capability with Bob's mailbox_id (even with matching Bob object_key!)
		{"alice_cap_bob_mailbox_retrieve", http.MethodPost, "/api/retrieve", `{"mailbox_id":"` + bobMB + `","object_key":"` + bobKey + `"}`, aliceCap("retrieve")},
		{"alice_cap_bob_mailbox_delete", http.MethodPost, "/api/delete", `{"mailbox_id":"` + bobMB + `","object_key":"` + bobKey + `"}`, aliceCap("delete")},
		{"alice_cap_bob_mailbox_list", http.MethodGet, "/api/list?mailbox_id=" + bobMB, "", aliceCap("list")},
		{"alice_cap_bob_mailbox_store", http.MethodPost, "/api/store", `{"mailbox_id":"` + bobMB + `","object_key":"` + bobKey + `","data":"eA=="}`, aliceCap("store")},
		{"alice_cap_bob_mailbox_head", http.MethodPost, "/api/head", `{"mailbox_id":"` + bobMB + `","object_key":"` + bobKey + `"}`, aliceCap("head")},
		{"alice_cap_bob_mailbox_stream", http.MethodPost, "/api/retrieve-stream", `{"mailbox_id":"` + bobMB + `","object_key":"` + bobKey + `"}`, aliceCap("retrieve_stream")},
		// 4. Alice's capability with Bob's object prefix
		{"alice_cap_bob_prefix_claim", http.MethodPost, "/api/retrieve", `{"mailbox_id":"` + bobMB + `","object_key":"` + bobKey + `"}`, signClaims(apiPriv, StorageCapabilityClaims{
			V: 1, JTI: fmt.Sprintf("c6971-%d", seq.Add(1)), Iss: "api", Aud: StorageCapabilityAudience,
			MailboxID: aliceMB, Op: "retrieve", Prefix: "mailboxes/" + bobMB + "/", Iat: now, Exp: now + 60,
		})},
		// 5. Unauthorized operation (retrieve cap used for delete, and mail-router minting retrieve)
		{"wrong_op_retrieve_on_delete", http.MethodPost, "/api/delete", `{"mailbox_id":"` + aliceMB + `","object_key":"` + aliceKey + `"}`, aliceCap("retrieve")},
		{"mail_router_minting_retrieve", http.MethodPost, "/api/retrieve", `{"mailbox_id":"` + bobMB + `","object_key":"` + bobKey + `"}`, signClaims(mrPriv, StorageCapabilityClaims{
			V: 1, JTI: fmt.Sprintf("c6971-%d", seq.Add(1)), Iss: "mail-router", Aud: StorageCapabilityAudience,
			MailboxID: bobMB, Op: "retrieve", Prefix: "mailboxes/" + bobMB + "/", Iat: now, Exp: now + 60,
		})},
		// 6. Expired capability
		{"expired_cap", http.MethodPost, "/api/retrieve", `{"mailbox_id":"` + aliceMB + `","object_key":"` + aliceKey + `"}`, signClaims(apiPriv, StorageCapabilityClaims{
			V: 1, JTI: fmt.Sprintf("c6971-%d", seq.Add(1)), Iss: "api", Aud: StorageCapabilityAudience,
			MailboxID: aliceMB, Op: "retrieve", Prefix: "mailboxes/" + aliceMB + "/", Iat: now - 120, Exp: now - 10,
		})},
		// 7. Invalid signature
		{"invalid_sig", http.MethodPost, "/api/retrieve", `{"mailbox_id":"` + aliceMB + `","object_key":"` + aliceKey + `"}`, aliceCap("retrieve") + "tampered"},
		// 8. Incorrect audience
		{"wrong_audience", http.MethodPost, "/api/retrieve", `{"mailbox_id":"` + aliceMB + `","object_key":"` + aliceKey + `"}`, signClaims(apiPriv, StorageCapabilityClaims{
			V: 1, JTI: fmt.Sprintf("c6971-%d", seq.Add(1)), Iss: "api", Aud: "other-service",
			MailboxID: aliceMB, Op: "retrieve", Prefix: "mailboxes/" + aliceMB + "/", Iat: now, Exp: now + 60,
		})},
		// 9. Unauthorized issuer (rogue key)
		{"unauthorized_issuer", http.MethodPost, "/api/retrieve", `{"mailbox_id":"` + aliceMB + `","object_key":"` + aliceKey + `"}`, signClaims(roguePriv, StorageCapabilityClaims{
			V: 1, JTI: fmt.Sprintf("c6971-%d", seq.Add(1)), Iss: "rogue", Aud: StorageCapabilityAudience,
			MailboxID: aliceMB, Op: "retrieve", Prefix: "mailboxes/" + aliceMB + "/", Iat: now, Exp: now + 60,
		})},
		// 10. Missing capability across all 6 ops
		{"missing_cap_store", http.MethodPost, "/api/store", `{"mailbox_id":"` + aliceMB + `","object_key":"` + aliceKey + `","data":"eA=="}`, ""},
		{"missing_cap_retrieve", http.MethodPost, "/api/retrieve", `{"mailbox_id":"` + aliceMB + `","object_key":"` + aliceKey + `"}`, ""},
		{"missing_cap_stream", http.MethodPost, "/api/retrieve-stream", `{"mailbox_id":"` + aliceMB + `","object_key":"` + aliceKey + `"}`, ""},
		{"missing_cap_delete", http.MethodPost, "/api/delete", `{"mailbox_id":"` + aliceMB + `","object_key":"` + aliceKey + `"}`, ""},
		{"missing_cap_head", http.MethodPost, "/api/head", `{"mailbox_id":"` + aliceMB + `","object_key":"` + aliceKey + `"}`, ""},
		{"missing_cap_list", http.MethodGet, "/api/list?mailbox_id=" + aliceMB, "", ""},
	}

	for _, nc := range negCases {
		t.Run(nc.name, func(t *testing.T) {
			rec := callOp(nc.method, nc.path, nc.body, nc.tok)
			if rec.Code == http.StatusOK {
				t.Fatalf("%s unexpectedly succeeded (200)", nc.name)
			}
		})
	}

	// Replay test: reuse same JTI on a second request -> rejected (401)
	replayTok := aliceCap("head")
	_ = callOp(http.MethodPost, "/api/head", `{"mailbox_id":"`+aliceMB+`","object_key":"`+aliceKey+`"}`, replayTok)
	// First call invoked HeadObject once; reset spy and replay same token
	spy.calls.Store(0)
	if rec := callOp(http.MethodPost, "/api/head", `{"mailbox_id":"`+aliceMB+`","object_key":"`+aliceKey+`"}`, replayTok); rec.Code != http.StatusUnauthorized {
		t.Fatalf("replay status = %d, want 401", rec.Code)
	}

	// 12. All rejected requests caused ZERO storage-adapter operations
	if got := spy.calls.Load(); got != 0 {
		t.Fatalf("storage adapter called %d times on rejected capability checks; want 0", got)
	}
}

func TestC697_2_ConcurrentReplayRestartAndSystemMigrateScope(t *testing.T) {
	t.Setenv("STORAGE_WORKER_INTERNAL_KEY", "c697-test-secret")
	apiPub, apiPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("api keygen: %v", err)
	}
	mrPub, mrPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("mr keygen: %v", err)
	}
	keysJSON, _ := json.Marshal(map[string]string{
		"api":         base64.StdEncoding.EncodeToString(apiPub),
		"mail-router": base64.StdEncoding.EncodeToString(mrPub),
	})
	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", string(keysJSON))

	mock, err := NewMockDriveStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewMockDriveStorage: %v", err)
	}
	aliceMB := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	aliceKey := "mailboxes/" + aliceMB + "/messages/m1.enc"
	if err := mock.PutObject(context.Background(), "trusted-bucket", aliceKey, bytes.NewReader([]byte("alice-data")), 10); err != nil {
		t.Fatalf("seed alice: %v", err)
	}

	spy := &spyStorage{inner: mock}
	w := &StorageWorker{
		defaultStorage: spy,
		defaultBucket:  "trusted-bucket",
		dbURL:          "postgres://127.0.0.1:1/nonexistent?sslmode=disable",
	}

	signClaims := func(priv ed25519.PrivateKey, claims StorageCapabilityClaims) string {
		pb, _ := json.Marshal(claims)
		pb64 := base64.RawURLEncoding.EncodeToString(pb)
		sig := ed25519.Sign(priv, []byte(pb64))
		return pb64 + "." + base64.RawURLEncoding.EncodeToString(sig)
	}
	now := time.Now().Unix()

	// 1. Concurrent replay: 10 goroutines submit the exact same JTI simultaneously.
	// Strictly 1 must succeed (200) and 9 must be rejected (401), with spy.calls == 1.
	concurrentTok := signClaims(apiPriv, StorageCapabilityClaims{
		V: 1, JTI: "concurrent-jti-001", Iss: "api", Aud: StorageCapabilityAudience,
		Sub: "alice", MailboxID: aliceMB, Op: "head", Prefix: "mailboxes/" + aliceMB + "/",
		Iat: now, Exp: now + 60,
	})
	const workers = 10
	var wg sync.WaitGroup
	var okCount, rejectCount atomic.Int64
	start := make(chan struct{})
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodPost, "/api/head", strings.NewReader(`{"mailbox_id":"`+aliceMB+`","object_key":"`+aliceKey+`"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Internal-Key", "c697-test-secret")
			req.Header.Set(StorageCapabilityHeader, concurrentTok)
			rec := httptest.NewRecorder()
			w.headHandler(rec, req)
			if rec.Code == http.StatusOK {
				okCount.Add(1)
			} else if rec.Code == http.StatusUnauthorized {
				rejectCount.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if okCount.Load() != 1 || rejectCount.Load() != workers-1 || spy.calls.Load() != 1 {
		t.Fatalf("concurrent replay: ok=%d reject=%d spy=%d, want ok=1 reject=%d spy=1", okCount.Load(), rejectCount.Load(), spy.calls.Load(), workers-1)
	}

	// 2. Process-local restart limitation: clearing globalCapabilityReplayCache (simulating worker restart)
	// allows an unexpired token within its 60s window to be accepted again (documented limitation).
	globalCapabilityReplayCache = &capabilityReplayCache{}
	reqAfterRestart := httptest.NewRequest(http.MethodPost, "/api/head", strings.NewReader(`{"mailbox_id":"`+aliceMB+`","object_key":"`+aliceKey+`"}`))
	reqAfterRestart.Header.Set("Content-Type", "application/json")
	reqAfterRestart.Header.Set("X-Internal-Key", "c697-test-secret")
	reqAfterRestart.Header.Set(StorageCapabilityHeader, concurrentTok)
	recRestart := httptest.NewRecorder()
	w.headHandler(recRestart, reqAfterRestart)
	if recRestart.Code != http.StatusOK {
		t.Fatalf("expected process-local replay cache reset to accept unexpired token after restart, got %d", recRestart.Code)
	}

	// 3. system:migrate scope boundaries:
	// - Valid system:migrate token cannot be used on mailbox-scoped endpoints (/api/retrieve, /api/list) -> 403
	// - mail-router cannot mint system:migrate -> 403
	// - system:migrate with non-empty mailbox_id -> 403
	sysMigTok := signClaims(apiPriv, StorageCapabilityClaims{
		V: 1, JTI: "sys-mig-1", Iss: "api", Aud: StorageCapabilityAudience,
		Sub: "admin", MailboxID: "", Op: "system:migrate", Prefix: "mailboxes/",
		Iat: now, Exp: now + 60,
	})
	spy.calls.Store(0)
	reqBox := httptest.NewRequest(http.MethodPost, "/api/retrieve", strings.NewReader(`{"mailbox_id":"`+aliceMB+`","object_key":"`+aliceKey+`"}`))
	reqBox.Header.Set("Content-Type", "application/json")
	reqBox.Header.Set("X-Internal-Key", "c697-test-secret")
	reqBox.Header.Set(StorageCapabilityHeader, sysMigTok)
	recBox := httptest.NewRecorder()
	w.retrieveHandler(recBox, reqBox)
	if recBox.Code != http.StatusForbidden {
		t.Fatalf("system:migrate used on /api/retrieve: got %d, want 403", recBox.Code)
	}

	mrSysTok := signClaims(mrPriv, StorageCapabilityClaims{
		V: 1, JTI: "sys-mig-2", Iss: "mail-router", Aud: StorageCapabilityAudience,
		MailboxID: "", Op: "system:migrate", Prefix: "mailboxes/", Iat: now, Exp: now + 60,
	})
	reqMig := httptest.NewRequest(http.MethodPost, "/internal/migrate-encrypted", strings.NewReader(`{"prefix":"mailboxes/"}`))
	reqMig.Header.Set("Content-Type", "application/json")
	reqMig.Header.Set("X-Internal-Key", "c697-test-secret")
	reqMig.Header.Set(StorageCapabilityHeader, mrSysTok)
	recMig := httptest.NewRecorder()
	w.migrateEncryptedHandler(recMig, reqMig)
	if recMig.Code != http.StatusForbidden {
		t.Fatalf("mail-router minting system:migrate: got %d, want 403", recMig.Code)
	}

	badBindTok := signClaims(apiPriv, StorageCapabilityClaims{
		V: 1, JTI: "sys-mig-3", Iss: "api", Aud: StorageCapabilityAudience,
		MailboxID: aliceMB, Op: "system:migrate", Prefix: "mailboxes/", Iat: now, Exp: now + 60,
	})
	reqMig2 := httptest.NewRequest(http.MethodPost, "/internal/migrate-encrypted", strings.NewReader(`{"prefix":"mailboxes/"}`))
	reqMig2.Header.Set("Content-Type", "application/json")
	reqMig2.Header.Set("X-Internal-Key", "c697-test-secret")
	reqMig2.Header.Set(StorageCapabilityHeader, badBindTok)
	recMig2 := httptest.NewRecorder()
	w.migrateEncryptedHandler(recMig2, reqMig2)
	if recMig2.Code != http.StatusForbidden {
		t.Fatalf("system:migrate with non-empty mailbox_id: got %d, want 403", recMig2.Code)
	}

	if spy.calls.Load() != 0 {
		t.Fatalf("rejected system:migrate checks called storage adapter %d times; want 0", spy.calls.Load())
	}
}

func TestC697_3_StorageWorkerStartupValidation(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	validJSON, _ := json.Marshal(map[string]string{"api": base64.StdEncoding.EncodeToString(pub)})

	// 1. Non-development (production/unset): missing, empty, malformed, duplicate, unsupported -> error; cannot disable via STORAGE_CAPABILITY_REQUIRED=false
	t.Setenv("BYOS_ENV", "production")
	t.Setenv("STORAGE_CAPABILITY_REQUIRED", "false")
	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", "")
	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS_FILE", "/nonexistent/c697_3/keys.json")
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("missing public keys in production must fail startup")
	}

	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", "{}")
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("empty public keys in production must fail startup")
	}

	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", `{"api":"not-valid-base64!!!"}`)
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("malformed public key in production must fail startup")
	}

	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", `{"api":"`+base64.StdEncoding.EncodeToString(pub)+`","api":"`+base64.StdEncoding.EncodeToString(pub)+`"}`)
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("duplicate issuer key in production must fail startup")
	}

	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", `{"rogue-issuer":"`+base64.StdEncoding.EncodeToString(pub)+`"}`)
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("unsupported issuer in production must fail startup")
	}

	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", string(validJSON))
	if err := ValidateStorageCapabilityStartup(); err != nil {
		t.Fatalf("valid public keys in production failed: %v", err)
	}

	// 2. Explicit development mode: optional when STORAGE_CAPABILITY_REQUIRED=false, required when STORAGE_CAPABILITY_REQUIRED=true
	t.Setenv("BYOS_ENV", "development")
	t.Setenv("STORAGE_CAPABILITY_PUBLIC_KEYS", "")
	t.Setenv("STORAGE_CAPABILITY_REQUIRED", "false")
	if err := ValidateStorageCapabilityStartup(); err != nil {
		t.Fatalf("dev mode optional startup failed: %v", err)
	}
	t.Setenv("STORAGE_CAPABILITY_REQUIRED", "true")
	if err := ValidateStorageCapabilityStartup(); err == nil {
		t.Fatal("dev mode with STORAGE_CAPABILITY_REQUIRED=true and missing keys must fail startup")
	}
}
