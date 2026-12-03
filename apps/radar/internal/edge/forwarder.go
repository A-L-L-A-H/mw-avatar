package edge

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/avatar-workshop/radar/internal/store"
)

// EdgeForwarderConfig holds configuration for the edge forwarder.
type EdgeForwarderConfig struct {
	// CentralEndpoint is the full URL of the central RADAR sync endpoint (e.g., https://radar.example.com/api/v1/sync/batch)
	CentralEndpoint string
	// EdgeToken is the shared secret for X-Radar-Edge-Token authentication
	EdgeToken string
	// SiteID and RouterID identify this edge collector
	SiteID   string
	RouterID string

	// mTLS client certificate paths (optional; if absent, falls back to shared secret header)
	ClientCertPath string // RADAR_EDGE_CLIENT_CERT
	ClientKeyPath  string // RADAR_EDGE_CLIENT_KEY
	CACertPath     string // RADAR_EDGE_CA_CERT

	// Spool behavior
	MaxRetries     int           // maximum retry attempts per batch (default 10)
	BaseBackoff    time.Duration // base backoff for exponential retry (default 2s)
	MaxBackoff     time.Duration // maximum backoff cap (default 5m)
	BatchSizeLimit int           // max observations/devices per batch (default 1000)
	BatchByteLimit int           // max batch body bytes (default 4 MiB)

	// Polling
	PollInterval time.Duration // how often to check spool for work (default 5s)
}

// DefaultEdgeForwarderConfig returns a config with sensible defaults.
func DefaultEdgeForwarderConfig() EdgeForwarderConfig {
	return EdgeForwarderConfig{
		MaxRetries:     10,
		BaseBackoff:    2 * time.Second,
		MaxBackoff:     5 * time.Minute,
		BatchSizeLimit: 1000,
		BatchByteLimit: 4 << 20,
		PollInterval:   5 * time.Second,
	}
}

// LoadEdgeForwarderConfigFromEnv reads edge forwarder configuration from environment variables.
func LoadEdgeForwarderConfigFromEnv() EdgeForwarderConfig {
	cfg := DefaultEdgeForwarderConfig()
	cfg.CentralEndpoint = strings.TrimSpace(os.Getenv("RADAR_EDGE_ENDPOINT"))
	cfg.EdgeToken = strings.TrimSpace(os.Getenv("RADAR_EDGE_SYNC_SECRET"))
	cfg.SiteID = strings.TrimSpace(os.Getenv("RADAR_EDGE_SITE_ID"))
	cfg.RouterID = strings.TrimSpace(os.Getenv("RADAR_EDGE_ROUTER_ID"))
	cfg.ClientCertPath = strings.TrimSpace(os.Getenv("RADAR_EDGE_CLIENT_CERT"))
	cfg.ClientKeyPath = strings.TrimSpace(os.Getenv("RADAR_EDGE_CLIENT_KEY"))
	cfg.CACertPath = strings.TrimSpace(os.Getenv("RADAR_EDGE_CA_CERT"))
	if v := strings.TrimSpace(os.Getenv("RADAR_EDGE_MAX_RETRIES")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.MaxRetries = n
		}
	}
	if v := strings.TrimSpace(os.Getenv("RADAR_EDGE_BASE_BACKOFF")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.BaseBackoff = d
		}
	}
	if v := strings.TrimSpace(os.Getenv("RADAR_EDGE_MAX_BACKOFF")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.MaxBackoff = d
		}
	}
	if v := strings.TrimSpace(os.Getenv("RADAR_EDGE_POLL_INTERVAL")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.PollInterval = d
		}
	}
	return cfg
}

// EdgeSpoolStore defines the store operations needed by EdgeForwarder.
type EdgeSpoolStore interface {
	GetPendingEdgeSpool(limit int) ([]model.EdgeSpoolEntry, error)
	InsertEdgeSpool(entry model.EdgeSpoolEntry) error
	MarkEdgeSpoolSent(id string) error
	UpdateEdgeSpoolAttempt(id string, attempt int, nextAttempt time.Time, lastError string) error
	PoisonEdgeSpool(id string, reason string) error
}

