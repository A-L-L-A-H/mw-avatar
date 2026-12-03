package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/store"
)

// newSQLiteTestHandler builds a handler over a real SQLite store so RBAC, identity linking,
// and session expiry exercise the same code paths as production. The memory store stubs out
// user and identity management, so it cannot be used for AV-014 coverage.
func newSQLiteTestHandler(t *testing.T) (*Handler, *store.SQLiteStore) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "radar.db")
	st, err := store.NewSQLiteStore(dbPath, false)
	if err != nil {
		t.Fatalf("open sqlite store: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return NewHandler(st), st
}

const testPassword = "correct-horse-battery-staple"

func bootstrapSuperadmin(t *testing.T, st *store.SQLiteStore) *model.User {
	t.Helper()
	u, err := st.CreateUser("root", "root@example.test", testPassword, model.RoleSuperAdmin)
	if err != nil {
		t.Fatalf("create superadmin: %v", err)
	}
	return u
}

// issueToken mints a signed session directly through the handler's session manager, which is
// the same manager Verify() consults, so expiry and revocation are the real behaviours.
func issueToken(t *testing.T, h *Handler, username string, role model.Role, issuedAt time.Time) string {
	t.Helper()
	token, _, err := h.sessions.Issue(username, string(role), issuedAt)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	return token
}

func doAuthed(t *testing.T, h *Handler, method, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// seedIdentityWithTraffic creates a router, a network identity, and observations belonging to
// two different hosts so isolation can be asserted on real data rather than empty slices.
func seedIdentityWithTraffic(t *testing.T, st *store.SQLiteStore) (routerID, identityID string) {
	t.Helper()
	routerID = "rt-1"
	if _, err := st.UpsertRouter(model.RouterProfile{
		ID:       routerID,
		Name:     "lab-router",
		Vendor:   "mikrotik",
		Host:     "192.168.88.1",
		Protocol: "http",
		Enabled:  true,
	}); err != nil {
		t.Fatalf("upsert router: %v", err)
	}

	now := time.Now().UTC()
	identityID = "ni-member-a"
	if err := st.UpsertNetworkIdentity(&model.NetworkIdentity{
		ID:         identityID,
		MACAddress: "AA:BB:CC:DD:EE:01",
		IPAddress:  "192.168.88.10",
		Hostname:   "member-a-laptop",
		SourceType: "dhcp",
		RouterID:   routerID,
		FirstSeen:  now.Add(-2 * time.Hour),
		LastSeen:   now,
		IsActive:   true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}); err != nil {
		t.Fatalf("upsert identity A: %v", err)
	}
	if err := st.UpsertNetworkIdentity(&model.NetworkIdentity{
		ID:         "ni-other",
		MACAddress: "AA:BB:CC:DD:EE:99",
		IPAddress:  "192.168.88.99",
		Hostname:   "someone-else",
		SourceType: "dhcp",
		RouterID:   routerID,
		FirstSeen:  now.Add(-2 * time.Hour),
		LastSeen:   now,
		IsActive:   true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}); err != nil {
		t.Fatalf("upsert identity B: %v", err)
	}

	// Two devices, each with one observation.
	st.UpsertDevices([]model.Device{
		{ID: "dev-a", IP: "192.168.88.10", MAC: "AA:BB:CC:DD:EE:01", Label: "Member A", LastSeen: now},
		{ID: "dev-other", IP: "192.168.88.99", MAC: "AA:BB:CC:DD:EE:99", Label: "Other", LastSeen: now},
	})
	st.AddObservations([]model.Observation{
		{ID: "obs-a", Timestamp: now, SourceIP: "192.168.88.10", DeviceID: "dev-a", DeviceLabel: "Member A",
			Domain: "a.example.test", Category: "Productivity", SignalType: "dns", Router: routerID},
		{ID: "obs-other", Timestamp: now, SourceIP: "192.168.88.99", DeviceID: "dev-other", DeviceLabel: "Other",
			Domain: "other.example.test", Category: "Social", SignalType: "dns", Router: routerID},
		// An observation with no source IP. Before the scope guard this leaked to a member
		// whose identity happened to have an empty IP address.
		{ID: "obs-null-ip", Timestamp: now, SourceIP: "", DeviceID: "", DeviceLabel: "",
			Domain: "unattributed.example.test", Category: "Unknown", SignalType: "dns", Router: routerID},
	})
	return routerID, identityID
}

func createMember(t *testing.T, st *store.SQLiteStore, username string) *model.User {
	t.Helper()
	u, err := st.CreateUser(username, username+"@example.test", testPassword, model.RoleMember)
	if err != nil {
		t.Fatalf("create member %s: %v", username, err)
	}
	return u
}

// AV-014: a member with no linked identity must get 403, never an empty-but-successful report
// that could be mistaken for "you have no traffic".
func TestMemberWithoutIdentityIsForbidden(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	createMember(t, st, "unlinked-member")
	token := issueToken(t, h, "unlinked-member", model.RoleMember, time.Now().UTC())

	for _, path := range []string{"/api/v1/report?format=json", "/api/v1/routers/rt-1/identities"} {
		rec := doAuthed(t, h, http.MethodGet, path, token)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("GET %s as unlinked member = %d; want 403 (body: %s)", path, rec.Code, rec.Body.String())
		}
	}
}

// AV-014: a member linked to identity A sees A's data and must not see identity B's.
func TestMemberSeesOnlyLinkedIdentity(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	seedIdentityWithTraffic(t, st)
	member := createMember(t, st, "member-a")
	if err := st.LinkUserToNetworkIdentity(member.ID, "ni-member-a"); err != nil {
		t.Fatalf("link member: %v", err)
	}
	token := issueToken(t, h, "member-a", model.RoleMember, time.Now().UTC())

	rec := doAuthed(t, h, http.MethodGet, "/api/v1/routers/rt-1/identities", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET identities = %d; want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	var payload struct {
		Identities []model.NetworkIdentity `json:"identities"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode identities: %v", err)
	}
	if len(payload.Identities) != 1 || payload.Identities[0].ID != "ni-member-a" {
		t.Fatalf("member must see exactly their own identity, got %+v", payload.Identities)
	}

	// Report scope: the CSV must contain identity A's device and must not contain the other host
	// nor the unattributed observation.
	rec = doAuthed(t, h, http.MethodGet, "/api/v1/report?format=csv", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET report = %d; want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !contains(body, "192.168.88.10") {
		t.Fatalf("member report should include their own device, body:\n%s", body)
	}
	if contains(body, "192.168.88.99") || contains(body, "someone-else") {
		t.Fatalf("member report leaked another identity's data, body:\n%s", body)
	}
	if contains(body, "unattributed.example.test") {
		t.Fatalf("member report leaked an unattributed observation, body:\n%s", body)
	}
}

// AV-014: re-linking a member to a different identity must immediately change what they see.
// This holds only because the server re-reads the user record per request.
func TestMemberRelinkChangesScope(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	seedIdentityWithTraffic(t, st)
	member := createMember(t, st, "member-relink")
	if err := st.LinkUserToNetworkIdentity(member.ID, "ni-member-a"); err != nil {
		t.Fatalf("link member: %v", err)
	}
	token := issueToken(t, h, "member-relink", model.RoleMember, time.Now().UTC())

	rec := doAuthed(t, h, http.MethodGet, "/api/v1/report?format=csv", token)
	if !contains(rec.Body.String(), "192.168.88.10") {
		t.Fatalf("before relink expected identity A data, got:\n%s", rec.Body.String())
	}

	if err := st.LinkUserToNetworkIdentity(member.ID, "ni-other"); err != nil {
		t.Fatalf("relink member: %v", err)
	}

	rec = doAuthed(t, h, http.MethodGet, "/api/v1/report?format=csv", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("report after relink = %d; want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if contains(rec.Body.String(), "192.168.88.10") {
		t.Fatalf("after relink the member must no longer see identity A, got:\n%s", rec.Body.String())
	}
	if !contains(rec.Body.String(), "192.168.88.99") {
		t.Fatalf("after relink the member should see identity B, got:\n%s", rec.Body.String())
	}
}

// AV-014: members must be excluded from global network surfaces entirely.
func TestMemberDeniedGlobalSurfaces(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	seedIdentityWithTraffic(t, st)
	member := createMember(t, st, "member-global")
	if err := st.LinkUserToNetworkIdentity(member.ID, "ni-member-a"); err != nil {
		t.Fatalf("link member: %v", err)
	}
	token := issueToken(t, h, "member-global", model.RoleMember, time.Now().UTC())

	for _, path := range []string{"/api/v1/overview", "/api/v1/devices", "/api/v1/events", "/api/v1/users", "/api/v1/backups"} {
		rec := doAuthed(t, h, http.MethodGet, path, token)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("GET %s as member = %d; want 403", path, rec.Code)
		}
	}
}

// AV-014: an expired session must be rejected, and the rejection must use the real Verify path.
func TestExpiredSessionRejected(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)

	// Issuing with a `now` 13 hours in the past produces an already-expired 12h token.
	expired := issueToken(t, h, "root", model.RoleSuperAdmin, time.Now().UTC().Add(-13*time.Hour))
	rec := doAuthed(t, h, http.MethodGet, "/api/v1/users", expired)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired token = %d; want 401 (body: %s)", rec.Code, rec.Body.String())
	}

	fresh := issueToken(t, h, "root", model.RoleSuperAdmin, time.Now().UTC())
	rec = doAuthed(t, h, http.MethodGet, "/api/v1/users", fresh)
	if rec.Code != http.StatusOK {
		t.Fatalf("fresh token = %d; want 200 (body: %s)", rec.Code, rec.Body.String())
	}
}

// AV-014: logout must revoke the token, so a stolen token stops working.
func TestLogoutRevokesSession(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	token := issueToken(t, h, "root", model.RoleSuperAdmin, time.Now().UTC())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("logout = %d; want 200 (body: %s)", rec.Code, rec.Body.String())
	}

	for _, path := range []string{"/api/v1/users", "/api/v1/report"} {
		rec := doAuthed(t, h, http.MethodGet, path, token)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s with revoked token = %d; want 401", path, rec.Code)
		}
	}
}

func contains(haystack, needle string) bool {
	return len(needle) > 0 && len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}

// AV-014 regression: an identity with no IP address must not match observations whose
// SourceIP is also empty. Before the guard, "" == "" matched every unattributed observation
// and leaked network-wide traffic into a member's personal report.
func TestScopeSnapshotEmptyIPDoesNotLeak(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	routerID, _ := seedIdentityWithTraffic(t, st)

	// Identity with a MAC but deliberately no IP address.
	now := time.Now().UTC()
	if err := st.UpsertNetworkIdentity(&model.NetworkIdentity{
		ID:         "ni-no-ip",
		MACAddress: "AA:BB:CC:DD:EE:77",
		IPAddress:  "",
		Hostname:   "no-ip-host",
		SourceType: "dhcp",
		RouterID:   routerID,
		FirstSeen:  now,
		LastSeen:   now,
		IsActive:   true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}); err != nil {
		t.Fatalf("upsert identity without ip: %v", err)
	}
	st.UpsertDevices([]model.Device{
		{ID: "dev-no-ip", IP: "", MAC: "AA:BB:CC:DD:EE:77", Label: "NoIP", LastSeen: now},
	})

	devices, obs := st.Snapshot()
	scopedDevices, scopedObs := h.scopeSnapshotToIdentity(devices, obs, "ni-no-ip")

	for _, d := range scopedDevices {
		if d.ID != "dev-no-ip" {
			t.Fatalf("scope leaked device %q (ip=%q) to an identity with no IP", d.ID, d.IP)
		}
	}
	for _, o := range scopedObs {
		if o.ID == "obs-null-ip" || o.ID == "obs-other" || o.ID == "obs-a" {
			t.Fatalf("scope leaked observation %q to an identity with no IP", o.ID)
		}
	}
}
