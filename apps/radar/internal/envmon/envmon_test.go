package envmon

import (
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

func TestCollectRealSignalsWithoutFabricatedSensors(t *testing.T) {
	cfg := model.EnvMonitorConfig{
		Enabled:                true,
		IncludeHostInterfaces:  true,
		IncludeRuntimeMetrics:  true,
		IncludeCollectorHealth: true,
		IncludeStorageHealth:   true,
	}
	snap := Collect(cfg, time.Now().UTC().Add(-5*time.Second), "", nil, nil, true)
	if !snap.Enabled {
		t.Fatalf("expected monitoring enabled")
	}
	if snap.DataMode != "demo-seeded" {
		t.Fatalf("expected demo-seeded dataMode, got %q", snap.DataMode)
	}
	if snap.Capabilities.PhysicalHardwareSensors {
		t.Fatalf("physicalHardwareSensors must remain false; RADAR must never fabricate sensors")
	}
	if snap.Runtime.NumCPU < 1 {
		t.Fatalf("expected real NumCPU >= 1")
	}
	if snap.Storage.Mode != "memory-only" {
		t.Fatalf("expected memory-only storage mode when dataFile is empty")
	}
}
