package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/avatar-workshop/radar/internal/alerting"
	"github.com/avatar-workshop/radar/internal/backupverify"
	"github.com/avatar-workshop/radar/internal/classifier"
	"github.com/avatar-workshop/radar/internal/edge"
	"github.com/avatar-workshop/radar/internal/engine"
	"github.com/avatar-workshop/radar/internal/mikrotik"
	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/netflow"
	"github.com/avatar-workshop/radar/internal/router"
	"github.com/avatar-workshop/radar/internal/scheduler"
	"github.com/avatar-workshop/radar/internal/server"
	"github.com/avatar-workshop/radar/internal/store"
	"github.com/avatar-workshop/radar/internal/syslog"
	"github.com/google/uuid"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "doctor":
		err = runDoctor(os.Args[2:])
	case "serve":
		err = runServe(os.Args[2:])
	case "setup":
		err = runSetup(os.Args[2:])
	case "reset-password":
		err = runResetPassword(os.Args[2:])
	case "analyze":
		err = runAnalyze(os.Args[2:])
	case "classify":
		err = runClassify(os.Args[2:])
	case "report":
		err = runReport(os.Args[2:])
	case "backup":
		err = runBackup(os.Args[2:])
	case "restore":
		err = runRestore(os.Args[2:])
	case "restore-drill":
		err = runRestoreDrill(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("radar %s (AVATAR Independent Systems Workshop)\n", model.Version)
		return
	case "help", "-h", "--help":
		printUsage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "radar error: %v\n", err)
		os.Exit(1)
	}
}

