package router

import (
	"testing"
	"time"
)

// AV-020 — polling delays must back off on failure, stay bounded, and jitter around the base.
func TestNextPollDelay(t *testing.T) {
	base := 60 * time.Second

	if got := NextPollDelay(base, 0, 0.5); got != base {
		t.Fatalf("success delay = %v, want %v at the jitter midpoint", got, base)
	}
	if got := NextPollDelay(base, 0, 0); got != 54*time.Second {
		t.Fatalf("minimum jitter delay = %v, want 54s", got)
	}
	if got := NextPollDelay(base, 0, 0.9999); got > 66*time.Second {
		t.Fatalf("maximum jitter delay = %v, want <= 66s", got)
	}

	if got := NextPollDelay(base, 1, 0.5); got != 2*base {
		t.Fatalf("one failure delay = %v, want %v", got, 2*base)
	}
	if got := NextPollDelay(base, 2, 0.5); got != 4*base {
		t.Fatalf("two failure delay = %v, want %v", got, 4*base)
	}
	if got := NextPollDelay(base, 9, 0.5); got != 8*base {
		t.Fatalf("deep failure delay = %v, want the 8x cap %v", got, 8*base)
	}

	// A very slow configured router must not be polled faster than its interval.
	if got := NextPollDelay(time.Hour, 4, 0.5); got != time.Hour {
		t.Fatalf("slow router delay = %v, want 1h", got)
	}

	// An enormous backoff is clamped to the absolute ceiling.
	if got := NextPollDelay(5*time.Minute, 3, 0.5); got != maxPollDelay {
		t.Fatalf("clamped delay = %v, want %v", got, maxPollDelay)
	}

	if got := NextPollDelay(0, 0, 0.5); got != time.Minute {
		t.Fatalf("zero base delay = %v, want 1m", got)
	}
}