// EdgeForwarder manages durable spooling and retry forwarding of edge sync batches to a central RADAR.
type EdgeForwarder struct {
	cfg      EdgeForwarderConfig
	store    store.Store
	client   *http.Client
	mu       sync.Mutex
	stopOnce sync.Once
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

// NewEdgeForwarder creates a new edge forwarder with the given config and store.
func NewEdgeForwarder(cfg EdgeForwarderConfig, st store.Store) (*EdgeForwarder, error) {
	if strings.TrimSpace(cfg.CentralEndpoint) == "" {
		return nil, errors.New("edge forwarder: central endpoint is required")
	}
	if (cfg.ClientCertPath != "") != (cfg.ClientKeyPath != "") {
		return nil, errors.New("edge forwarder: both client cert and client key are required for mTLS")
	}
	if strings.TrimSpace(cfg.EdgeToken) == "" && cfg.ClientCertPath == "" {
		return nil, errors.New("edge forwarder: either edge token or mTLS client cert is required")
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 10
	}
	if cfg.BaseBackoff <= 0 {
		cfg.BaseBackoff = 2 * time.Second
	}
	if cfg.MaxBackoff <= 0 {
		cfg.MaxBackoff = 5 * time.Minute
	}
	if cfg.BatchSizeLimit <= 0 {
		cfg.BatchSizeLimit = 1000
	}
	if cfg.BatchByteLimit <= 0 {
		cfg.BatchByteLimit = 4 << 20
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 5 * time.Second
	}

	httpClient, err := buildHTTPClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("edge forwarder: build http client: %w", err)
	}

	return &EdgeForwarder{
		cfg:    cfg,
		store:  st,
		client: httpClient,
		stopCh: make(chan struct{}),
	}, nil
}

func buildHTTPClient(cfg EdgeForwarderConfig) (*http.Client, error) {
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}

	if cfg.ClientCertPath != "" && cfg.ClientKeyPath != "" {
		cert, err := tls.LoadX509KeyPair(cfg.ClientCertPath, cfg.ClientKeyPath)
		if err != nil {
			return nil, fmt.Errorf("load client cert/key: %w", err)
		}
		tlsConfig.Certificates = []tls.Certificate{cert}
	}

	if cfg.CACertPath != "" {
		caPEM, err := os.ReadFile(cfg.CACertPath)
		if err != nil {
			return nil, fmt.Errorf("read CA cert: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(caPEM) {
			return nil, errors.New("CA cert pool: no valid certificates parsed")
		}
		tlsConfig.RootCAs = pool
	}

	transport := &http.Transport{
		TLSClientConfig:       tlsConfig,
		MaxIdleConns:          2,
		IdleConnTimeout:       30 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	return &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}, nil
}

// Start begins the forwarder background loop.
func (f *EdgeForwarder) Start(ctx context.Context) {
	f.mu.Lock()
	if f.stopCh == nil {
		f.stopCh = make(chan struct{})
	}
	f.mu.Unlock()

	f.wg.Add(1)
	go f.run(ctx)
}

// Stop signals the forwarder to stop and waits for it to exit.
func (f *EdgeForwarder) Stop() {
	f.stopOnce.Do(func() {
		close(f.stopCh)
	})
	f.wg.Wait()
}

func (f *EdgeForwarder) run(ctx context.Context) {
	defer f.wg.Done()

	ticker := time.NewTicker(f.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-f.stopCh:
			return
		case <-ticker.C:
			f.FlushOnce(ctx)
		}
	}
}

// FlushOnce processes up to 10 due batches from the spool.
func (f *EdgeForwarder) FlushOnce(ctx context.Context) {
	spoolStore, ok := f.store.(EdgeSpoolStore)
	if !ok {
		return
	}

	batches, err := spoolStore.GetPendingEdgeSpool(10)
	if err != nil {
		fmt.Printf("edge: get pending spool: %v\n", err)
		return
	}
	for _, entry := range batches {
		select {
		case <-ctx.Done():
			return
		case <-f.stopCh:
			return
		default:
		}
		if err := f.deliverEntry(ctx, spoolStore, entry); err != nil {
			fmt.Printf("edge: deliver batch %s: %v\n", entry.BatchID, err)
		}
	}
}

