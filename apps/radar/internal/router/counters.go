package router

import "sync"

// CounterSample is one reading of a router session counter. RouterOS reports byte counters as
// cumulative totals for the lifetime of a session, so the value must be differenced between
// polls before it can be used as traffic volume.
type CounterSample struct {
	RxBytes       int64
	TxBytes       int64
	UptimeSeconds int64
}

// CounterDelta is the traffic observed between two samples of the same session.
type CounterDelta struct {
	RxBytes int64
	TxBytes int64
	// Reset reports that the underlying counter restarted (the router rebooted, the session
	// was re-established, or the counter wrapped). In that case the deltas equal the current
	// sample: the new counter's whole value is new traffic, and the pre-reset value must not be
	// subtracted.
	Reset bool
}

// DeltaCounters differences two cumulative counter readings.
//
// A counter that moved backwards cannot be trusted as a delta; it signals a reset, and the
// current value is returned as the delta instead of a negative number. A missing previous
// sample (prev == 0 with cur > 0) is not missing data: it is the first observation of this
// counter, so the whole current value is new traffic. That distinction is why this function
// takes raw values rather than treating zero as "unknown".
func DeltaCounters(prev, cur int64) (delta int64, reset bool) {
	if cur < prev {
		return cur, true
	}
	return cur - prev, false
}

// SessionCounterTracker keeps the last observed sample per session so cumulative RouterOS
// counters can be differenced across polls. It is safe for concurrent use.
//
// A session whose uptime went backwards is treated as a new session (the router rebooted or
// the client reconnected), which resets the counter baseline even if the byte counters happen
// to have grown.
type SessionCounterTracker struct {
	mu   sync.Mutex
	last map[string]CounterSample
}

// NewSessionCounterTracker creates an empty tracker.
func NewSessionCounterTracker() *SessionCounterTracker {
	return &SessionCounterTracker{last: make(map[string]CounterSample)}
}

// Observe records a sample for key and returns the traffic since the previous sample.
//
// The first sample for a key reports its full value as the delta (never zero), because the
// bytes accumulated before RADAR first saw the session are still real traffic.
func (t *SessionCounterTracker) Observe(key string, cur CounterSample) CounterDelta {
	t.mu.Lock()
	defer t.mu.Unlock()

	prev, seen := t.last[key]
	t.last[key] = cur
	if !seen {
		return CounterDelta{RxBytes: cur.RxBytes, TxBytes: cur.TxBytes}
	}

	// A session that reports a smaller uptime than before was restarted (router reboot or
	// reconnect); its byte counters belong to a new lifetime and must not be differenced
	// against the old ones.
	if cur.UptimeSeconds > 0 && prev.UptimeSeconds > 0 && cur.UptimeSeconds < prev.UptimeSeconds {
		return CounterDelta{RxBytes: cur.RxBytes, TxBytes: cur.TxBytes, Reset: true}
	}

	rx, rxReset := DeltaCounters(prev.RxBytes, cur.RxBytes)
	tx, txReset := DeltaCounters(prev.TxBytes, cur.TxBytes)
	return CounterDelta{RxBytes: rx, TxBytes: tx, Reset: rxReset || txReset}
}

// Forget drops the tracked baseline for a key whose session has ended, so a later session that
// reuses the same identifier starts from its own counters.
func (t *SessionCounterTracker) Forget(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.last, key)
}