func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	defaultAddr := os.Getenv("RADAR_LISTEN_ADDR")
	if defaultAddr == "" {
		defaultAddr = "127.0.0.1:8787"
	}
	defaultData := os.Getenv("RADAR_DATA_FILE")

	addr := fs.String("addr", defaultAddr, "HTTP listen address (defaults to loopback 127.0.0.1:8787)")
	dataFile := fs.String("data", defaultData, "SQLite database file path (required)")
	seed := fs.Bool("seed", true, "seed deterministic MikroTik workshop data when store is empty")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*dataFile) == "" {
		return errors.New("--data is required for SQLite persistence")
	}

	// Structured logging setup: JSON in production (or when RADAR_LOG_FORMAT=json), text otherwise.
	logFormat := strings.ToLower(strings.TrimSpace(os.Getenv("RADAR_LOG_FORMAT")))
	var logger *slog.Logger
	if logFormat == "json" {
		logger = slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
			AddSource: true,
			Level:     slog.LevelInfo,
		}))
	} else {
		logger = slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
			AddSource: true,
			Level:     slog.LevelInfo,
		}))
	}
	slog.SetDefault(logger)

	st, err := store.NewSQLiteStore(*dataFile, *seed)
	if err != nil {
		return err
	}
	defer st.Close()

	// Optional one-shot MikroTik RouterOS pull when configured via environment variables.
	if routerURL := strings.TrimSpace(os.Getenv("RADAR_MIKROTIK_URL")); routerURL != "" {
		client, err := mikrotik.NewClient(mikrotik.ClientConfig{
			BaseURL:  routerURL,
			Username: os.Getenv("RADAR_MIKROTIK_USER"),
			Password: os.Getenv("RADAR_MIKROTIK_PASSWORD"),
			Timeout:  8 * time.Second,
		})
		if err != nil {
			slog.Error("mikrotik collector skipped", "error", err)
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			if leases, err := client.FetchDHCPLeases(ctx); err == nil {
				st.UpsertDevices(leases)
			}
			if dnsObs, err := client.FetchDNSCache(ctx, "mikrotik-rest"); err == nil {
				st.AddObservations(dnsObs)
			}
			cancel()
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start periodic collector loop for persisted enabled routers (cleanly stops on ctx cancel).
	pollSeconds := 60
	if rawPoll := strings.TrimSpace(os.Getenv("RADAR_POLL_INTERVAL_SECONDS")); rawPoll != "" {
		if parsed, err := strconv.Atoi(rawPoll); err == nil && parsed >= 10 && parsed <= 3600 {
			pollSeconds = parsed
		}
	}
	go startRouterPoller(ctx, st, time.Duration(pollSeconds)*time.Second, alerting.NewWebhookDispatcherFromEnv())

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           server.NewHandler(st),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	setupState, hasSuperuser, _ := st.SetupStatus()

	// Start edge forwarder when RADAR_EDGE_ENDPOINT is configured (AV-028)
	var edgeForwarder *edge.EdgeForwarder
	if edgeEndpoint := strings.TrimSpace(os.Getenv("RADAR_EDGE_ENDPOINT")); edgeEndpoint != "" {
		edgeCfg := edge.LoadEdgeForwarderConfigFromEnv()
		ef, err := edge.NewEdgeForwarder(edgeCfg, st)
		if err != nil {
			slog.Error("edge forwarder init failed", "error", err)
		} else {
			edgeForwarder = ef
			edgeForwarder.Start(ctx)
			slog.Info("edge forwarder started", "endpoint", edgeEndpoint, "site", edgeCfg.SiteID, "router", edgeCfg.RouterID)
		}
	}

	// Start backup scheduler when enabled via environment variables
	var backupScheduler *scheduler.BackupScheduler
	backupCfg := scheduler.LoadBackupSchedulerConfigFromEnv(st)
	backupScheduler = scheduler.NewBackupScheduler(backupCfg)

	errCh := make(chan error, 1)
	go func() {
		mode := "onboarding-pending"
		if hasSuperuser {
			mode = "auth-protected"
		} else if setupState.LegacyDetected {
			mode = "legacy-state-preserved"
		}
		slog.Info("radar listening", "version", model.Version, "addr", *addr, "mode", mode)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if backupScheduler != nil {
			backupScheduler.Stop()
		}
		if edgeForwarder != nil {
			edgeForwarder.Stop()
		}
		return err
	case <-ctx.Done():
		if backupScheduler != nil {
			backupScheduler.Stop()
		}
		if edgeForwarder != nil {
			edgeForwarder.Stop()
		}
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	}
}

func startRouterPoller(ctx context.Context, st *store.SQLiteStore, fallbackInterval time.Duration, alerts alerting.Dispatcher) {
	if fallbackInterval <= 0 {
		fallbackInterval = 60 * time.Second
	}
	// The ticker only wakes the loop; each router's own interval, backoff, and jitter decide
	// whether that router is actually polled.
	tick := 5 * time.Second
	if fallbackInterval < tick {
		tick = fallbackInterval
	}
	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	// schedules holds the earliest time each router may be polled again.
	schedules := make(map[string]time.Time)

	// RouterOS session byte counters are cumulative. The tracker keeps the previous sample per
	// router session so a counter reset (router reboot, reconnected client, wrap) does not
	// silently rewrite a session's stored totals, and so the delta since the last poll can be
	// reported in collector health.
	tracker := router.NewSessionCounterTracker()
	// rowIDs maps a router session key to the current device_sessions row, which changes when a
	// counter reset forces the old row to be closed and a fresh one to be started.
	rowIDs := make(map[string]string)
	// seenKeys holds the session keys observed in the previous poll per router, so keys for
	// sessions that disappeared can be dropped.
	seenKeys := make(map[string]map[string]struct{})

	// Traffic aggregation tickers (hourly + daily)
	hourlyTicker := time.NewTicker(1 * time.Hour)
	defer hourlyTicker.Stop()
	dailyTicker := time.NewTicker(24 * time.Hour)
	defer dailyTicker.Stop()

	// AV-023: per-router NetFlow/IPFIX UDP receivers. A receiver is created only for routers
	// with NetFlowPort > 0; templates stay in the collector across packets from the same
	// exporter so v9/IPFIX data flowsets can be decoded after their template flowsets.
	flowCollectors := make(map[string]*netflow.NetFlowCollector)
	flowListeners := make(map[string]net.PacketConn)
	startNetFlowListener(ctx, st, flowCollectors, flowListeners)

	// AV-024: per-router syslog UDP receivers, gated by SyslogPort and source allowlists.
	syslogListeners := make(map[string]net.PacketConn)
	startSyslogListener(ctx, st, syslogListeners)

	// AV-023/AV-024: hourly cleanup of flow records and syslog events outside each router's
	// configured retention window.
	retentionTicker := time.NewTicker(1 * time.Hour)
	defer retentionTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			for _, conn := range flowListeners {
				_ = conn.Close()
			}
			for _, conn := range syslogListeners {
				_ = conn.Close()
			}
			return

		case <-ticker.C:
			// Reconcile receivers so routers added, disabled, or reconfigured while the daemon
			// runs start or stop their UDP sockets without a restart.
			startNetFlowListener(ctx, st, flowCollectors, flowListeners)
			startSyslogListener(ctx, st, syslogListeners)

			now := time.Now()
			for _, profile := range st.ListRouters() {
				if !profile.Enabled {
					continue
				}
				if due, ok := schedules[profile.ID]; ok && now.Before(due) {
					continue
				}

				base := time.Duration(profile.PollIntervalSec) * time.Second
				if base <= 0 {
					base = fallbackInterval
				}
				priorHealth, _, consecutiveFailures, _ := st.GetRouterSourceHealth(profile.ID)

				col, err := router.NewCollector(profile, "")
				if err != nil {
					newFailures := consecutiveFailures + 1
					_ = st.UpdateRouterHealth(profile.ID, false, err.Error(), time.Now().UTC())
					_ = st.UpdateRouterSourceHealth(profile.ID, "unhealthy", err.Error(), newFailures)
					dispatchRouterDown(ctx, alerts, profile.ID, priorHealth, err.Error(), newFailures)
					schedules[profile.ID] = time.Now().Add(router.NextPollDelay(base, newFailures, rand.Float64()))
					continue
				}

				// Collect DHCP leases and DNS
				pollCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
				devices, obs, err := col.Collect(pollCtx)
				cancel()

				// Collect identities and sessions (HotSpot, PPP)
				identityCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
				identities, sessions, identErr := col.CollectIdentities(identityCtx)
				cancel()

				if err != nil && identErr != nil {
					newFailures := consecutiveFailures + 1
					healthStatus := "degraded"
					if newFailures >= 3 {
						healthStatus = "unhealthy"
					}
					_ = st.UpdateRouterHealth(profile.ID, false, fmt.Sprintf("dhcp/dns: %v; identities: %v", err, identErr), time.Now().UTC())
					_ = st.UpdateRouterSourceHealth(profile.ID, healthStatus, fmt.Sprintf("dhcp/dns: %v; identities: %v", err, identErr), newFailures)
					if healthStatus == "unhealthy" {
						dispatchRouterDown(ctx, alerts, profile.ID, priorHealth, fmt.Sprintf("dhcp/dns: %v; identities: %v", err, identErr), newFailures)
					}
					schedules[profile.ID] = time.Now().Add(router.NextPollDelay(base, newFailures, rand.Float64()))
					continue
				}

				// Reset failures on success
				_ = st.UpdateRouterSourceHealth(profile.ID, "healthy", "", 0)

				if len(devices) > 0 {
					st.UpsertDevices(devices)
				}
				if len(obs) > 0 {
					st.AddObservations(obs)
				}

				// Persist network identities
				for _, ni := range identities {
					_ = st.UpsertNetworkIdentity(&ni)
				}

				// Persist device sessions, preserving history across counter resets. RouterOS
				// reports session byte counters cumulatively; when a counter restarts (router
				// reboot, reconnected client, wrap) the old row is closed and a new one is
				// started so the lower post-reset totals do not overwrite recorded traffic.
				resetCount := 0
				seen := make(map[string]struct{}, len(sessions))
				for i := range sessions {
					ds := &sessions[i]
					key := profile.ID + "/" + ds.ID
					seen[key] = struct{}{}
					delta := tracker.Observe(key, router.CounterSample{
						RxBytes:       ds.RxBytes,
						TxBytes:       ds.TxBytes,
						UptimeSeconds: ds.UptimeSeconds,
					})

					prevRow, known := rowIDs[key]
					switch {
					case !known:
						// First sighting of this router session: insert under its natural ID.
						rowIDs[key] = ds.ID
					case delta.Reset:
						// Counter restarted under the same session identity: close the old row
						// so its totals stay recorded, then continue under a new row ID.
						_ = st.EndDeviceSession(prevRow, time.Now().UTC())
						ds.ID = prevRow + "-r" + strconv.FormatInt(time.Now().UTC().UnixNano(), 10)
						rowIDs[key] = ds.ID
						resetCount++
					default:
						ds.ID = prevRow
					}
					_ = st.UpsertDeviceSession(ds)
				}

				// Drop tracker state for sessions this router no longer reports. The stored row is
				// left untouched: CollectIdentities swallows per-source errors, so a vanished
				// session may mean the HotSpot or PPP fetch failed rather than that the client
				// disconnected. Only clear the in-memory maps so a later reappearance starts from
				// a fresh baseline instead of being differenced against a stale sample.
				if len(sessions) > 0 {
					prevSeen := seenKeys[profile.ID]
					for key := range prevSeen {
						if _, ok := seen[key]; !ok {
							tracker.Forget(key)
							delete(rowIDs, key)
						}
					}
					seenKeys[profile.ID] = seen
				}

				healthNote := fmt.Sprintf("collected %d devices, %d observations, %d identities, %d sessions", len(devices), len(obs), len(identities), len(sessions))
				if resetCount > 0 {
					healthNote += fmt.Sprintf("; %d session counter reset(s)", resetCount)
				}
				_ = st.UpdateRouterHealth(
					profile.ID,
					true,
					healthNote,
					time.Now().UTC(),
				)
				schedules[profile.ID] = time.Now().Add(router.NextPollDelay(base, 0, rand.Float64()))
			}

		case <-hourlyTicker.C:
			runTrafficAggregation(ctx, st, "hourly")

		case <-dailyTicker.C:
			runTrafficAggregation(ctx, st, "daily")

		case <-retentionTicker.C:
			enforceFlowRetention(st)
			enforceSyslogRetention(st)
			if res, err := st.EnforceRetention(time.Now().UTC()); err != nil {
				fmt.Printf("retention: enforcement failed: %v\n", err)
			} else if res.ObservationsDeleted+res.TrafficBucketsDeleted+res.DeviceSessionsDeleted+res.AuditLogsDeleted+res.EdgeSyncDeleted+res.EdgeSpoolDeleted > 0 {
				_ = st.WriteAuditLog(&model.AuditLogEntry{
					ActorUsername: "system",
					Action:        "retention.scheduled_purge",
					TargetType:    "database",
					Details: fmt.Sprintf("obs=%d buckets=%d sessions=%d audit=%d edgeSync=%d edgeSpool=%d",
						res.ObservationsDeleted, res.TrafficBucketsDeleted, res.DeviceSessionsDeleted,
						res.AuditLogsDeleted, res.EdgeSyncDeleted, res.EdgeSpoolDeleted),
				})
			}
		}
	}
}

