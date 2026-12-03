package server

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// loginLimiter is a small in-memory sliding-window limiter for authentication attempts.
// RADAR runs as a single daemon per installation, so process-local state is sufficient.
type loginLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	max      int
	window   time.Duration
}

func newLoginLimiter(max int, window time.Duration) *loginLimiter {
	return &loginLimiter{
		attempts: make(map[string][]time.Time),
		max:      max,
		window:   window,
	}
}

// allow records an attempt for key and reports whether it is within the limit. When the
// limit is exceeded it returns the time remaining before the oldest attempt expires.
func (l *loginLimiter) allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-l.window)
	previous := l.attempts[key]
	recent := previous[:0]
	for _, ts := range previous {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	if len(recent) >= l.max {
		retry := recent[0].Add(l.window).Sub(now)
		if retry < time.Second {
			retry = time.Second
		}
		l.attempts[key] = recent
		return false, retry
	}
	l.attempts[key] = append(recent, now)
	l.pruneLocked(now)
	return true, 0
}

// reset clears the counter for key after a successful authentication.
func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	delete(l.attempts, key)
	l.mu.Unlock()
}

// pruneLocked drops empty or fully expired buckets so a long-running daemon cannot grow
// its limiter map without bound. It runs at most once per window per new attempt.
func (l *loginLimiter) pruneLocked(now time.Time) {
	if len(l.attempts) < 512 {
		return
	}
	cutoff := now.Add(-l.window)
	for key, stamps := range l.attempts {
		keep := false
		for _, ts := range stamps {
			if ts.After(cutoff) {
				keep = true
				break
			}
		}
		if !keep {
			delete(l.attempts, key)
		}
	}
}

// clientIP returns the effective client address. Forwarded headers are honoured only when
// the direct peer is loopback (a local reverse proxy); otherwise the socket address is used
// so a remote caller cannot spoof its identity.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if isLoopbackHost(host) {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			if first := strings.TrimSpace(strings.Split(xff, ",")[0]); first != "" {
				return first
			}
		}
		if xr := strings.TrimSpace(r.Header.Get("X-Real-IP")); xr != "" {
			return xr
		}
	}
	return host
}

func isLoopbackHost(host string) bool {
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// isDirectLoopback reports whether the request came directly from this machine with no
// proxy headers, i.e. a local operator rather than a proxied remote caller.
func isDirectLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if !isLoopbackHost(host) {
		return false
	}
	return strings.TrimSpace(r.Header.Get("X-Forwarded-For")) == "" &&
		strings.TrimSpace(r.Header.Get("X-Real-IP")) == ""
}
