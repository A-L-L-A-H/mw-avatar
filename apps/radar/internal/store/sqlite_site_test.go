package store

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/avatar-workshop/radar/internal/model"
)

// AV-027 — sites group routers, router site assignments survive persistence and
// snapshot round trips, and deleting a site with assigned routers is refused.

func newSiteTestStore(t *testing.T) *SQLiteStore {
	t.Helper()
	t.Setenv(EncryptionKeyEnv, "")
	st, err := NewSQLiteStore(filepath.Join(t.TempDir(), "radar.db"), false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestSiteCRUD(t *testing.T) {
	st := newSiteTestStore(t)

	saved, err := st.UpsertSite(model.Site{ID: "site-hq", Name: "Headquarters", Description: "Main office", Location: "Jakarta"})
	if err != nil {
		t.Fatalf("upsert site: %v", err)
	}
	if saved.ID != "site-hq" || saved.Name != "Headquarters" {
		t.Fatalf("unexpected saved site: %+v", saved)
	}
	if saved.CreatedAt.IsZero() || saved.UpdatedAt.IsZero() {
		t.Fatalf("site timestamps not set: %+v", saved)
	}

	got, err := st.GetSite("site-hq")
	if err != nil || got == nil {
		t.Fatalf("get site: %v %v", got, err)
	}
	if got.Location != "Jakarta" {
		t.Fatalf("location = %q, want Jakarta", got.Location)
	}

	missing, err := st.GetSite("site-missing")
	if err != nil || missing != nil {
		t.Fatalf("missing site = %v %v, want nil", missing, err)
	}

	sites := st.ListSites()
	if len(sites) != 1 {
		t.Fatalf("sites = %d, want 1", len(sites))
	}

	updated, err := st.UpsertSite(model.Site{ID: "site-hq", Name: "Headquarters", Description: "Renamed"})
	if err != nil {
		t.Fatalf("update site: %v", err)
	}
	if updated.Description != "Renamed" {
		t.Fatalf("description = %q, want Renamed", updated.Description)
	}
	if !updated.CreatedAt.Equal(saved.CreatedAt) {
		t.Fatalf("created_at changed on update: %v -> %v", saved.CreatedAt, updated.CreatedAt)
	}

	deleted, err := st.DeleteSite("site-hq")
	if err != nil || !deleted {
		t.Fatalf("delete site = %v %v, want true", deleted, err)
	}
	if len(st.ListSites()) != 0 {
		t.Fatalf("site still present after delete")
	}
}

func TestSiteNameMustBeUnique(t *testing.T) {
	st := newSiteTestStore(t)
	if _, err := st.UpsertSite(model.Site{ID: "site-a", Name: "HQ"}); err != nil {
		t.Fatalf("upsert site a: %v", err)
	}
	if _, err := st.UpsertSite(model.Site{ID: "site-b", Name: "HQ"}); err == nil {
		t.Fatalf("expected duplicate site name to be rejected")
	}
}

func TestRouterSiteAssignmentLifecycle(t *testing.T) {
	st := newSiteTestStore(t)
	if _, err := st.UpsertSite(model.Site{ID: "site-a", Name: "Site A"}); err != nil {
		t.Fatalf("upsert site: %v", err)
	}

	profile := model.RouterProfile{
		ID: "rtr-1", Name: "Edge A", Vendor: "mikrotik", Host: "192.0.2.1",
		Protocol: "http", Port: 80, PollIntervalSec: 60, Enabled: true,
		SiteID: "site-a", Tags: []string{"edge", "Edge", " "},
	}
	if _, err := st.UpsertRouter(profile); err != nil {
		t.Fatalf("upsert router: %v", err)
	}

	routers := st.ListRouters()
	if len(routers) != 1 {
		t.Fatalf("routers = %d, want 1", len(routers))
	}
	if routers[0].SiteID != "site-a" {
		t.Fatalf("site id = %q, want site-a", routers[0].SiteID)
	}
	if len(routers[0].Tags) != 1 || routers[0].Tags[0] != "edge" {
		t.Fatalf("tags = %v, want [edge]", routers[0].Tags)
	}

	// A router pointing at a non-existent site must be rejected.
	bad := profile
	bad.ID = "rtr-2"
	bad.SiteID = "site-missing"
	if _, err := st.UpsertRouter(bad); err == nil {
		t.Fatalf("expected unknown site to be rejected")
	}

	// A site with assigned routers cannot be deleted.
	if _, err := st.DeleteSite("site-a"); err == nil {
		t.Fatalf("expected delete of assigned site to fail")
	} else if !strings.Contains(err.Error(), "assigned routers") {
		t.Fatalf("unexpected delete error: %v", err)
	}

	// Unassigning the router releases the site for deletion.
	profile.SiteID = ""
	if _, err := st.UpsertRouter(profile); err != nil {
		t.Fatalf("unassign router: %v", err)
	}
	if deleted, err := st.DeleteSite("site-a"); err != nil || !deleted {
		t.Fatalf("delete site = %v %v, want true", deleted, err)
	}
}

func TestSitesSurviveSnapshotRoundTrip(t *testing.T) {
	st := newSiteTestStore(t)
	if _, err := st.UpsertSite(model.Site{ID: "site-a", Name: "Site A", Location: "Bandung"}); err != nil {
		t.Fatalf("upsert site: %v", err)
	}
	if _, err := st.UpsertRouter(model.RouterProfile{
		ID: "rtr-1", Name: "Edge", Vendor: "mikrotik", Host: "192.0.2.5",
		Protocol: "http", Port: 80, PollIntervalSec: 60, Enabled: true, SiteID: "site-a",
	}); err != nil {
		t.Fatalf("upsert router: %v", err)
	}

	snap, err := st.ExportFullSnapshot()
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(snap.Sites) != 1 || snap.Sites[0].ID != "site-a" {
		t.Fatalf("exported sites = %+v", snap.Sites)
	}

	restore := newSiteTestStore(t)
	if err := restore.ImportFullSnapshot(snap); err != nil {
		t.Fatalf("import: %v", err)
	}
	sites := restore.ListSites()
	if len(sites) != 1 || sites[0].Location != "Bandung" {
		t.Fatalf("restored sites = %+v", sites)
	}
	routers := restore.ListRouters()
	if len(routers) != 1 || routers[0].SiteID != "site-a" {
		t.Fatalf("restored routers = %+v", routers)
	}
}