// startNetFlowListener reconciles one UDP socket per configured router and feeds packets into a
// dedicated collector. CIDR allowlists are checked on each packet against the source address.
// It is safe to call repeatedly: routers added or removed while the daemon runs are picked up on
// the next reconcile instead of requiring a restart.
func startNetFlowListener(ctx context.Context, st *store.SQLiteStore, collectors map[string]*netflow.NetFlowCollector, conns map[string]net.PacketConn) {
	desired := make(map[string]model.RouterProfile)
	for _, profile := range st.ListRouters() {
		if profile.NetFlowPort > 0 && profile.Enabled {
			desired[profile.ID] = profile
		}
	}
	// Close receivers whose router lost its NetFlow configuration, was disabled, or was deleted.
	for routerID, conn := range conns {
		if _, ok := desired[routerID]; ok {
			continue
		}
		_ = conn.Close()
		delete(conns, routerID)
		delete(collectors, routerID)
	}

	for routerID, profile := range desired {
		if _, ok := conns[routerID]; ok {
			continue
		}
		addr := fmt.Sprintf("0.0.0.0:%d", profile.NetFlowPort)
		conn, err := net.ListenPacket("udp", addr)
		if err != nil {
			fmt.Printf("netflow: router %s port %d: %v\n", routerID, profile.NetFlowPort, err)
			continue
		}
		conns[routerID] = conn

		collector := netflow.NewNetFlowCollector(routerID, nil)
		collector.SetStore(st)
		collectors[routerID] = collector

		var allowed []*net.IPNet
		for _, cidr := range profile.NetFlowAllowedCIDRs {
			_, parsed, err := net.ParseCIDR(strings.TrimSpace(cidr))
			if err != nil {
				fmt.Printf("netflow: router %s invalid CIDR %q: %v\n", routerID, cidr, err)
				continue
			}
			allowed = append(allowed, parsed)
		}

		go func(routerID string, conn net.PacketConn, collector *netflow.NetFlowCollector, allowed []*net.IPNet) {
			buf := make([]byte, 65536)
			for {
				n, remote, err := conn.ReadFrom(buf)
				if err != nil {
					if ctx.Err() == nil {
						fmt.Printf("netflow: %s listener stopped: %v\n", routerID, err)
					}
					return
				}
				if len(allowed) > 0 {
					host, _, err := net.SplitHostPort(remote.String())
					if err != nil {
						continue
					}
					ip := net.ParseIP(host)
					permitted := false
					for _, network := range allowed {
						if network.Contains(ip) {
							permitted = true
							break
						}
					}
					if !permitted {
						continue
					}
				}
				if _, err := collector.ProcessPacket(buf[:n], remote); err != nil {
					fmt.Printf("netflow: %s packet from %s: %v\n", routerID, remote, err)
				}
			}
		}(routerID, conn, collector, allowed)
	}
}

