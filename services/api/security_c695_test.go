package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func setupC695AliceBob(t *testing.T, db interface {
	QueryRow(query string, args ...any) interface{ Scan(dest ...any) error }
}) {
}

func c695CreateMailbox(t *testing.T, dbConn interface {
	Exec(query string, args ...any) (any, error)
}, orgID, userID, domainID, localPart string) string {
	t.Helper()
	return ""
}

func TestC695_ImportPrivateMailboxAuthorization(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	orgID, aliceID, _, bobID := createTestOrgAndUsers(t, db)
	// Ensure Alice is org owner and Bob is member in the SAME organization
	_, _ = db.Exec(`UPDATE users SET role='owner' WHERE id=$1`, aliceID)
	_, _ = db.Exec(`UPDATE users SET role='member' WHERE id=$1`, bobID)

	var domainID string
	_ = db.QueryRow(`SELECT id::text FROM domains WHERE org_id=$1 LIMIT 1`, orgID).Scan(&domainID)
	if domainID == "" {
		domainID = uuid.New().String()
		_, _ = db.Exec(`INSERT INTO domains (id, org_id, name, is_verified) VALUES ($1, $2, $3, true)`, domainID, orgID, "c695-"+uuid.New().String()[:8]+".test")
	}

	aliceMb := uuid.New().String()
	bobMb := uuid.New().String()
	_, _ = db.Exec(`INSERT INTO mailboxes (id, org_id, user_id, domain_id, local_part, mode, is_active) VALUES ($1, $2, $3, $4, $5, 'private', true)`,
		aliceMb, orgID, aliceID, domainID, "alice-"+uuid.New().String()[:6])
	_, _ = db.Exec(`INSERT INTO mailboxes (id, org_id, user_id, domain_id, local_part, mode, is_active) VALUES ($1, $2, $3, $4, $5, 'private', true)`,
		bobMb, orgID, bobID, domainID, "bob-"+uuid.New().String()[:6])

	aliceSess := createTestSession(t, db, aliceID)
	bobSess := createTestSession(t, db, bobID)

	// 1. Bob creates his own import job
	bodyBob, _ := json.Marshal(map[string]any{"mailbox_id": bobMb, "provider": "gmail", "total_messages": 5})
	reqCreateBob := httptest.NewRequest(http.MethodPost, "/v1/import/jobs", bytes.NewReader(bodyBob))
	reqCreateBob.AddCookie(&http.Cookie{Name: "byos_session", Value: bobSess})
	recCreateBob := httptest.NewRecorder()
	importJobCreateHandler(recCreateBob, reqCreateBob)
	if recCreateBob.Code != http.StatusCreated {
		t.Fatalf("bob create own import job expected 201, got %d: %s", recCreateBob.Code, recCreateBob.Body.String())
	}
	var bobJobResp struct {
		JobID string `json:"job_id"`
	}
	_ = json.Unmarshal(recCreateBob.Body.Bytes(), &bobJobResp)
	if bobJobResp.JobID == "" {
		t.Fatalf("expected non-empty bob job_id")
	}

	// 2. Bob lists his own import jobs -> 200
	reqListBob := httptest.NewRequest(http.MethodGet, "/v1/import/jobs?mailbox_id="+bobMb, nil)
	reqListBob.AddCookie(&http.Cookie{Name: "byos_session", Value: bobSess})
	recListBob := httptest.NewRecorder()
	importJobListHandler(recListBob, reqListBob)
	if recListBob.Code != http.StatusOK || !strings.Contains(recListBob.Body.String(), bobJobResp.JobID) {
		t.Fatalf("bob list own jobs expected 200 with job_id, got %d: %s", recListBob.Code, recListBob.Body.String())
	}

	// 3. Alice (even as org owner!) cannot begin OAuth import for Bob's private mailbox -> 403
	bodyBegin, _ := json.Marshal(map[string]any{"provider": "gmail", "mailbox_id": bobMb})
	reqBeginAlice := httptest.NewRequest(http.MethodPost, "/v1/import/begin", bytes.NewReader(bodyBegin))
	reqBeginAlice.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	recBeginAlice := httptest.NewRecorder()
	importBeginHandler(recBeginAlice, reqBeginAlice)
	if recBeginAlice.Code != http.StatusForbidden {
		t.Fatalf("alice begin import for bob mailbox expected 403, got %d: %s", recBeginAlice.Code, recBeginAlice.Body.String())
	}

	// 4. Alice cannot create import job on Bob's mailbox -> 403
	reqCreateAliceOnBob := httptest.NewRequest(http.MethodPost, "/v1/import/jobs", bytes.NewReader(bodyBob))
	reqCreateAliceOnBob.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	recCreateAliceOnBob := httptest.NewRecorder()
	importJobCreateHandler(recCreateAliceOnBob, reqCreateAliceOnBob)
	if recCreateAliceOnBob.Code != http.StatusForbidden {
		t.Fatalf("alice create job on bob mailbox expected 403, got %d", recCreateAliceOnBob.Code)
	}

	// 5. Alice cannot list Bob's import jobs -> 403
	reqListAliceOnBob := httptest.NewRequest(http.MethodGet, "/v1/import/jobs?mailbox_id="+bobMb, nil)
	reqListAliceOnBob.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	recListAliceOnBob := httptest.NewRecorder()
	importJobListHandler(recListAliceOnBob, reqListAliceOnBob)
	if recListAliceOnBob.Code != http.StatusForbidden {
		t.Fatalf("alice list bob jobs expected 403, got %d", recListAliceOnBob.Code)
	}

	// 6. Alice cannot complete/cancel/overwrite Bob's import job -> 403 and DB untouched
	bodyComplete, _ := json.Marshal(map[string]any{"job_id": bobJobResp.JobID, "status": "failed", "error_message": "hijacked"})
	reqCompAlice := httptest.NewRequest(http.MethodPost, "/v1/import/complete", bytes.NewReader(bodyComplete))
	reqCompAlice.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	recCompAlice := httptest.NewRecorder()
	importJobCompleteHandler(recCompAlice, reqCompAlice)
	if recCompAlice.Code != http.StatusForbidden {
		t.Fatalf("alice complete bob job expected 403, got %d: %s", recCompAlice.Code, recCompAlice.Body.String())
	}
	var jobStatus string
	_ = db.QueryRow(`SELECT status FROM import_jobs WHERE id=$1`, bobJobResp.JobID).Scan(&jobStatus)
	if jobStatus != "running" {
		t.Fatalf("bob import job status was mutated by alice! got %q", jobStatus)
	}

	// 7. Unauthenticated -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/v1/import/jobs?mailbox_id="+bobMb, nil)
	recUnauth := httptest.NewRecorder()
	importJobListHandler(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated import jobs expected 401, got %d", recUnauth.Code)
	}
}