// deliverEntry attempts one delivery for a spooled batch.
// 200/202 marks it sent; 4xx poisons it; 5xx/transport increments attempt_count and schedules
// next_attempt with jittered exponential backoff (or poisons if MaxRetries is reached).
func (f *EdgeForwarder) deliverEntry(ctx context.Context, spoolStore EdgeSpoolStore, entry model.EdgeSpoolEntry) error {
	var batch model.EdgeSyncBatch
	if err := json.Unmarshal(entry.Payload, &batch); err != nil {
		_ = spoolStore.PoisonEdgeSpool(entry.ID, "corrupt payload: "+err.Error())
		return fmt.Errorf("unmarshal batch: %w", err)
	}

	if len(batch.Observations) > f.cfg.BatchSizeLimit || len(batch.Devices) > f.cfg.BatchSizeLimit {
		_ = spoolStore.PoisonEdgeSpool(entry.ID, "batch exceeds record limit")
		return errors.New("batch exceeds record limit")
	}

	// Stamp transmission time at send so offline-spooled batches retain original observation
	// timestamps while satisfying the central server's 15m replay/freshness window.
	batch.SentAt = time.Now().UTC()

	payload, err := json.Marshal(batch)
	if err != nil {
		_ = spoolStore.PoisonEdgeSpool(entry.ID, "remarshal failed: "+err.Error())
		return fmt.Errorf("remarshal batch: %w", err)
	}
	if len(payload) > f.cfg.BatchByteLimit {
		_ = spoolStore.PoisonEdgeSpool(entry.ID, "batch exceeds byte limit")
		return errors.New("batch exceeds byte limit")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.cfg.CentralEndpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if f.cfg.EdgeToken != "" {
		req.Header.Set("X-Radar-Edge-Token", f.cfg.EdgeToken)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return f.recordRetryableFailure(spoolStore, entry, fmt.Errorf("transport error: %w", err))
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusAccepted:
		if err := spoolStore.MarkEdgeSpoolSent(entry.ID); err != nil {
			return fmt.Errorf("mark sent: %w", err)
		}
		return nil
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		msg := fmt.Sprintf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		_ = spoolStore.PoisonEdgeSpool(entry.ID, msg)
		return errors.New(msg)
	default:
		return f.recordRetryableFailure(spoolStore, entry, fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(body))))
	}
}

func (f *EdgeForwarder) recordRetryableFailure(spoolStore EdgeSpoolStore, entry model.EdgeSpoolEntry, err error) error {
	nextAttemptNum := entry.AttemptCount + 1
	if nextAttemptNum >= f.cfg.MaxRetries {
		_ = spoolStore.PoisonEdgeSpool(entry.ID, fmt.Sprintf("max retries (%d) exceeded: %v", f.cfg.MaxRetries, err))
		return fmt.Errorf("max retries exceeded: %w", err)
	}

	backoff := time.Duration(float64(f.cfg.BaseBackoff) * math.Pow(2, float64(entry.AttemptCount)))
	if backoff > f.cfg.MaxBackoff {
		backoff = f.cfg.MaxBackoff
	}
	jitter := time.Duration((rand.Float64()*0.5 - 0.25) * float64(backoff))
	backoff += jitter
	if backoff < 0 {
		backoff = 0
	}

	nextAttempt := time.Now().UTC().Add(backoff)
	_ = spoolStore.UpdateEdgeSpoolAttempt(entry.ID, nextAttemptNum, nextAttempt, err.Error())
	return err
}

// EnqueueBatch adds a new batch to the durable edge spool for delivery.
func (f *EdgeForwarder) EnqueueBatch(batch model.EdgeSyncBatch) error {
	spoolStore, ok := f.store.(EdgeSpoolStore)
	if !ok {
		return errors.New("store does not support edge spool")
	}

	if batch.BatchID == "" {
		batch.BatchID = fmt.Sprintf("edge-%d-%s", time.Now().UTC().UnixNano(), randHex(8))
	}
	if batch.SiteID == "" {
		batch.SiteID = f.cfg.SiteID
	}
	if batch.RouterID == "" {
		batch.RouterID = f.cfg.RouterID
	}
	if batch.SentAt.IsZero() {
		batch.SentAt = time.Now().UTC()
	}

	payload, err := json.Marshal(batch)
	if err != nil {
		return fmt.Errorf("marshal batch: %w", err)
	}

	now := time.Now().UTC()
	return spoolStore.InsertEdgeSpool(model.EdgeSpoolEntry{
		BatchID:      batch.BatchID,
		SiteID:       batch.SiteID,
		RouterID:     batch.RouterID,
		Payload:      payload,
		CreatedAt:    now,
		AttemptCount: 0,
		NextAttempt:  now,
		Status:       "pending",
	})
}

func randHex(n int) string {
	const hexChars = "0123456789abcdef"
	b := make([]byte, n)
	for i := range b {
		b[i] = hexChars[rand.IntN(len(hexChars))]
	}
	return string(b)
}