// enforceFlowRetention deletes flow records outside each router's configured retention window.
// A zero retention value means "keep forever".
func enforceFlowRetention(st *store.SQLiteStore) {
	for _, profile := range st.ListRouters() {
		if profile.NetFlowRetentionDays <= 0 {
			continue
		}
		cutoff := time.Now().UTC().AddDate(0, 0, -profile.NetFlowRetentionDays)
		deleted := st.DeleteFlowRecordsBefore(profile.ID, cutoff)
		if deleted > 0 {
			fmt.Printf("netflow: router %s removed %d expired flow record(s)\n", profile.ID, deleted)
		}
	}
}

// startSyslogListener opens one UDP socket per configured router and persists minimized
// events. Source allowlists are enforced exactly like the NetFlow receiver.
func startSyslogListener(ctx context.Context, st *store.SQLiteStore, conns map[string]net.PacketConn) {
	desired := make(map[string]model.RouterProfile)
	for _, profile := range st.ListRouters() {
		if profile.SyslogPort > 0 && profile.Enabled {
			desired[profile.ID] = profile
		}
	}
	for routerID, conn := range conns {
		if _, ok := desired[routerID]; ok {
			continue
		}
		_ = conn.Close()
		delete(conns, routerID)
	}

	for routerID, profile := range desired {
		if _, ok := conns[routerID]; ok {
			continue
		}
		addr := fmt.Sprintf("0.0.0.0:%d", profile.SyslogPort)
		conn, err := net.ListenPacket("udp", addr)
		if err != nil {
			fmt.Printf("syslog: router %s port %d: %v\n", routerID, profile.SyslogPort, err)
			continue
		}
		conns[routerID] = conn

		var allowed []*net.IPNet
		for _, cidr := range profile.SyslogAllowedCIDRs {
			_, parsed, err := net.ParseCIDR(strings.TrimSpace(cidr))
			if err != nil {
				fmt.Printf("syslog: router %s invalid CIDR %q: %v\n", routerID, cidr, err)
				continue
			}
			allowed = append(allowed, parsed)
		}

		go func(routerID string, conn net.PacketConn, allowed []*net.IPNet) {
			buf := make([]byte, 65536)
			for {
				n, remote, err := conn.ReadFrom(buf)
				if err != nil {
					if ctx.Err() == nil {
						fmt.Printf("syslog: %s listener stopped: %v\n", routerID, err)
					}
					return
				}
				host, _, err := net.SplitHostPort(remote.String())
				if err != nil {
					continue
				}
				if len(allowed) > 0 {
					ip := net.ParseIP(host)
					permitted := false
					for _, network := range allowed {
						if network.Contains(ip) {
							permitted = true
							break
						}
					}
					if !permitted {
						continue
					}
				}
				receivedAt := time.Now().UTC()
				event, err := syslog.ParseMessage(string(buf[:n]), receivedAt)
				if err != nil {
					continue
				}
				st.UpsertSyslogEvents([]model.SyslogEvent{{
					ID:         uuid.NewString(),
					RouterID:   routerID,
					SourceIP:   host,
					Facility:   event.Facility,
					Severity:   event.Severity,
					Timestamp:  event.Timestamp,
					Hostname:   event.Hostname,
					AppName:    event.AppName,
					Message:    event.Message,
					ReceivedAt: receivedAt,
					CreatedAt:  receivedAt,
				}})
			}
		}(profile.ID, conn, allowed)
	}
}

