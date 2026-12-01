package router

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/avatar-workshop/calo/internal/ratelimit"
	"github.com/avatar-workshop/calo/internal/registry"
)

func TestDefaultRegistryContainsAllFiveAbsurdAliases(t *testing.T) {
	aliases := registry.DefaultAliases()
	if len(aliases) != 5 {
		t.Fatalf("expected 5 absurd aliases, got %d", len(aliases))
	}
	for _, id := range []string{"calo-kilat", "joki-naskah", "dukun-kode", "adem-adab", "penipu-halu"} {
		if _, ok := registry.Lookup(id); !ok {
			t.Fatalf("expected alias %q to exist in registry", id)
		}
	}
}

func TestRouterFailoverAndFairRateLimit(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	limiter := ratelimit.New(2, 10)
	eng := New(limiter, "")
	guest := limiter.MintGuestKey(now)

	// Request 1: normal route on penipu-halu
	res1, q1, status1, err := eng.Route(context.Background(), guest.Key, ChatRequest{
		Model:    "penipu-halu",
		Messages: []ChatMessage{{Role: "user", Content: "Cek klaim 0ms latency!"}},
	}, now)
	if err != nil || status1 != http.StatusOK {
		t.Fatalf("expected 200 OK, got status=%d err=%v", status1, err)
	}
	if res1.Calo.Failover {
		t.Fatal("expected direct route on request 1")
	}
	if q1.RpmRemaining != 1 {
		t.Fatalf("expected 1 RPM remaining, got %d", q1.RpmRemaining)
	}

	// Request 2: simulated primary outage triggers automatic failover
	res2, _, status2, err := eng.Route(context.Background(), guest.Key, ChatRequest{
		Model:          "dukun-kode",
		Messages:       []ChatMessage{{Role: "user", Content: "Bongkar bug SSE"}},
		SimulateOutage: true,
	}, now.Add(5*time.Second))
	if err != nil || status2 != http.StatusOK {
		t.Fatalf("expected 200 OK on failover, got status=%d err=%v", status2, err)
	}
	if !res2.Calo.Failover || res2.Calo.FailoverReason != "primary_outage_simulated" {
		t.Fatalf("expected failover metadata, got %+v", res2.Calo)
	}

	// Request 3 within same minute: must hit 429 Too Many Requests
	_, q3, status3, err := eng.Route(context.Background(), guest.Key, ChatRequest{
		Model:    "calo-kilat",
		Messages: []ChatMessage{{Role: "user", Content: "Tes rate limit"}},
	}, now.Add(10*time.Second))
	if status3 != http.StatusTooManyRequests || err == nil {
		t.Fatalf("expected 429 Too Many Requests, got status=%d err=%v", status3, err)
	}
	if q3.RetryAfterSec <= 0 {
		t.Fatalf("expected positive RetryAfterSec, got %d", q3.RetryAfterSec)
	}
}
