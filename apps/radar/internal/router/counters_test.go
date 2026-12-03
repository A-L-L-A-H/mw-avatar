package router

import "testing"

func TestDeltaCountersNormal(t *testing.T) {
	delta, reset := DeltaCounters(1000, 2500)
	if reset {
		t.Fatalf("normal growth must not report reset")
	}
	if delta != 1500 {
		t.Fatalf("delta = %d, want 1500", delta)
	}
}

func TestDeltaCountersUnchanged(t *testing.T) {
	delta, reset := DeltaCounters(2500, 2500)
	if reset || delta != 0 {
		t.Fatalf("unchanged counters: delta=%d reset=%v, want 0 false", delta, reset)
	}
}

func TestDeltaCountersWrap(t *testing.T) {
	// Counter moved backwards: the new value is the whole delta, never a negative number.
	delta, reset := DeltaCounters(5000, 120)
	if !reset {
		t.Fatalf("backwards counter must report reset")
	}
	if delta != 120 {
		t.Fatalf("delta = %d, want 120 (current value after reset)", delta)
	}
}

func TestDeltaCountersFromZero(t *testing.T) {
	// A previous reading of zero with a positive current reading is real growth, not a reset.
	delta, reset := DeltaCounters(0, 900)
	if reset {
		t.Fatalf("growth from zero must not report reset")
	}
	if delta != 900 {
		t.Fatalf("delta = %d, want 900", delta)
	}
}

func TestTrackerFirstSampleIsFullValue(t *testing.T) {
	tr := NewSessionCounterTracker()
	d := tr.Observe("s1", CounterSample{RxBytes: 400, TxBytes: 100, UptimeSeconds: 60})
	if d.Reset {
		t.Fatalf("first sample must not report reset")
	}
	if d.RxBytes != 400 || d.TxBytes != 100 {
		t.Fatalf("first sample delta = (%d,%d), want (400,100)", d.RxBytes, d.TxBytes)
	}
}

func TestTrackerDifferencesAcrossSamples(t *testing.T) {
	tr := NewSessionCounterTracker()
	tr.Observe("s1", CounterSample{RxBytes: 400, TxBytes: 100, UptimeSeconds: 60})
	d := tr.Observe("s1", CounterSample{RxBytes: 900, TxBytes: 250, UptimeSeconds: 120})
	if d.Reset {
		t.Fatalf("steady session must not report reset")
	}
	if d.RxBytes != 500 || d.TxBytes != 150 {
		t.Fatalf("delta = (%d,%d), want (500,150)", d.RxBytes, d.TxBytes)
	}
}

func TestTrackerDetectsRebootByUptime(t *testing.T) {
	tr := NewSessionCounterTracker()
	tr.Observe("s1", CounterSample{RxBytes: 10000, TxBytes: 4000, UptimeSeconds: 3600})
	// Router rebooted: uptime restarted even though the byte counters also restarted lower.
	d := tr.Observe("s1", CounterSample{RxBytes: 30, TxBytes: 10, UptimeSeconds: 5})
	if !d.Reset {
		t.Fatalf("uptime going backwards must report reset")
	}
	if d.RxBytes != 30 || d.TxBytes != 10 {
		t.Fatalf("reset delta = (%d,%d), want (30,10)", d.RxBytes, d.TxBytes)
	}
}

func TestTrackerDetectsByteCounterResetWithoutUptime(t *testing.T) {
	tr := NewSessionCounterTracker()
	tr.Observe("s1", CounterSample{RxBytes: 1000, TxBytes: 500})
	d := tr.Observe("s1", CounterSample{RxBytes: 200, TxBytes: 50})
	if !d.Reset {
		t.Fatalf("backwards byte counters must report reset")
	}
	if d.RxBytes != 200 || d.TxBytes != 50 {
		t.Fatalf("reset delta = (%d,%d), want (200,50)", d.RxBytes, d.TxBytes)
	}
}

func TestTrackerForgetStartsFresh(t *testing.T) {
	tr := NewSessionCounterTracker()
	tr.Observe("s1", CounterSample{RxBytes: 1000, TxBytes: 500})
	tr.Forget("s1")
	d := tr.Observe("s1", CounterSample{RxBytes: 70, TxBytes: 20})
	if d.Reset {
		t.Fatalf("reappearing session after Forget must not report reset")
	}
	if d.RxBytes != 70 || d.TxBytes != 20 {
		t.Fatalf("delta after Forget = (%d,%d), want full (70,20)", d.RxBytes, d.TxBytes)
	}
}

func TestTrackerKeysAreIndependent(t *testing.T) {
	tr := NewSessionCounterTracker()
	tr.Observe("a", CounterSample{RxBytes: 100, TxBytes: 10})
	tr.Observe("b", CounterSample{RxBytes: 900, TxBytes: 90})
	d := tr.Observe("a", CounterSample{RxBytes: 150, TxBytes: 20})
	if d.RxBytes != 50 || d.TxBytes != 10 {
		t.Fatalf("key a delta = (%d,%d), want (50,10)", d.RxBytes, d.TxBytes)
	}
}