// enforceSyslogRetention deletes syslog events outside each router's configured retention window.
func enforceSyslogRetention(st *store.SQLiteStore) {
	for _, profile := range st.ListRouters() {
		if profile.SyslogRetentionDays <= 0 {
			continue
		}
		cutoff := time.Now().UTC().AddDate(0, 0, -profile.SyslogRetentionDays)
		deleted := st.DeleteSyslogEventsBefore(profile.ID, cutoff)
		if deleted > 0 {
			fmt.Printf("syslog: router %s removed %d expired event(s)\n", profile.ID, deleted)
		}
	}
}

func runTrafficAggregation(ctx context.Context, st *store.SQLiteStore, bucketType string) {
	now := time.Now().UTC()
	var bucketStart, bucketEnd time.Time

	switch bucketType {
	case "daily":
		bucketStart = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		bucketEnd = bucketStart.AddDate(0, 0, 1)
	default:
		bucketType = "hourly"
		bucketStart = now.Truncate(time.Hour)
		bucketEnd = bucketStart.Add(time.Hour)
	}

	_, obs := st.Snapshot()

	for _, profile := range st.ListRouters() {
		if !profile.Enabled {
			continue
		}

		uniqueDevices := make(map[string]bool)
		uniqueSessions := make(map[string]bool)
		var totalRx, totalTx int64
		var packetCount int64

		for _, o := range obs {
			if o.Router == profile.Name && !o.Timestamp.Before(bucketStart) && o.Timestamp.Before(bucketEnd) {
				totalRx += o.RxBytes
				totalTx += o.TxBytes
				packetCount++
				uniqueDevices[o.DeviceID] = true
				if o.SignalType == "hotspot" || o.SignalType == "ppp" {
					uniqueSessions[o.DeviceID] = true
				}
			}
		}

		if packetCount == 0 {
			continue
		}

		tb := &model.TrafficBucket{
			ID:             fmt.Sprintf("tb-%s-%s-%d", profile.ID, bucketType, bucketStart.Unix()),
			RouterID:       profile.ID,
			BucketType:     bucketType,
			BucketStart:    bucketStart,
			BucketEnd:      bucketEnd,
			RxBytes:        totalRx,
			TxBytes:        totalTx,
			TotalBytes:     totalRx + totalTx,
			PacketCount:    packetCount,
			UniqueDevices:  len(uniqueDevices),
			UniqueSessions: len(uniqueSessions),
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		_ = st.UpsertTrafficBucket(tb)
	}
}

func runSetup(args []string) error {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("RADAR_DATA_FILE"), "SQLite database file path (required)")
	username := fs.String("username", "", "initial superuser username (3-64 chars)")
	email := fs.String("email", "", "optional superuser email")
	password := fs.String("password", "", "initial superuser password (min 10 chars; or set RADAR_SETUP_PASSWORD)")
	routerName := fs.String("router-name", "", "optional initial MikroTik router name")
	routerHost := fs.String("router-host", "", "optional initial MikroTik router IP or hostname")
	routerPort := fs.Int("router-port", 80, "optional router REST port")
	routerProtocol := fs.String("router-protocol", "http", "optional router protocol (http or https)")
	routerUser := fs.String("router-user", "", "optional router username")
	routerPassEnv := fs.String("router-pass-env", "RADAR_MIKROTIK_PASSWORD", "env var holding router password")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*dataFile) == "" {
		return errors.New("--data is required to persist initial superuser setup")
	}
	pwd := *password
	if pwd == "" {
		pwd = os.Getenv("RADAR_SETUP_PASSWORD")
	}

	st, err := store.NewSQLiteStore(*dataFile, false)
	if err != nil {
		return err
	}
	defer st.Close()
	var initialRouter *model.RouterProfile
	if strings.TrimSpace(*routerHost) != "" {
		name := strings.TrimSpace(*routerName)
		if name == "" {
			name = "mikrotik-primary"
		}
		initialRouter = &model.RouterProfile{
			Name:            name,
			Vendor:          "mikrotik",
			Host:            strings.TrimSpace(*routerHost),
			Protocol:        strings.TrimSpace(*routerProtocol),
			Port:            *routerPort,
			Username:        strings.TrimSpace(*routerUser),
			PasswordEnvVar:  strings.TrimSpace(*routerPassEnv),
			PollIntervalSec: 60,
			Enabled:         true,
		}
	}
	if err := st.CompleteSetup(*username, *email, pwd, initialRouter); err != nil {
		return err
	}
	fmt.Printf("RADAR setup completed for superuser %q (environment monitoring enabled, persisted to %s)\n", strings.TrimSpace(*username), *dataFile)
	return nil
}

