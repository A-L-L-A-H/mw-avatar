package server

import (
	"time"

	"github.com/avatar-workshop/radar/internal/store"
	"github.com/prometheus/client_golang/prometheus"
)

// runtimeMetrics exposes daemon state that cannot be derived from HTTP counters.
// It is collected on each /metrics scrape so the exposition reflects current
// router and backup state without a second polling loop. Router identifiers are
// deliberately not exported: only aggregate health counts leave the daemon.
type runtimeMetrics struct {
	routerUnhealthy *prometheus.Desc
	deviceCount     *prometheus.Desc
	backupLastOK    *prometheus.Desc
	store           store.Store
}

func newRuntimeMetrics(registry *prometheus.Registry, st store.Store) *runtimeMetrics {
	m := &runtimeMetrics{
		routerUnhealthy: prometheus.NewDesc(
			"radar_routers_unhealthy",
			"Number of configured RADAR routers whose source health is not healthy.",
			nil, nil,
		),
		deviceCount: prometheus.NewDesc(
			"radar_devices_total",
			"Number of devices currently tracked by RADAR.",
			nil, nil,
		),
		backupLastOK: prometheus.NewDesc(
			"radar_backup_last_success_timestamp_seconds",
			"Unix timestamp of the newest successfully recorded local backup, or 0 when none exists.",
			nil, nil,
		),
		store: st,
	}
	registry.MustRegister(m)
	return m
}

// Describe implements prometheus.Collector.
func (m *runtimeMetrics) Describe(ch chan<- *prometheus.Desc) {
	ch <- m.routerUnhealthy
	ch <- m.deviceCount
	ch <- m.backupLastOK
}

// Collect implements prometheus.Collector. Store errors are reported through
// Prometheus scrape errors rather than publishing a misleading zero value.
func (m *runtimeMetrics) Collect(ch chan<- prometheus.Metric) {
	if m.store == nil {
		return
	}

	unhealthy := 0
	for _, profile := range m.store.ListRouters() {
		if !profile.Enabled {
			continue
		}
		health, _, _, err := m.store.GetRouterSourceHealth(profile.ID)
		if err != nil {
			ch <- prometheus.NewInvalidMetric(m.routerUnhealthy, err)
			continue
		}
		if health != "" && health != "healthy" {
			unhealthy++
		}
	}
	ch <- prometheus.MustNewConstMetric(m.routerUnhealthy, prometheus.GaugeValue, float64(unhealthy))

	devices, _ := m.store.Snapshot()
	ch <- prometheus.MustNewConstMetric(m.deviceCount, prometheus.GaugeValue, float64(len(devices)))

	var lastOK float64
	backups, err := m.store.ListBackupMetadata(1)
	if err != nil {
		ch <- prometheus.NewInvalidMetric(m.backupLastOK, err)
	} else if len(backups) > 0 && backups[0] != nil {
		lastOK = float64(backups[0].CreatedAt.UTC().Unix())
	}
	ch <- prometheus.MustNewConstMetric(m.backupLastOK, prometheus.GaugeValue, lastOK)
}

// backupStaleAfter is the default threshold used by the shipped alert rule. It
// leaves two daily backup windows to recover before paging an operator.
const backupStaleAfter = 48 * time.Hour