func TestC695_TrackingPrivateMailboxAuthorization(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	orgID, aliceID, _, bobID := createTestOrgAndUsers(t, db)
	_, _ = db.Exec(`UPDATE users SET role='owner' WHERE id=$1`, aliceID)
	_, _ = db.Exec(`UPDATE users SET role='member' WHERE id=$1`, bobID)

	var domainID string
	_ = db.QueryRow(`SELECT id::text FROM domains WHERE org_id=$1 LIMIT 1`, orgID).Scan(&domainID)
	if domainID == "" {
		domainID = uuid.New().String()
		_, _ = db.Exec(`INSERT INTO domains (id, org_id, name, is_verified) VALUES ($1, $2, $3, true)`, domainID, orgID, "c695trk-"+uuid.New().String()[:8]+".test")
	}

	aliceMb := uuid.New().String()
	bobMb := uuid.New().String()
	_, _ = db.Exec(`INSERT INTO mailboxes (id, org_id, user_id, domain_id, local_part, mode, is_active) VALUES ($1, $2, $3, $4, $5, 'private', true)`,
		aliceMb, orgID, aliceID, domainID, "alice-trk-"+uuid.New().String()[:6])
	_, _ = db.Exec(`INSERT INTO mailboxes (id, org_id, user_id, domain_id, local_part, mode, is_active) VALUES ($1, $2, $3, $4, $5, 'private', true)`,
		bobMb, orgID, bobID, domainID, "bob-trk-"+uuid.New().String()[:6])

	aliceSess := createTestSession(t, db, aliceID)
	bobSess := createTestSession(t, db, bobID)

	bobToken := "tok_" + uuid.New().String()

	// 1. Bob registers his own tracking token -> 201
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/mailboxes/{mailbox_id}/tracking", mailboxTrackingHandler)
	mux.HandleFunc("/v1/mailboxes/{mailbox_id}/tracking/{token}", mailboxTrackingItemHandler)
	mux.HandleFunc("/v1/track/{token}", trackPixelHandler)

	bodyReg, _ := json.Marshal(map[string]string{
		"tracking_token": bobToken,
		"subject":        "Bob Secret Subject",
		"recipient":      "bob-client@example.test",
	})
	reqBobReg := httptest.NewRequest(http.MethodPost, "/v1/mailboxes/"+bobMb+"/tracking", bytes.NewReader(bodyReg))
	reqBobReg.AddCookie(&http.Cookie{Name: "byos_session", Value: bobSess})
	recBobReg := httptest.NewRecorder()
	mux.ServeHTTP(recBobReg, reqBobReg)
	if recBobReg.Code != http.StatusCreated {
		t.Fatalf("bob register tracking expected 201, got %d: %s", recBobReg.Code, recBobReg.Body.String())
	}

	// 2. Public tracking pixel works for valid opaque token & invalid token returns 200 GIF without leaking metadata
	reqPix := httptest.NewRequest(http.MethodGet, "/v1/track/"+bobToken+".gif", nil)
	recPix := httptest.NewRecorder()
	mux.ServeHTTP(recPix, reqPix)
	if recPix.Code != http.StatusOK || recPix.Header().Get("Content-Type") != "image/gif" || recPix.Body.Len() != 43 {
		t.Fatalf("public pixel expected 200 43-byte gif, got %d len=%d", recPix.Code, recPix.Body.Len())
	}
	reqPixBad := httptest.NewRequest(http.MethodGet, "/v1/track/nonexistent-token.gif", nil)
	recPixBad := httptest.NewRecorder()
	mux.ServeHTTP(recPixBad, reqPixBad)
	if recPixBad.Code != http.StatusOK || recPixBad.Body.Len() != 43 {
		t.Fatalf("invalid public pixel must still return 200 43-byte gif without enumeration, got %d", recPixBad.Code)
	}

	// 3. Alice (even as org owner!) cannot list or fetch Bob's tracking records -> 403
	reqAliceListBob := httptest.NewRequest(http.MethodGet, "/v1/mailboxes/"+bobMb+"/tracking", nil)
	reqAliceListBob.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	recAliceListBob := httptest.NewRecorder()
	mux.ServeHTTP(recAliceListBob, reqAliceListBob)
	if recAliceListBob.Code != http.StatusForbidden {
		t.Fatalf("alice list bob tracking expected 403, got %d: %s", recAliceListBob.Code, recAliceListBob.Body.String())
	}

	reqAliceItemBob := httptest.NewRequest(http.MethodGet, "/v1/mailboxes/"+bobMb+"/tracking/"+bobToken, nil)
	reqAliceItemBob.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	recAliceItemBob := httptest.NewRecorder()
	mux.ServeHTTP(recAliceItemBob, reqAliceItemBob)
	if recAliceItemBob.Code != http.StatusForbidden {
		t.Fatalf("alice get bob tracking item expected 403, got %d", recAliceItemBob.Code)
	}

	// 4. Alice cannot overwrite Bob's tracking_token via her own mailbox -> 409 Conflict
	bodyHijack, _ := json.Marshal(map[string]string{
		"tracking_token": bobToken,
		"subject":        "Hijacked",
		"recipient":      "evil@example.test",
	})
	reqAliceHijack := httptest.NewRequest(http.MethodPost, "/v1/mailboxes/"+aliceMb+"/tracking", bytes.NewReader(bodyHijack))
	reqAliceHijack.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	recAliceHijack := httptest.NewRecorder()
	mux.ServeHTTP(recAliceHijack, reqAliceHijack)
	if recAliceHijack.Code != http.StatusConflict {
		t.Fatalf("alice overwriting bob tracking_token expected 409, got %d: %s", recAliceHijack.Code, recAliceHijack.Body.String())
	}

	// 5. Unauthenticated tracking management -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/v1/mailboxes/"+bobMb+"/tracking", nil)
	recUnauth := httptest.NewRecorder()
	mux.ServeHTTP(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauth tracking management expected 401, got %d", recUnauth.Code)
	}
}

