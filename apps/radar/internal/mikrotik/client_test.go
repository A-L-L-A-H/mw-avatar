package mikrotik

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// AV-020 data integrity: DNS cache entries are query signals. RouterOS reports no bytes for
// them, so the observations must carry zero bytes instead of fabricated values that inflate
// traffic totals.
func TestFetchDNSCacheReportsNoInventedBytes(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/ip/dns/cache" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`[{"name":"api.github.com","type":"A"},{"name":"rr1.googlevideo.com","type":"A"}]`))
	}))
	defer ts.Close()

	client, err := NewClient(ClientConfig{BaseURL: ts.URL, Username: "radar", Password: "secret"})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	obs, err := client.FetchDNSCache(context.Background(), "lab-router")
	if err != nil {
		t.Fatalf("FetchDNSCache: %v", err)
	}
	if len(obs) != 2 {
		t.Fatalf("got %d observations; want 2", len(obs))
	}
	for _, o := range obs {
		if o.RxBytes != 0 || o.TxBytes != 0 {
			t.Errorf("DNS observation %s carries invented bytes rx=%d tx=%d", o.Domain, o.RxBytes, o.TxBytes)
		}
		if o.SignalType != "dns" || o.Category == "" {
			t.Errorf("DNS observation missing signal/category: %+v", o)
		}
	}
	if obs[0].Domain != "api.github.com" || obs[0].Category != "Dev & Cloud" {
		t.Errorf("unexpected first observation: %+v", obs[0])
	}
}