func runResetPassword(args []string) error {
	fs := flag.NewFlagSet("reset-password", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("RADAR_DATA_FILE"), "SQLite database file path (required)")
	username := fs.String("username", "", "superuser username (optional when updating existing)")
	password := fs.String("password", "", "new superuser password (min 10 chars; or set RADAR_RESET_PASSWORD)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*dataFile) == "" {
		return errors.New("--data is required for password recovery")
	}
	pwd := *password
	if pwd == "" {
		pwd = os.Getenv("RADAR_RESET_PASSWORD")
	}
	st, err := store.NewSQLiteStore(*dataFile, false)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.ResetSuperuserPassword(*username, pwd); err != nil {
		return err
	}
	fmt.Printf("RADAR superuser password updated safely in %s\n", *dataFile)
	return nil
}

func runAnalyze(args []string) error {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	filePath := fs.String("file", "", "path to MikroTik syslog/DNS/CSV file (or '-' for stdin)")
	routerLabel := fs.String("router", "mikrotik-cli", "router label for parsed signals")
	format := fs.String("format", "markdown", "output format: markdown, json, or csv")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*filePath) == "" {
		return errors.New("--file is required (pass '-' to read from stdin)")
	}

	var raw []byte
	var err error
	if *filePath == "-" {
		raw, err = io.ReadAll(io.LimitReader(os.Stdin, 4<<20))
	} else {
		raw, err = os.ReadFile(*filePath)
	}
	if err != nil {
		return err
	}

	batch := mikrotik.ParseLines(string(raw), *routerLabel, time.Now().UTC())
	st, err := store.NewSQLiteStore("", false)
	if err != nil {
		return err
	}
	defer st.Close()
	st.UpsertDevices(batch.Devices)
	st.AddObservations(batch.Observations)

	devices, obs := st.Snapshot()
	overview := engine.BuildOverview(devices, obs, time.Now().UTC())
	out, _, err := engine.FormatReport(overview, *format)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