func TestC695_StorageAdminAuthorization(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	orgID, aliceID, _, bobID := createTestOrgAndUsers(t, db)
	_, _ = db.Exec(`UPDATE users SET role='owner' WHERE id=$1`, aliceID)
	_, _ = db.Exec(`UPDATE users SET role='member' WHERE id=$1`, bobID)

	aliceSess := createTestSession(t, db, aliceID)
	bobSess := createTestSession(t, db, bobID)

	// Seed an active storage connection for orgID
	connID := uuid.New().String()
	_, _ = db.Exec(`
		INSERT INTO storage_connections (id, org_id, provider, provider_type, bucket_name, credentials_enc, config, encrypted, status)
		VALUES ($1, $2, 'minio', 'minio', 'byos-test-bucket', ''::bytea, '{"ciphertext":"secret_cipher"}'::jsonb, true, 'active')
	`, connID, orgID)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/organizations/{org_id}/storage/connection", storageConnectionHandler)
	mux.HandleFunc("/v1/organizations/{org_id}/storage/connection/test", storageConnectionTestHandler)
	mux.HandleFunc("/v1/organizations/{org_id}/storage/migration/preflight", storageMigrationPreflightHandler)

	// 1. Alice (owner) can GET storage connection and response does NOT expose ciphertext/credentials
	reqAliceGet := httptest.NewRequest(http.MethodGet, "/v1/organizations/"+orgID+"/storage/connection", nil)
	reqAliceGet.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	recAliceGet := httptest.NewRecorder()
	mux.ServeHTTP(recAliceGet, reqAliceGet)
	if recAliceGet.Code != http.StatusOK {
		t.Fatalf("alice owner GET storage connection expected 200, got %d: %s", recAliceGet.Code, recAliceGet.Body.String())
	}
	if strings.Contains(recAliceGet.Body.String(), "secret_cipher") || strings.Contains(recAliceGet.Body.String(), "credentials_enc") {
		t.Fatalf("storage connection response leaked sensitive fields: %s", recAliceGet.Body.String())
	}

	// 2. Bob (ordinary member in same org) CANNOT GET, DELETE, or test storage connection -> 403
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/v1/organizations/" + orgID + "/storage/connection", ""},
		{http.MethodDelete, "/v1/organizations/" + orgID + "/storage/connection", ""},
		{http.MethodPost, "/v1/organizations/" + orgID + "/storage/connection/test", ""},
		{http.MethodPost, "/v1/organizations/" + orgID + "/storage/migration/preflight", `{"provider":"minio","config":{"bucket":"b","endpoint":"minio:9000","access_key":"a","secret_key":"s"}}`},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.AddCookie(&http.Cookie{Name: "byos_session", Value: bobSess})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("bob member %s %s expected 403, got %d: %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	// Verify connection was NOT deleted by Bob
	var st string
	_ = db.QueryRow(`SELECT status FROM storage_connections WHERE id=$1`, connID).Scan(&st)
	if st != "active" {
		t.Fatalf("storage connection status mutated by member Bob: got %q", st)
	}
}

func TestC695_CalDavPrivateMailboxAuthorization(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	orgID, aliceID, _, bobID := createTestOrgAndUsers(t, db)
	_, _ = db.Exec(`UPDATE users SET role='owner' WHERE id=$1`, aliceID)
	_, _ = db.Exec(`UPDATE users SET role='member' WHERE id=$1`, bobID)

	var domainID string
	_ = db.QueryRow(`SELECT id::text FROM domains WHERE org_id=$1 LIMIT 1`, orgID).Scan(&domainID)
	if domainID == "" {
		domainID = uuid.New().String()
		_, _ = db.Exec(`INSERT INTO domains (id, org_id, name, is_verified) VALUES ($1, $2, $3, true)`, domainID, orgID, "c695dav-"+uuid.New().String()[:8]+".test")
	}

	aliceMb := uuid.New().String()
	bobMb := uuid.New().String()
	_, _ = db.Exec(`INSERT INTO mailboxes (id, org_id, user_id, domain_id, local_part, mode, is_active) VALUES ($1, $2, $3, $4, $5, 'private', true)`,
		aliceMb, orgID, aliceID, domainID, "alice-dav-"+uuid.New().String()[:6])
	_, _ = db.Exec(`INSERT INTO mailboxes (id, org_id, user_id, domain_id, local_part, mode, is_active) VALUES ($1, $2, $3, $4, $5, 'private', true)`,
		bobMb, orgID, bobID, domainID, "bob-dav-"+uuid.New().String()[:6])

	aliceCal := uuid.New().String()
	bobCal := uuid.New().String()
	_, _ = db.Exec(`INSERT INTO user_calendars (id, mailbox_id, name, color, is_default) VALUES ($1, $2, 'Alice Cal', '#000000', true)`, aliceCal, aliceMb)
	_, _ = db.Exec(`INSERT INTO user_calendars (id, mailbox_id, name, color, is_default) VALUES ($1, $2, 'Bob Cal', '#000000', true)`, bobCal, bobMb)

	aliceSess := createTestSession(t, db, aliceID)
	bobSess := createTestSession(t, db, bobID)

	mux := http.NewServeMux()
	mux.HandleFunc("/dav/calendars/{mailbox_id}/", calDavHomeHandler)
	mux.HandleFunc("/dav/calendars/{mailbox_id}/{calendar_id}/", calDavCollectionHandler)
	mux.HandleFunc("/dav/calendars/{mailbox_id}/{calendar_id}/{resource_name}", calDavResourceHandler)

	// 1. Bob can PROPFIND his own calendar -> 207
	reqBobProp := httptest.NewRequest("PROPFIND", "/dav/calendars/"+bobMb+"/"+bobCal+"/", nil)
	reqBobProp.AddCookie(&http.Cookie{Name: "byos_session", Value: bobSess})
	recBobProp := httptest.NewRecorder()
	mux.ServeHTTP(recBobProp, reqBobProp)
	if recBobProp.Code != http.StatusMultiStatus {
		t.Fatalf("bob PROPFIND own calendar expected 207, got %d: %s", recBobProp.Code, recBobProp.Body.String())
	}

	// 2. Alice (even as org owner!) cannot PROPFIND, PROPPATCH, MKCALENDAR, PUT, or DELETE Bob's calendar -> 403
	for _, tc := range []struct {
		method string
		path   string
	}{
		{"PROPFIND", "/dav/calendars/" + bobMb + "/"},
		{"PROPFIND", "/dav/calendars/" + bobMb + "/" + bobCal + "/"},
		{"PROPPATCH", "/dav/calendars/" + bobMb + "/" + bobCal + "/"},
		{"MKCALENDAR", "/dav/calendars/" + bobMb + "/" + uuid.New().String() + "/"},
		{http.MethodPut, "/dav/calendars/" + bobMb + "/" + bobCal + "/evt.ics"},
		{http.MethodDelete, "/dav/calendars/" + bobMb + "/" + bobCal + "/evt.ics"},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("alice %s %s expected 403, got %d: %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	// 3. Path-mailbox mismatch: Alice accessing her own calendar ID under Bob's mailbox URL -> 403
	reqMismatch := httptest.NewRequest("PROPFIND", "/dav/calendars/"+bobMb+"/"+aliceCal+"/", nil)
	reqMismatch.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	recMismatch := httptest.NewRecorder()
	mux.ServeHTTP(recMismatch, reqMismatch)
	if recMismatch.Code != http.StatusForbidden {
		t.Fatalf("path mailbox mismatch expected 403, got %d", recMismatch.Code)
	}

	// 4. X-BYOS-Active-Mailbox mismatch -> 403
	reqHdrMismatch := httptest.NewRequest("PROPFIND", "/dav/calendars/"+aliceMb+"/"+aliceCal+"/", nil)
	reqHdrMismatch.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	reqHdrMismatch.Header.Set("X-BYOS-Active-Mailbox", bobMb)
	recHdrMismatch := httptest.NewRecorder()
	mux.ServeHTTP(recHdrMismatch, reqHdrMismatch)
	if recHdrMismatch.Code != http.StatusForbidden {
		t.Fatalf("header mailbox mismatch expected 403, got %d", recHdrMismatch.Code)
	}

	// 5. MKCALENDAR ON CONFLICT (id) cross-mailbox overwrite must fail -> 409 Conflict and Bob's calendar untouched
	reqMkHijack := httptest.NewRequest("MKCALENDAR", "/dav/calendars/"+aliceMb+"/"+bobCal+"/", strings.NewReader("<D:displayname>Hijacked</D:displayname>"))
	reqMkHijack.AddCookie(&http.Cookie{Name: "byos_session", Value: aliceSess})
	recMkHijack := httptest.NewRecorder()
	mux.ServeHTTP(recMkHijack, reqMkHijack)
	if recMkHijack.Code != http.StatusConflict {
		t.Fatalf("MKCALENDAR cross-mailbox ON CONFLICT expected 409, got %d: %s", recMkHijack.Code, recMkHijack.Body.String())
	}
	var bobCalName string
	_ = db.QueryRow(`SELECT name FROM user_calendars WHERE id=$1`, bobCal).Scan(&bobCalName)
	if bobCalName != "Bob Cal" {
		t.Fatalf("bob calendar name overwritten by alice! got %q", bobCalName)
	}
}

func TestC695_PostgresRoleAndMigration076Privileges(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// 1. Verify Migration 076 column-level restriction on storage_connections for role_support_agent
	var idSel, provSel, credSel, cfgSel bool
	err := db.QueryRow(`
		SELECT
			has_column_privilege('role_support_agent','storage_connections','id','SELECT'),
			has_column_privilege('role_support_agent','storage_connections','provider','SELECT'),
			has_column_privilege('role_support_agent','storage_connections','credentials_enc','SELECT'),
			has_column_privilege('role_support_agent','storage_connections','config','SELECT')
	`).Scan(&idSel, &provSel, &credSel, &cfgSel)
	if err != nil {
		t.Fatalf("failed to query storage_connections privileges: %v", err)
	}
	if !idSel || !provSel || credSel || cfgSel {
		t.Fatalf("unexpected storage_connections ACL for role_support_agent: id=%v prov=%v cred=%v cfg=%v", idSel, provSel, credSel, cfgSel)
	}

	// 2. Verify role_api_runtime is non-superuser and cannot execute DDL or read schema_migrations/support_audit_logs
	var isSuper, canCreateRole, canCreateDB, canReplicate, bypassRLS bool
	err = db.QueryRow(`
		SELECT rolsuper, rolcreaterole, rolcreatedb, rolreplication, rolbypassrls
		FROM pg_roles WHERE rolname = 'role_api_runtime'
	`).Scan(&isSuper, &canCreateRole, &canCreateDB, &canReplicate, &bypassRLS)
	if err != nil {
		t.Fatalf("failed to query role_api_runtime: %v", err)
	}
	if isSuper || canCreateRole || canCreateDB || canReplicate || bypassRLS {
		t.Fatalf("role_api_runtime has forbidden super/admin flags: super=%v role=%v db=%v rep=%v rls=%v", isSuper, canCreateRole, canCreateDB, canReplicate, bypassRLS)
	}

	// Verify we are targeting a disposable database, never active 'byos'
	var curDB string
	if err := db.QueryRow(`SELECT current_database()`).Scan(&curDB); err != nil {
		t.Fatalf("failed to query current_database(): %v", err)
	}
	if curDB == "" || curDB == "byos" {
		t.Fatalf("refusing to run runtime role test against database %q", curDB)
	}

	baseDSN := os.Getenv("TEST_DATABASE_URL")
	baseURL, err := url.Parse(baseDSN)
	if err != nil {
		t.Fatalf("invalid TEST_DATABASE_URL: %v", err)
	}
	if strings.TrimPrefix(baseURL.Path, "/") != curDB {
		t.Fatalf("TEST_DATABASE_URL database %q does not match current_database() %q", strings.TrimPrefix(baseURL.Path, "/"), curDB)
	}

	rtURL := *baseURL
	var wasLogin bool
	_ = db.QueryRow(`SELECT rolcanlogin FROM pg_roles WHERE rolname = 'role_api_runtime'`).Scan(&wasLogin)
	if !wasLogin {
		const tmpDisposablePW = "c695_disposable_tmp_pw"
		if _, err := db.Exec(`ALTER ROLE role_api_runtime WITH LOGIN PASSWORD '` + tmpDisposablePW + `'`); err != nil {
			t.Fatalf("failed to enable temporary disposable login for role_api_runtime: %v", err)
		}
		defer func() {
			_, _ = db.Exec(`ALTER ROLE role_api_runtime WITH NOLOGIN PASSWORD NULL`)
		}()
		rtURL.User = url.UserPassword("role_api_runtime", tmpDisposablePW)
	} else {
		// Active runtime already has LOGIN enabled: never alter its password/state and never fall back to baseDSN.
		credFile := strings.TrimSpace(os.Getenv("TEST_RUNTIME_DATABASE_URL_FILE"))
		if credFile == "" {
			credFile = "../../infra/secrets/api_database_url.txt"
		}
		rawCred, readErr := os.ReadFile(credFile)
		if readErr != nil {
			t.Fatalf("role_api_runtime has LOGIN enabled but runtime secret file is unreadable (%v); set TEST_RUNTIME_DATABASE_URL_FILE", readErr)
		}
		secretURL, parseErr := url.Parse(strings.TrimSpace(string(rawCred)))
		if parseErr != nil || secretURL.User == nil || secretURL.User.Username() != "role_api_runtime" {
			t.Fatalf("runtime secret file does not specify role_api_runtime credentials")
		}
		rtURL.User = secretURL.User
	}

	ctx := context.Background()
	rtConn, err := pgx.Connect(ctx, rtURL.String())
	if err != nil {
		t.Fatalf("failed to connect directly as role_api_runtime to disposable DB %q", curDB)
	}
	defer rtConn.Close(ctx)

	var sessUser, curUser, curRole, rtDB string
	if err := rtConn.QueryRow(ctx, `SELECT session_user, current_user, current_setting('role'), current_database()`).Scan(&sessUser, &curUser, &curRole, &rtDB); err != nil {
		t.Fatalf("failed to verify direct role identity: %v", err)
	}
	if sessUser != "role_api_runtime" || curUser != "role_api_runtime" || curRole != "none" || rtDB != curDB {
		t.Fatalf("unexpected direct role identity: session_user=%q current_user=%q role=%q db=%q (want %q)", sessUser, curUser, curRole, rtDB, curDB)
	}

	// DDL must fail
	if _, err := rtConn.Exec(ctx, `CREATE TABLE c695_ddl_probe (id int)`); err == nil {
		t.Fatalf("role_api_runtime must not be allowed to execute DDL")
	}
	// schema_migrations must fail
	var migCount int
	if err := rtConn.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&migCount); err == nil {
		t.Fatalf("role_api_runtime must not be allowed to read schema_migrations")
	}
	// support_audit_logs must fail
	var salCount int
	if err := rtConn.QueryRow(ctx, `SELECT count(*) FROM support_audit_logs`).Scan(&salCount); err == nil {
		t.Fatalf("role_api_runtime must not be allowed to read support_audit_logs")
	}
	// Normal application read must succeed
	var userCount int
	if err := rtConn.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&userCount); err != nil {
		t.Fatalf("role_api_runtime normal SELECT on users failed: %v", err)
	}
}

func TestC695_DatabaseURLFileSupport(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/api_database_url"
	const testSecretPW = "c695_unit_only_secret_pw"
	expected := "postgres://role_api_runtime:" + testSecretPW + "@postgres:5432/byos?sslmode=disable"
	if err := os.WriteFile(tmpFile, []byte(expected+"\n"), 0600); err != nil {
		t.Fatalf("write temp secret file: %v", err)
	}

	// Isolate all relevant environment variables
	t.Setenv("BYOS_ENV", "production")
	t.Setenv("BYOS_DEV_MODE", "")
	t.Setenv("BYOS_LEGACY_AUTH_ENABLED", "")
	t.Setenv("BYOS_TRUSTED_PROXIES", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_URL_FILE", tmpFile)

	if err := ValidateStartupEnv(); err != nil {
		t.Fatalf("ValidateStartupEnv with valid DATABASE_URL_FILE failed: %v", err)
	}
	got, err := GetDatabaseURL()
	if err != nil || got != expected {
		t.Fatalf("GetDatabaseURL() mismatch (err=%v)", err)
	}

	// Missing file must fail closed without leaking credentials
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_URL_FILE", tmpFile+".missing")
	if err := ValidateStartupEnv(); err == nil {
		t.Fatalf("expected ValidateStartupEnv to fail closed on missing DATABASE_URL_FILE")
	} else if strings.Contains(err.Error(), testSecretPW) {
		t.Fatalf("error leaked secret content")
	}

	// Unreadable path (directory) must fail closed
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_URL_FILE", tmpDir)
	if err := ValidateStartupEnv(); err == nil {
		t.Fatalf("expected ValidateStartupEnv to fail closed on unreadable DATABASE_URL_FILE")
	}

	// Empty file must fail closed
	emptyFile := tmpDir + "/empty_database_url"
	if err := os.WriteFile(emptyFile, []byte("   \n"), 0600); err != nil {
		t.Fatalf("write empty secret file: %v", err)
	}
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_URL_FILE", emptyFile)
	if err := ValidateStartupEnv(); err == nil {
		t.Fatalf("expected ValidateStartupEnv to fail closed on empty DATABASE_URL_FILE")
	}

	// Malformed URL is rejected by pgx.ParseConfig
	malformedFile := tmpDir + "/malformed_database_url"
	if err := os.WriteFile(malformedFile, []byte("not://[invalid-url"), 0600); err != nil {
		t.Fatalf("write malformed secret file: %v", err)
	}
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_URL_FILE", malformedFile)
	if err := ValidateStartupEnv(); err != nil {
		t.Fatalf("unexpected ValidateStartupEnv error: %v", err)
	}
	badDSN, err := GetDatabaseURL()
	if err != nil {
		t.Fatalf("GetDatabaseURL failed: %v", err)
	}
	if _, err := pgx.ParseConfig(badDSN); err == nil {
		t.Fatalf("expected pgx.ParseConfig to reject malformed DATABASE_URL")
	}
}
