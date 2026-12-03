package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// AV-018 — a failed discovery section must be reported as unavailable, not silently omitted.
func TestDiscoverRouterReportsUnavailableSections(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	result, err := collectorForServer(t, srv).DiscoverRouter(context.Background())
	if err != nil {
		t.Fatalf("DiscoverRouter: %v", err)
	}
	if result.DiscoveredAt.IsZero() {
		t.Fatal("DiscoveredAt was not set")
	}
	for _, section := range []string{"identity", "interfaces", "resources"} {
		if !contains(result.Unavailable, section) {
			t.Errorf("Unavailable = %v, want it to include %q", result.Unavailable, section)
		}
	}
	if result.Capabilities == nil {
		t.Fatal("capabilities result missing")
	}
	if result.Capabilities.SupportsREST {
		t.Fatal("REST claimed support after every probe returned 404")
	}
}

// AV-019 — HotSpot sessions become network identities and device sessions with source,
// router, and timestamps; the login name is not promoted to a hostname or an app user.
func TestCollectIdentitiesMapsHotspotSession(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/ip/hotspot/active", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{
			".id": "*1",
			"user": "guest-voucher-17",
			"address": "192.168.88.50",
			"mac-address": "AA:BB:CC:DD:EE:01",
			"uptime": "1h2m3s",
			"bytes-in": 1000,
			"bytes-out": 2000
		}]`))
	})
	mux.HandleFunc("/rest/ppp/active", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	identities, sessions, err := collectorForServer(t, srv).CollectIdentities(context.Background())
	if err != nil {
		t.Fatalf("CollectIdentities: %v", err)
	}
	if len(identities) != 1 || len(sessions) != 1 {
		t.Fatalf("got %d identities and %d sessions, want 1 and 1", len(identities), len(sessions))
	}

	id := identities[0]
	if id.SourceType != "hotspot" || id.RouterID != "rtr-lab" {
		t.Fatalf("identity source/router = %q/%q", id.SourceType, id.RouterID)
	}
	if !strings.HasPrefix(id.ID, "ni-rtr-lab-") {
		t.Fatalf("identity ID = %q, want a deterministic router-scoped ID", id.ID)
	}
	if id.MACAddress != "AA:BB:CC:DD:EE:01" || id.IPAddress != "192.168.88.50" {
		t.Fatalf("identity address fields = %+v", id)
	}
	if id.Hostname != "" {
		t.Fatalf("hotspot login name was promoted to hostname: %q", id.Hostname)
	}
	if id.Username != "guest-voucher-17" {
		t.Fatalf("identity username = %q", id.Username)
	}
	if id.FirstSeen.IsZero() || id.LastSeen.IsZero() || !id.IsActive {
		t.Fatalf("identity timestamps/state = %+v", id)
	}

	session := sessions[0]
	if session.NetworkIdentityID != id.ID {
		t.Fatalf("session identity link = %q, want %q", session.NetworkIdentityID, id.ID)
	}
	if session.SessionType != "hotspot" || session.SessionID != "*1" {
		t.Fatalf("session type/id = %q/%q", session.SessionType, session.SessionID)
	}
	if session.UptimeSeconds != 3723 {
		t.Fatalf("uptime seconds = %d, want 3723", session.UptimeSeconds)
	}
	if session.RxBytes != 1000 || session.TxBytes != 2000 {
		t.Fatalf("session counters = %d/%d", session.RxBytes, session.TxBytes)
	}
}

// AV-019 — when both identity sources are unreadable the collection fails visibly.
func TestCollectIdentitiesFailsWhenBothSourcesFail(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	_, _, err := collectorForServer(t, srv).CollectIdentities(context.Background())
	if err == nil {
		t.Fatal("expected an error when hotspot and PPP endpoints both fail")
	}
	if !strings.Contains(err.Error(), "identity collection failed") {
		t.Fatalf("error = %q, want an identity collection failure", err)
	}
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}
