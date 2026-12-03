package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/store"
)

// seedRangeTraffic creates two devices with observations at distinct times so a report can be
// bounded to one of them. Returns the router ID.
func seedRangeTraffic(t *testing.T, st *store.SQLiteStore, oldAt, newAt time.Time) string {
	t.Helper()
	routerID := "rt-range"
	if _, err := st.UpsertRouter(model.RouterProfile{
		ID:       routerID,
		Name:     "range-router",
		Vendor:   "mikrotik",
		Host:     "192.168.88.1",
		Protocol: "http",
		Enabled:  true,
	}); err != nil {
		t.Fatalf("upsert router: %v", err)
	}
	st.UpsertDevices([]model.Device{
		{ID: "dev-old", IP: "192.168.88.11", MAC: "AA:BB:CC:DD:EE:11", Label: "Old Host", LastSeen: oldAt},
		{ID: "dev-new", IP: "192.168.88.12", MAC: "AA:BB:CC:DD:EE:12", Label: "New Host", LastSeen: newAt},
	})
	st.AddObservations([]model.Observation{
		{ID: "obs-old", Timestamp: oldAt, SourceIP: "192.168.88.11", DeviceID: "dev-old", DeviceLabel: "Old Host",
			Domain: "old.example.test", Category: "Productivity", SignalType: "dns", Router: routerID,
			RxBytes: 1000, TxBytes: 500},
		{ID: "obs-new", Timestamp: newAt, SourceIP: "192.168.88.12", DeviceID: "dev-new", DeviceLabel: "New Host",
			Domain: "new.example.test", Category: "Social", SignalType: "dns", Router: routerID,
			RxBytes: 2000, TxBytes: 700},
	})
	return routerID
}

func decodeOverview(t *testing.T, rec *httptest.ResponseRecorder) model.Overview {
	t.Helper()
	var ov model.Overview
	if err := json.Unmarshal(rec.Body.Bytes(), &ov); err != nil {
		t.Fatalf("decode overview: %v (body: %s)", err, rec.Body.String())
	}
	return ov
}

func deviceRx(ov model.Overview, ip string) int64 {
	for _, d := range ov.Devices {
		if d.IP == ip {
			return d.RxBytes
		}
	}
	return -1
}

