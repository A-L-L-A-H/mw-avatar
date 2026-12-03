package server

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

func TestGovernance_RBACAndPrivacyNotice(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)

	now := time.Now().UTC()
	viewerTok := issueToken(t, h, "viewer1", model.RoleViewer, now)
	adminTok := issueToken(t, h, "admin1", model.RoleAdmin, now)
	superTok := issueToken(t, h, "root", model.RoleSuperAdmin, now)

	// Privacy notice is readable and carries security headers
	rec := doAuthed(t, h, http.MethodGet, "/api/v1/privacy", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/privacy status=%d, want 200", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" || rec.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing security headers: %+v", rec.Header())
	}

	// Viewer denied on /api/v1/audit and /api/v1/retention
	if rec := doAuthed(t, h, http.MethodGet, "/api/v1/audit", viewerTok); rec.Code != http.StatusForbidden {
		t.Fatalf("viewer GET /api/v1/audit status=%d, want 403", rec.Code)
	}
	if rec := doAuthed(t, h, http.MethodGet, "/api/v1/retention", viewerTok); rec.Code != http.StatusForbidden {
		t.Fatalf("viewer GET /api/v1/retention status=%d, want 403", rec.Code)
	}

	// Admin allowed to read audit & retention, denied on PUT /api/v1/retention & POST /api/v1/retention/purge
	if rec := doAuthed(t, h, http.MethodGet, "/api/v1/audit", adminTok); rec.Code != http.StatusOK {
		t.Fatalf("admin GET /api/v1/audit status=%d, want 200", rec.Code)
	}
	if rec := doAuthed(t, h, http.MethodGet, "/api/v1/retention", adminTok); rec.Code != http.StatusOK {
		t.Fatalf("admin GET /api/v1/retention status=%d, want 200", rec.Code)
	}
	if rec := doAuthed(t, h, http.MethodPost, "/api/v1/retention/purge", adminTok); rec.Code != http.StatusForbidden {
		t.Fatalf("admin POST /api/v1/retention/purge status=%d, want 403", rec.Code)
	}

	// Superadmin updates retention policy and runs purge
	putReq := httptest.NewRequest(http.MethodPut, "/api/v1/retention", strings.NewReader(`{"observationDays":30,"auditLogDays":90}`))
	putReq.Header.Set("Authorization", "Bearer "+superTok)
	putReq.Header.Set("Content-Type", "application/json")
	putRec := httptest.NewRecorder()
	h.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("superadmin PUT /api/v1/retention status=%d body=%s", putRec.Code, putRec.Body.String())
	}

	// Seed an expired observation and purge it
	st.AddObservations([]model.Observation{
		{ID: "old-obs", Timestamp: now.AddDate(0, 0, -45), SourceIP: "10.0.0.5", DeviceID: "d1", SignalType: "dns"},
	})
	purgeRec := doAuthed(t, h, http.MethodPost, "/api/v1/retention/purge", superTok)
	if purgeRec.Code != http.StatusOK {
		t.Fatalf("superadmin POST /api/v1/retention/purge status=%d body=%s", purgeRec.Code, purgeRec.Body.String())
	}
	var purgeResp struct {
		Result model.RetentionPurgeResult `json:"result"`
	}
	if err := json.Unmarshal(purgeRec.Body.Bytes(), &purgeResp); err != nil {
		t.Fatalf("decode purge resp: %v", err)
	}
	if purgeResp.Result.ObservationsDeleted != 1 {
		t.Fatalf("expected 1 purged observation, got %d", purgeResp.Result.ObservationsDeleted)
	}
}

func TestGovernance_ExportAuditAndRestoreDrill(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	now := time.Now().UTC()
	adminTok := issueToken(t, h, "admin1", model.RoleAdmin, now)

	// Export CSV report -> must write report.export audit entry
	repRec := doAuthed(t, h, http.MethodGet, "/api/v1/report?format=csv", adminTok)
	if repRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/report?format=csv status=%d", repRec.Code)
	}

	// Create backup -> must write backup.create audit entry
	bkReq := httptest.NewRequest(http.MethodPost, "/api/v1/backup", strings.NewReader(`{"description":"drill-test"}`))
	bkReq.Header.Set("Authorization", "Bearer "+adminTok)
	bkReq.Header.Set("Content-Type", "application/json")
	bkRec := httptest.NewRecorder()
	h.ServeHTTP(bkRec, bkReq)
	if bkRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/backup status=%d body=%s", bkRec.Code, bkRec.Body.String())
	}
	backupBytes := bkRec.Body.Bytes()
	sum := sha256.Sum256(backupBytes)
	goodSHA := hex.EncodeToString(sum[:])

	// Restore drill with matching SHA256 succeeds
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("backup", "backup.json")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	_, _ = fw.Write(backupBytes)
	_ = mw.WriteField("sha256", goodSHA)
	_ = mw.Close()

	drillReq := httptest.NewRequest(http.MethodPost, "/api/v1/backup/verify", &buf)
	drillReq.Header.Set("Authorization", "Bearer "+adminTok)
	drillReq.Header.Set("Content-Type", mw.FormDataContentType())
	drillRec := httptest.NewRecorder()
	h.ServeHTTP(drillRec, drillReq)
	if drillRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/backup/verify status=%d body=%s", drillRec.Code, drillRec.Body.String())
	}

	// Restore drill with wrong SHA256 fails
	var badBuf bytes.Buffer
	badMW := multipart.NewWriter(&badBuf)
	bfw, _ := badMW.CreateFormFile("backup", "backup.json")
	_, _ = bfw.Write(backupBytes)
	_ = badMW.WriteField("sha256", "0000000000000000000000000000000000000000000000000000000000000000")
	_ = badMW.Close()

	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/backup/verify", &badBuf)
	badReq.Header.Set("Authorization", "Bearer "+adminTok)
	badReq.Header.Set("Content-Type", badMW.FormDataContentType())
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on SHA256 mismatch, got %d", badRec.Code)
	}

	// Verify audit log captured report.export, backup.create, backup.verify_drill
	auditRec := doAuthed(t, h, http.MethodGet, "/api/v1/audit?limit=20", adminTok)
	if auditRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/audit status=%d", auditRec.Code)
	}
	var auditResp struct {
		Entries []*model.AuditLogEntry `json:"entries"`
	}
	if err := json.Unmarshal(auditRec.Body.Bytes(), &auditResp); err != nil {
		t.Fatalf("decode audit resp: %v", err)
	}
	seen := map[string]bool{}
	for _, e := range auditResp.Entries {
		seen[e.Action] = true
	}
	for _, expected := range []string{"report.export", "backup.create", "backup.verify_drill"} {
		if !seen[expected] {
			t.Fatalf("expected audit action %q in %+v", expected, seen)
		}
	}
}