func runClassify(args []string) error {
	if len(args) == 0 {
		return errors.New("provide one or more domains to classify")
	}
	results := make([]model.ClassificationResult, 0, len(args))
	for _, domain := range args {
		results = append(results, classifier.Classify(domain))
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(results)
}

func runReport(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("RADAR_DATA_FILE"), "SQLite database file path")
	format := fs.String("format", "markdown", "output format: markdown, json, or csv")
	seed := fs.Bool("seed", true, "fall back to demo seed data if no state file exists")
	if err := fs.Parse(args); err != nil {
		return err
	}

	st, err := store.NewSQLiteStore(*dataFile, *seed)
	if err != nil {
		return err
	}
	defer st.Close()
	devices, obs := st.Snapshot()
	overview := engine.BuildOverview(devices, obs, time.Now().UTC())
	out, _, err := engine.FormatReport(overview, *format)
	if err != nil {
		return err
	}
	fmt.Println(out)
	return nil
}

// dispatchRouterDown emits only on entry to an unhealthy state. Repeated
// unhealthy polls keep their backoff but do not spam the operator webhook.
func dispatchRouterDown(ctx context.Context, dispatcher alerting.Dispatcher, routerID, priorHealth, lastError string, failures int) {
	if dispatcher == nil || priorHealth == "unhealthy" {
		return
	}
	if err := dispatcher.Dispatch(ctx, alerting.RouterHealthEvent{
		RouterID:            routerID,
		Health:              "unhealthy",
		LastError:           lastError,
		ConsecutiveFailures: failures,
		Timestamp:           time.Now().UTC(),
	}); err != nil {
		slog.Warn("router-down alert dispatch failed", "router_id", routerID, "error", err)
	}
}

func runBackup(args []string) error {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("RADAR_DATA_FILE"), "SQLite database file path (required)")
	output := fs.String("output", "", "backup output file (default: radar-backup-<timestamp>.json)")
	description := fs.String("description", "", "optional backup description")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*dataFile) == "" {
		return errors.New("--data is required for backup")
	}
	st, err := store.NewSQLiteStore(*dataFile, false)
	if err != nil {
		return err
	}
	defer st.Close()

	snap, err := st.ExportFullSnapshot()
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}

	outPath := strings.TrimSpace(*output)
	if outPath == "" {
		outPath = "radar-backup-" + time.Now().UTC().Format("20060102-150405") + ".json"
	}
	if err := os.WriteFile(outPath, raw, 0o600); err != nil {
		return err
	}

	hash := sha256.Sum256(raw)
	bm := &model.BackupMetadata{
		ID:               "bk-" + time.Now().UTC().Format("20060102-150405"),
		Filename:         outPath,
		SizeBytes:        int64(len(raw)),
		SHA256:           hex.EncodeToString(hash[:]),
		DeviceCount:      len(snap.Devices),
		ObservationCount: len(snap.Observations),
		RouterCount:      len(snap.Routers),
		UserCount:        len(snap.Users),
		CreatedAt:        time.Now().UTC(),
		Description:      *description,
	}
	if err := st.CreateBackupMetadata(bm); err != nil {
		return err
	}
	fmt.Printf("RADAR backup saved to %s (%d bytes, sha256=%s)\n", outPath, bm.SizeBytes, bm.SHA256)
	// Offsite transfer is opt-in. A remote failure must not turn a successful
	// local backup into a failed command.
	if err := scheduler.TransferOffsite(outPath); err != nil {
		slog.Warn("offsite backup transfer failed", "error", err)
		fmt.Fprintf(os.Stderr, "RADAR local backup saved but offsite transfer failed: %v\n", err)
	}
	return nil
}

