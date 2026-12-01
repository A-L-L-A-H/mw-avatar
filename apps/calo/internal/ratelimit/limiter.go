package ratelimit

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"sync"
	"time"
)

// QuotaSnapshot describes a guest key's current rate-limit window state.
type QuotaSnapshot struct {
	Key             string `json:"key"`
	RpmLimit        int    `json:"rpmLimit"`
	RpmUsed         int    `json:"rpmUsed"`
	RpmRemaining    int    `json:"rpmRemaining"`
	DailyLimit      int    `json:"dailyLimit"`
	DailyUsed       int    `json:"dailyUsed"`
	DailyRemaining  int    `json:"dailyRemaining"`
	RetryAfterSec   int    `json:"retryAfterSec"`
	ResetMinuteAt   string `json:"resetMinuteAt"`
	ResetDayAt      string `json:"resetDayAt"`
	Allowed         bool   `json:"allowed"`
	LimitReason     string `json:"limitReason,omitempty"`
}

type bucket struct {
	minuteHits []time.Time
	dayKey     string
	dayHits    int
}

// Limiter enforces fair public RPM + daily request caps per guest API key.
type Limiter struct {
	mu         sync.Mutex
	rpmLimit   int
	dailyLimit int
	buckets    map[string]*bucket
}

// New constructs a fair public rate limiter with default 6 RPM and 30 requests/day.
func New(rpmLimit, dailyLimit int) *Limiter {
	if rpmLimit <= 0 {
		rpmLimit = 6
	}
	if dailyLimit <= 0 {
		dailyLimit = 30
	}
	return &Limiter{
		rpmLimit:   rpmLimit,
		dailyLimit: dailyLimit,
		buckets:    make(map[string]*bucket),
	}
}

// MintGuestKey issues a fresh instant guest key (`calo-guest-xxxxxxxx`).
func (l *Limiter) MintGuestKey(now time.Time) QuotaSnapshot {
	raw := make([]byte, 4)
	_, _ = rand.Read(raw)
	key := "calo-guest-" + hex.EncodeToString(raw)

	l.mu.Lock()
	defer l.mu.Unlock()
	l.getOrCreateLocked(key, now)
	return l.inspectLocked(key, now, true, "")
}

// Inspect returns the quota snapshot for a key without consuming a request slot.
func (l *Limiter) Inspect(key string, now time.Time) QuotaSnapshot {
	l.mu.Lock()
	defer l.mu.Unlock()
	clean := normalizeKey(key)
	b := l.getOrCreateLocked(clean, now)
	l.pruneLocked(b, now)
	allowed := len(b.minuteHits) < l.rpmLimit && b.dayHits < l.dailyLimit
	reason := ""
	if b.dayHits >= l.dailyLimit {
		reason = "daily_quota_exceeded"
	} else if len(b.minuteHits) >= l.rpmLimit {
		reason = "rpm_limit_exceeded"
	}
	return l.inspectLocked(clean, now, allowed, reason)
}

// Allow checks and consumes 1 request slot for the provided key.
func (l *Limiter) Allow(key string, now time.Time) QuotaSnapshot {
	l.mu.Lock()
	defer l.mu.Unlock()
	clean := normalizeKey(key)
	b := l.getOrCreateLocked(clean, now)
	l.pruneLocked(b, now)

	if b.dayHits >= l.dailyLimit {
		return l.inspectLocked(clean, now, false, "daily_quota_exceeded")
	}
	if len(b.minuteHits) >= l.rpmLimit {
		return l.inspectLocked(clean, now, false, "rpm_limit_exceeded")
	}

	b.minuteHits = append(b.minuteHits, now.UTC())
	b.dayHits++
	return l.inspectLocked(clean, now, true, "")
}

// ResetKey clears usage counters for a single guest key (useful for local sandbox testing).
func (l *Limiter) ResetKey(key string, now time.Time) QuotaSnapshot {
	l.mu.Lock()
	defer l.mu.Unlock()
	clean := normalizeKey(key)
	l.buckets[clean] = &bucket{
		minuteHits: make([]time.Time, 0),
		dayKey:     now.UTC().Format("2006-01-02"),
		dayHits:    0,
	}
	return l.inspectLocked(clean, now, true, "")
}

func (l *Limiter) getOrCreateLocked(key string, now time.Time) *bucket {
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{
			minuteHits: make([]time.Time, 0, l.rpmLimit),
			dayKey:     now.UTC().Format("2006-01-02"),
		}
		l.buckets[key] = b
	}
	return b
}

func (l *Limiter) pruneLocked(b *bucket, now time.Time) {
	utc := now.UTC()
	cutoff := utc.Add(-time.Minute)
	kept := b.minuteHits[:0]
	for _, ts := range b.minuteHits {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	b.minuteHits = kept

	today := utc.Format("2006-01-02")
	if b.dayKey != today {
		b.dayKey = today
		b.dayHits = 0
	}
}

func (l *Limiter) inspectLocked(key string, now time.Time, allowed bool, reason string) QuotaSnapshot {
	utc := now.UTC()
	b := l.getOrCreateLocked(key, utc)
	l.pruneLocked(b, utc)

	rpmUsed := len(b.minuteHits)
	rpmRem := l.rpmLimit - rpmUsed
	if rpmRem < 0 {
		rpmRem = 0
	}
	dayRem := l.dailyLimit - b.dayHits
	if dayRem < 0 {
		dayRem = 0
	}

	resetMin := utc.Add(time.Minute)
	retrySec := 0
	if rpmUsed >= l.rpmLimit && len(b.minuteHits) > 0 {
		resetMin = b.minuteHits[0].Add(time.Minute)
		diff := int(resetMin.Sub(utc).Seconds()) + 1
		if diff < 1 {
			diff = 1
		}
		retrySec = diff
	}

	nextDay := time.Date(utc.Year(), utc.Month(), utc.Day()+1, 0, 0, 0, 0, time.UTC)
	if reason == "daily_quota_exceeded" {
		retrySec = int(nextDay.Sub(utc).Seconds())
		if retrySec < 60 {
			retrySec = 60
		}
	}

	return QuotaSnapshot{
		Key:            key,
		RpmLimit:       l.rpmLimit,
		RpmUsed:        rpmUsed,
		RpmRemaining:   rpmRem,
		DailyLimit:     l.dailyLimit,
		DailyUsed:      b.dayHits,
		DailyRemaining: dayRem,
		RetryAfterSec:  retrySec,
		ResetMinuteAt:  resetMin.Format(time.RFC3339),
		ResetDayAt:     nextDay.Format(time.RFC3339),
		Allowed:        allowed,
		LimitReason:    reason,
	}
}

func normalizeKey(raw string) string {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "calo-guest-public"
	}
	if len(cleaned) > 64 {
		cleaned = cleaned[:64]
	}
	return cleaned
}