// AV-021: the report range bounds which observations are aggregated. Traffic outside the
// window is excluded, not folded and not reported as zero for the excluded host.
func TestReportRangeFiltersObservations(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	now := time.Now().UTC()
	oldAt := now.Add(-5 * time.Hour)
	newAt := now.Add(-30 * time.Minute)
	seedRangeTraffic(t, st, oldAt, newAt)

	token := issueToken(t, h, "root", model.RoleSuperAdmin, now)
	from := oldAt.Add(-time.Hour).Format(time.RFC3339)
	to := oldAt.Add(time.Hour).Format(time.RFC3339)

	rec := doAuthed(t, h, http.MethodGet, "/api/v1/report?format=json&from="+from+"&to="+to, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET ranged report = %d; want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	ov := decodeOverview(t, rec)
	if ov.TotalRxBytes != 1000 || ov.TotalTxBytes != 500 {
		t.Errorf("ranged totals = rx %d tx %d; want rx 1000 tx 500", ov.TotalRxBytes, ov.TotalTxBytes)
	}
	if got := deviceRx(ov, "192.168.88.11"); got != 1000 {
		t.Errorf("in-range device rx = %d; want 1000", got)
	}
	if got := deviceRx(ov, "192.168.88.12"); got != 0 {
		t.Errorf("out-of-range device rx = %d; want 0", got)
	}
	if len(ov.Observations) != 1 || ov.Observations[0].ID != "obs-old" {
		t.Errorf("ranged observations = %+v; want only obs-old", ov.Observations)
	}
}

// AV-021: a member's range filter narrows their scoped view and can never widen it.
func TestReportRangeRespectsMemberScope(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	now := time.Now().UTC()
	oldAt := now.Add(-5 * time.Hour)
	newAt := now.Add(-30 * time.Minute)
	routerID := "rt-member"

	if _, err := st.UpsertRouter(model.RouterProfile{
		ID: routerID, Name: "member-router", Vendor: "mikrotik", Host: "192.168.88.1",
		Protocol: "http", Enabled: true,
	}); err != nil {
		t.Fatalf("upsert router: %v", err)
	}
	if err := st.UpsertNetworkIdentity(&model.NetworkIdentity{
		ID: "ni-ranged", MACAddress: "AA:BB:CC:DD:EE:21", IPAddress: "192.168.88.21",
		Hostname: "ranged-member", SourceType: "dhcp", RouterID: routerID,
		FirstSeen: oldAt, LastSeen: now, IsActive: true, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("upsert identity: %v", err)
	}
	st.UpsertDevices([]model.Device{
		{ID: "dev-member", IP: "192.168.88.21", MAC: "AA:BB:CC:DD:EE:21", Label: "Member Host", LastSeen: now},
		{ID: "dev-neighbour", IP: "192.168.88.22", MAC: "AA:BB:CC:DD:EE:22", Label: "Neighbour", LastSeen: now},
	})
	st.AddObservations([]model.Observation{
		{ID: "obs-member-old", Timestamp: oldAt, SourceIP: "192.168.88.21", DeviceID: "dev-member",
			DeviceLabel: "Member Host", Domain: "member-old.example.test", Category: "Productivity",
			SignalType: "dns", Router: routerID, RxBytes: 300},
		{ID: "obs-member-new", Timestamp: newAt, SourceIP: "192.168.88.21", DeviceID: "dev-member",
			DeviceLabel: "Member Host", Domain: "member-new.example.test", Category: "Social",
			SignalType: "dns", Router: routerID, RxBytes: 900},
		{ID: "obs-neighbour", Timestamp: oldAt, SourceIP: "192.168.88.22", DeviceID: "dev-neighbour",
			DeviceLabel: "Neighbour", Domain: "neighbour.example.test", Category: "Social",
			SignalType: "dns", Router: routerID, RxBytes: 5000},
	})

	member := createMember(t, st, "ranged-member")
	if err := st.LinkUserToNetworkIdentity(member.ID, "ni-ranged"); err != nil {
		t.Fatalf("link member: %v", err)
	}
	token := issueToken(t, h, "ranged-member", model.RoleMember, now)

	from := oldAt.Add(-time.Hour).Format(time.RFC3339)
	to := oldAt.Add(time.Hour).Format(time.RFC3339)
	rec := doAuthed(t, h, http.MethodGet, "/api/v1/report?format=json&from="+from+"&to="+to, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET member ranged report = %d; want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	ov := decodeOverview(t, rec)
	if ov.TotalRxBytes != 300 {
		t.Errorf("member ranged total rx = %d; want 300 (their own in-range traffic only)", ov.TotalRxBytes)
	}
	for _, o := range ov.Observations {
		if o.ID == "obs-neighbour" || o.ID == "obs-member-new" {
			t.Errorf("member ranged report leaked observation %s", o.ID)
		}
	}
}

// AV-021: malformed or inverted bounds are rejected rather than silently ignored.
func TestReportRejectsInvalidWindow(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	token := issueToken(t, h, "root", model.RoleSuperAdmin, time.Now().UTC())

	cases := []string{
		"/api/v1/report?from=not-a-date",
		"/api/v1/report?from=2026-01-02T00:00:00Z&to=2026-01-01T00:00:00Z",
		"/api/v1/report?tz=Mars/Olympus",
	}
	for _, path := range cases {
		rec := doAuthed(t, h, http.MethodGet, path, token)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s = %d; want 400 (body: %s)", path, rec.Code, rec.Body.String())
		}
	}
}

// AV-021: the tz parameter aligns the rolling hourly buckets to that timezone's wall clock.
// A half-hour offset (Asia/Kolkata, UTC+5:30) makes the alignment observable: the anchor hour
// must land on a whole local hour, which is a half hour past the hour in UTC.
func TestReportTimezoneLabelsBuckets(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	token := issueToken(t, h, "root", model.RoleSuperAdmin, time.Now().UTC())

	kolkata, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}

	rec := doAuthed(t, h, http.MethodGet, "/api/v1/report?format=json&tz=Asia/Kolkata", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET tz report = %d; want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	ov := decodeOverview(t, rec)
	if len(ov.TrafficSeries) == 0 {
		t.Fatalf("expected rolling traffic buckets")
	}
	last := ov.TrafficSeries[len(ov.TrafficSeries)-1]
	local := last.BucketStart.In(kolkata)
	if local.Minute() != 0 || local.Second() != 0 {
		t.Errorf("bucket start %s is not on a whole Kolkata hour", local.Format(time.RFC3339))
	}
	if utcMinute := last.BucketStart.UTC().Minute(); utcMinute != 30 {
		t.Errorf("bucket start is %02d minutes past the UTC hour; want 30 for a +05:30 anchor", utcMinute)
	}
}

// AV-021: file formats are offered as downloads; json stays inline for the dashboard.
func TestReportContentDisposition(t *testing.T) {
	h, st := newSQLiteTestHandler(t)
	bootstrapSuperadmin(t, st)
	token := issueToken(t, h, "root", model.RoleSuperAdmin, time.Now().UTC())

	rec := doAuthed(t, h, http.MethodGet, "/api/v1/report?format=csv", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET csv report = %d; want 200", rec.Code)
	}
	cd := rec.Header().Get("Content-Disposition")
	if !strings.Contains(cd, "attachment") || !strings.Contains(cd, ".csv") {
		t.Errorf("csv Content-Disposition = %q; want attachment with .csv", cd)
	}

	rec = doAuthed(t, h, http.MethodGet, "/api/v1/report?format=json", token)
	if cd := rec.Header().Get("Content-Disposition"); cd != "" {
		t.Errorf("json Content-Disposition = %q; want empty", cd)
	}
}
