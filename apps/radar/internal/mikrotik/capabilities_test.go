package mikrotik

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// AV-017: capability discovery must report only what the router actually answered. The
// previous implementation claimed REST unconditionally and appended a fixed endpoint list,
// advertising commands that may not exist on the device.
func TestDiscoverCapabilitiesReportsObservedSupport(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/system/identity", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"lab-router"}`))
	})
	mux.HandleFunc("/rest/ip/hotspot", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	mux.HandleFunc("/rest/ppp", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[]`))
	})
	mux.HandleFunc("/rest/ip/dns", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("/rest/ip/dhcp-server", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[]`))
	})
	mux.HandleFunc("/rest/ip/traffic-flow", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"9"}`))
	})
	mux.HandleFunc("/rest/system/package", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"name":"routeros"}]`))
	})
	mux.HandleFunc("/rest", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"path":"/rest/ip/dhcp-server/lease"}]`))
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()

	client, err := NewClient(ClientConfig{BaseURL: ts.URL, Username: "radar", Password: "secret"})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	caps, err := client.DiscoverCapabilities(context.Background())
	if err != nil {
		t.Fatalf("DiscoverCapabilities: %v", err)
	}

	if !caps.SupportsREST {
		t.Error("SupportsREST = false; want true after a successful REST read")
	}
	if caps.SupportsAPI || caps.SupportsAPISSL {
		t.Error("binary API reported as supported although this client never speaks it")
	}
	if caps.SupportsHotspot {
		t.Error("SupportsHotspot = true; the hotspot menu returned 404")
	}
	if !caps.SupportsPPP {
		t.Error("SupportsPPP = false; the ppp menu answered")
	}
	if !caps.SupportsDHCP || !caps.SupportsDNS {
		t.Error("DHCP/DNS menus answered but were not reported as supported")
	}
	if !caps.SupportsTrafficFlow || !caps.SupportsNetFlow || !caps.SupportsIPFIX {
		t.Errorf("traffic-flow version 9 should map to NetFlow+IPFIX, got %+v", caps)
	}
	if len(caps.RESTEndpoints) != 1 || caps.RESTEndpoints[0] != "/rest/ip/dhcp-server/lease" {
		t.Errorf("RESTEndpoints = %v; want only the endpoint the router reported", caps.RESTEndpoints)
	}
	if len(caps.SupportedPackages) != 1 || caps.SupportedPackages[0] != "routeros" {
		t.Errorf("SupportedPackages = %v; want [routeros]", caps.SupportedPackages)
	}
}

func TestDiscoverCapabilitiesUnreachableRouterClaimsNothing(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer ts.Close()

	client, err := NewClient(ClientConfig{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	caps, err := client.DiscoverCapabilities(context.Background())
	if err != nil {
		t.Fatalf("DiscoverCapabilities: %v", err)
	}
	if caps.SupportsREST {
		t.Error("SupportsREST = true although no REST call succeeded")
	}
	if len(caps.RESTEndpoints) != 0 {
		t.Errorf("RESTEndpoints = %v; want none", caps.RESTEndpoints)
	}
	if caps.SupportsHotspot || caps.SupportsPPP || caps.SupportsDHCP || caps.SupportsDNS {
		t.Errorf("unsupported feature claimed: %+v", caps)
	}
}
