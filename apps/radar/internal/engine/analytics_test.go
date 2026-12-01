package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/store"
)

func TestBuildOverviewAndReports(t *testing.T) {
	fixed := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	devices, observations := store.DefaultSeed(fixed)
	overview := BuildOverview(devices, observations, fixed)

	if overview.ActiveDevices != len(devices) {
		t.Fatalf("expected %d active devices, got %d", len(devices), overview.ActiveDevices)
	}
	if overview.TotalSignals != len(observations) {
		t.Fatalf("expected %d signals, got %d", len(observations), overview.TotalSignals)
	}
	if overview.TotalRxBytes <= 0 || overview.TotalTxBytes <= 0 {
		t.Fatalf("expected positive total bandwidth, got rx=%d tx=%d", overview.TotalRxBytes, overview.TotalTxBytes)
	}
	if len(overview.Categories) == 0 {
		t.Fatal("expected non-empty categories")
	}

	md, contentType, err := FormatReport(overview, "markdown")
	if err != nil {
		t.Fatalf("markdown report failed: %v", err)
	}
	if !strings.Contains(contentType, "text/markdown") || !strings.Contains(md, "# RADAR Usage Report") {
		t.Errorf("unexpected markdown report output")
	}

	csvOut, _, err := FormatReport(overview, "csv")
	if err != nil {
		t.Fatalf("csv report failed: %v", err)
	}
	if !strings.Contains(csvOut, "device_label,owner,group") {
		t.Errorf("unexpected csv header")
	}
}
