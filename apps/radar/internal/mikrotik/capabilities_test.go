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
	// CHR 7.16.2 answers the bare /rest/ppp path with 400 "no such command" while
	// /rest/ppp/active works; the probe must follow the path RADAR actually reads.
	mux.HandleFunc("/rest/ppp", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"detail":"no such command","error":400}`))
	})
	mux.HandleFunc("/rest/ppp/active", func(w http.ResponseWriter, r *http.Request) {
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

// AV-017 lab finding (RouterOS CHR 7.16.2): REST encodes every numeric property as a JSON
// string, so float64-only assertions silently produced zero memory, CPU and interface values.
func TestDiscoveryParsesStringEncodedNumbers(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/rest/system/resource", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"board-name":"CHR QEMU Standard PC",
			"architecture-name":"x86_64",
			"version":"7.16.2 (stable)",
			"build-time":"2024-11-26 12:09:40",
			"cpu-count":"1",
			"cpu-frequency":"3691",
			"cpu-load":"7",
			"free-memory":"65208320",
			"total-memory":"268435456",
			"free-hdd-space":"74711040",
			"total-hdd-space":"93564928",
			"uptime":"1w2d03:04:05"
		}`))
	})
	mux.HandleFunc("/rest/interface", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{
			"name":"ether1","type":"ether","mtu":"1500","running":true,
			"rx-byte":"1200","tx-byte":"3400","rx-packet":"9","tx-packet":"10"
		}]`))
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()

	client, err := NewClient(ClientConfig{BaseURL: ts.URL})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	identity, err := client.DiscoverIdentity(context.Background())
	if err != nil {
		t.Fatalf("DiscoverIdentity: %v", err)
	}
	if identity.CPUCount != 1 || identity.CPUFrequency != 3691 || identity.CPULoad != 7 {
		t.Fatalf("identity CPU fields = (%d,%d,%d), want (1,3691,7)",
			identity.CPUCount, identity.CPUFrequency, identity.CPULoad)
	}
	if identity.FreeMemory != 65208320 || identity.TotalMemory != 268435456 {
		t.Fatalf("identity memory = (%d,%d), want (65208320,268435456)",
			identity.FreeMemory, identity.TotalMemory)
	}

	resources, err := client.DiscoverResources(context.Background())
	if err != nil {
		t.Fatalf("DiscoverResources: %v", err)
	}
	if resources.MemoryUsage != 75 {
		t.Fatalf("MemoryUsage = %d, want 75", resources.MemoryUsage)
	}
	if resources.UptimeSeconds != 1*7*24*3600+2*24*3600+3*3600+4*60+5 {
		t.Fatalf("UptimeSeconds = %d", resources.UptimeSeconds)
	}

	interfaces, err := client.DiscoverInterfaces(context.Background())
	if err != nil {
		t.Fatalf("DiscoverInterfaces: %v", err)
	}
	if len(interfaces) != 1 {
		t.Fatalf("interfaces = %d, want 1", len(interfaces))
	}
	iface := interfaces[0]
	if iface.MTU != 1500 || iface.RxBytes != 1200 || iface.TxBytes != 3400 || !iface.Running {
		t.Fatalf("interface = %+v, want parsed MTU/counters/running", iface)
	}
}