func runRestore(args []string) error {
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	dataFile := fs.String("data", os.Getenv("RADAR_DATA_FILE"), "SQLite database file path (required)")
	input := fs.String("input", "", "backup JSON file to restore (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*dataFile) == "" || strings.TrimSpace(*input) == "" {
		return errors.New("--data and --input are required for restore")
	}
	raw, err := os.ReadFile(*input)
	if err != nil {
		return err
	}
	var snap model.StateSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return fmt.Errorf("invalid backup JSON: %w", err)
	}

	st, err := store.NewSQLiteStore(*dataFile, false)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.ImportFullSnapshot(snap); err != nil {
		return err
	}
	fmt.Printf("RADAR restored %d devices, %d observations, %d routers, %d users from %s\n",
		len(snap.Devices), len(snap.Observations), len(snap.Routers), len(snap.Users), *input)
	return nil
}

// runRestoreDrill verifies a backup file's SHA256 (if given), schema, and restores it
// into an isolated in-memory SQLite store without modifying any production database.
func runRestoreDrill(args []string) error {
	fs := flag.NewFlagSet("restore-drill", flag.ContinueOnError)
	input := fs.String("input", "", "backup JSON or SQLite .db file to verify (required)")
	expectedSHA := fs.String("sha256", "", "optional expected SHA256 hex digest")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*input) == "" {
		return errors.New("--input is required for restore-drill")
	}

	raw, err := os.ReadFile(*input)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	actualSHA := hex.EncodeToString(sum[:])
	if strings.TrimSpace(*expectedSHA) != "" && !strings.EqualFold(actualSHA, strings.TrimSpace(*expectedSHA)) {
		return fmt.Errorf("SHA256 mismatch: expected %s, got %s", *expectedSHA, actualSHA)
	}

	if strings.EqualFold(filepath.Ext(*input), ".db") {
		result, err := backupverify.Verify(*input)
		if err != nil {
			return fmt.Errorf("restore drill failed: %w", err)
		}
		fmt.Printf("RADAR restore-drill PASSED (sqlite): sha256=%s integrity=%s", actualSHA, result.Integrity)
		for _, table := range backupverify.RequiredTables {
			fmt.Printf(" %s=%d", table, result.RowCounts[table])
		}
		fmt.Println()
		return nil
	}

	var snap model.StateSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return fmt.Errorf("invalid backup JSON: %w", err)
	}

	drillDir, err := os.MkdirTemp("", "radar-restore-drill-*")
	if err != nil {
		return fmt.Errorf("create drill temp dir: %w", err)
	}
	defer os.RemoveAll(drillDir)

	drillStore, err := store.NewSQLiteStore(drillDir+string(os.PathSeparator)+"drill.db", false)
	if err != nil {
		return fmt.Errorf("init isolated drill store: %w", err)
	}
	defer drillStore.Close()

	if err := drillStore.ImportFullSnapshot(snap); err != nil {
		return fmt.Errorf("restore drill failed: %w", err)
	}

	devices, obs := drillStore.Snapshot()
	routers := drillStore.ListRouters()
	fmt.Printf("RADAR restore-drill PASSED: sha256=%s version=%s devices=%d observations=%d routers=%d users=%d\n",
		actualSHA, snap.Version, len(devices), len(obs), len(routers), len(snap.Users))
	return nil
}

func printUsage() {
	fmt.Println(`RADAR — MikroTik-First Network Analytics Engine (Go)

Usage:
  radar serve          [--addr 127.0.0.1:8787] [--data ./data/radar.db] [--seed=true]
  radar setup          --data ./data/radar.db --username <name> [--router-host 192.168.88.1]
  radar reset-password --data ./data/radar.db [--username <name>]
  radar analyze        --file <path|-> [--router mikrotik-cli] [--format markdown|json|csv]
  radar classify       <domain> [domain...]
  radar report         [--data ./data/radar.db] [--format markdown|json|csv]
  radar backup         --data ./data/radar.db [--output backup.json] [--description "..."]
  radar restore        --data ./data/radar.db --input backup.json
  radar restore-drill  --input backup.json|backup.db [--sha256 <hex>]
  radar doctor         --data ./data/radar.db
  radar version`)
}
