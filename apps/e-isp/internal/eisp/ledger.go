package eisp

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/avatar-workshop/e-isp/internal/radarclient"
)

// Version identifies the standalone portable E-ISP binary.
const Version = "0.2.0"

// DefaultQrisMdrBps is the standard 0.70% Indonesian QRIS merchant discount rate.
const DefaultQrisMdrBps int64 = 70

const (
	ErrCodeNotFound                 = "NOT_FOUND"
	ErrCodeDuplicatePaymentConflict = "DUPLICATE_PAYMENT_CONFLICT"
	ErrCodeStaleBatchSnapshot       = "STALE_BATCH_SNAPSHOT"
	ErrCodeInvalidInput             = "INVALID_INPUT"
)

// DomainError carries a structured error code for HTTP/CLI consumers.
type DomainError struct {
	Code    string
	Message string
}

func (e *DomainError) Error() string {
	return e.Message
}

// RouterNode represents a MikroTik router discovered via RADAR and billed by E-ISP.
type RouterNode struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Host          string             `json:"host"`
	Mode          string             `json:"mode"` // pppoe | hotspot | hybrid
	Discovered    int                `json:"discovered"`
	Mapped        int                `json:"mapped"`
	LastSyncAt    string             `json:"lastSyncAt"`
	Online        bool               `json:"online"`
	PendingDiscov []DiscoveredClient `json:"pendingDiscovered,omitempty"`
}

// DiscoveredClient is an unmapped client read from a MikroTik router via RADAR.
type DiscoveredClient struct {
	Username   string `json:"username"`
	RouterID   string `json:"routerId"`
	RouterName string `json:"routerName"`
	AccessType string `json:"accessType"` // pppoe | hotspot | dhcp
	IP         string `json:"ip"`
	MAC        string `json:"mac"`
	Profile    string `json:"profile"`
}

// BillingPlan maps a RouterOS profile to a monthly IDR tariff.
type BillingPlan struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Profile        string `json:"profile"`
	IsolateProfile string `json:"isolateProfile"`
	PriceIDR       int64  `json:"priceIdr"`
	Bandwidth      string `json:"bandwidth"`
}

// Subscriber is a portable ISP billing account derived from router discovery.
type Subscriber struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Username   string `json:"username"`
	AccessType string `json:"accessType"` // pppoe | hotspot | dhcp
	RouterID   string `json:"routerId"`
	RouterName string `json:"routerName"`
	IP         string `json:"ip"`
	MAC        string `json:"mac"`
	PlanID     string `json:"planId"`
	PlanName   string `json:"planName"`
	PriceIDR   int64  `json:"priceIdr"`
	DueDay     int    `json:"dueDay"`
	Phone      string `json:"phone"`
	Status     string `json:"status"` // ACTIVE | ISOLATED
}

// Invoice tracks a subscriber's periodic billing statement.
type Invoice struct {
	ID                string `json:"id"`
	SubscriberID      string `json:"subscriberId"`
	Subscriber        string `json:"subscriber"`
	Username          string `json:"username"`
	RouterID          string `json:"routerId"`
	RouterName        string `json:"routerName"`
	Period            string `json:"period"` // YYYY-MM
	AmountIDR         int64  `json:"amountIdr"`
	DueDate           string `json:"dueDate"`
	Status            string `json:"status"` // UNPAID | OVERDUE | PAID
	PaidAt            string `json:"paidAt,omitempty"`
	QrisRef           string `json:"qrisRef,omitempty"`
	PaymentMethod     string `json:"paymentMethod,omitempty"` // QRIS | CASH | TRANSFER
	MdrFeeIDR         int64  `json:"mdrFeeIdr,omitempty"`
	NetAmountIDR      int64  `json:"netAmountIdr,omitempty"`
	CollectedBy       string `json:"collectedBy,omitempty"`
	CashSettledAt     string `json:"cashSettledAt,omitempty"`
	SettlementBatchID string `json:"settlementBatchId,omitempty"`
}

// QrisSession holds an EMVCo QRIS payment attempt for an invoice.
type QrisSession struct {
	RefID        string `json:"refId"`
	InvoiceID    string `json:"invoiceId"`
	SubscriberID string `json:"subscriberId"`
	MerchantName string `json:"merchantName"`
	AmountIDR    int64  `json:"amountIdr"`
	Payload      string `json:"payload"`
	Status       string `json:"status"` // PENDING | PAID | FAILED | EXPIRED
	CreatedAt    string `json:"createdAt"`
	ExpiresAt    string `json:"expiresAt"`
	ResolvedAt   string `json:"resolvedAt,omitempty"`
}

// ExecutionJob represents a portable MikroTik RouterOS action ready to run anytime.
type ExecutionJob struct {
	ID           string `json:"id"`
	RouterID     string `json:"routerId"`
	RouterName   string `json:"routerName"`
	SubscriberID string `json:"subscriberId"`
	Username     string `json:"username"`
	AccessType   string `json:"accessType"`
	Action       string `json:"action"`  // ISOLATE | RESTORE | SYNC_PROFILE
	Trigger      string `json:"trigger"` // MANUAL | AUTO_QRIS | AUTO_CASH | BATCH_OVERDUE
	Command      string `json:"command"`
	Status       string `json:"status"` // QUEUED | EXECUTED
	CreatedAt    string `json:"createdAt"`
	ExecutedAt   string `json:"executedAt,omitempty"`
}

// Summary aggregates portable ISP ledger KPIs.
type Summary struct {
	RouterCount       int   `json:"routerCount"`
	SubscriberCount   int   `json:"subscriberCount"`
	ActiveCount       int   `json:"activeCount"`
	IsolatedCount     int   `json:"isolatedCount"`
	PendingDiscovery  int   `json:"pendingDiscovery"`
	CollectedIDR      int64 `json:"collectedIdr"`
	OutstandingIDR    int64 `json:"outstandingIdr"`
	OverdueCount      int   `json:"overdueCount"`
	QueuedJobsCount   int   `json:"queuedJobsCount"`
	ExecutedJobsCount int   `json:"executedJobsCount"`
	QrisCollectedIDR  int64 `json:"qrisCollectedIdr"`
	CashCollectedIDR  int64 `json:"cashCollectedIdr"`
	CashUnsettledIDR  int64 `json:"cashUnsettledIdr"`
	TotalMdrFeeIDR    int64 `json:"totalMdrFeeIdr"`
	NetCollectedIDR   int64 `json:"netCollectedIdr"`
}

// BatchIsolirSubscriber describes one subscriber staged for overdue batch isolation.
type BatchIsolirSubscriber struct {
	SubscriberID     string `json:"subscriberId"`
	Name             string `json:"name"`
	Username         string `json:"username"`
	RouterName       string `json:"routerName"`
	AccessType       string `json:"accessType"`
	OverdueAmountIDR int64  `json:"overdueAmountIdr"`
}

// BatchIsolirPreview is the Phase-1 dry-run plan and inverse rollback pack for safe batch isolir.
type BatchIsolirPreview struct {
	BatchSnapshotToken  string                  `json:"batchSnapshotToken"`
	AffectedCount       int                     `json:"affectedCount"`
	AffectedSubscribers []BatchIsolirSubscriber `json:"affectedSubscribers"`
	ForwardScript       string                  `json:"forwardScript"`
	RollbackScript      string                  `json:"rollbackScript"`
	GeneratedAt         string                  `json:"generatedAt"`
}

// BatchIsolirResult is returned after Phase-2 batch isolation executes or queues safely.
type BatchIsolirResult struct {
	Count              int      `json:"count"`
	BatchSnapshotToken string   `json:"batchSnapshotToken"`
	RollbackScript     string   `json:"rollbackScript"`
	Snapshot           Snapshot `json:"snapshot"`
}

// CashSettlementResult is returned when a field technician settles collected cash.
type CashSettlementResult struct {
	TechnicianName    string   `json:"technicianName"`
	SettledCount      int      `json:"settledCount"`
	SettledAmountIDR  int64    `json:"settledAmountIdr"`
	SettlementBatchID *string  `json:"settlementBatchId"`
	Snapshot          Snapshot `json:"snapshot"`
}

// Snapshot is the complete portable E-ISP state returned over HTTP & CLI.
type Snapshot struct {
	Period      string         `json:"period"`
	Merchant    string         `json:"merchant"`
	UpdatedAt   string         `json:"updatedAt"`
	Summary     Summary        `json:"summary"`
	Routers     []RouterNode   `json:"routers"`
	Plans       []BillingPlan  `json:"plans"`
	Subscribers []Subscriber   `json:"subscribers"`
	Invoices    []Invoice      `json:"invoices"`
	Qris        []QrisSession  `json:"qrisSessions"`
	Jobs        []ExecutionJob `json:"jobs"`
}

type persistedLedger struct {
	Period      string         `json:"period"`
	Merchant    string         `json:"merchant"`
	Routers     []RouterNode   `json:"routers"`
	Plans       []BillingPlan  `json:"plans"`
	Subscribers []Subscriber   `json:"subscribers"`
	Invoices    []Invoice      `json:"invoices"`
	Qris        []QrisSession  `json:"qrisSessions"`
	Jobs        []ExecutionJob `json:"jobs"`
}

// Ledger is a thread-safe, offline-first portable E-ISP store backed by an atomic JSON file.
type Ledger struct {
	mu          sync.RWMutex
	filePath    string
	period      string
	merchant    string
	routers     map[string]RouterNode
	plans       map[string]BillingPlan
	subscribers map[string]Subscriber
	invoices    map[string]Invoice
	qris        map[string]QrisSession
	jobs        []ExecutionJob
	seq         int
}

var unsafeTokenRe = regexp.MustCompile(`[^a-zA-Z0-9._@-]`)

// SanitizeToken strips characters that could inject unintended RouterOS commands.
func SanitizeToken(raw, fallback string) string {
	cleaned := unsafeTokenRe.ReplaceAllString(strings.TrimSpace(raw), "")
	if len(cleaned) > 64 {
		cleaned = cleaned[:64]
	}
	if cleaned == "" {
		return fallback
	}
	return cleaned
}

// NewLedger creates or loads a portable E-ISP JSON ledger.
func NewLedger(filePath string, seed bool) (*Ledger, error) {
	l := &Ledger{
		filePath:    strings.TrimSpace(filePath),
		period:      time.Now().UTC().Format("2006-01"),
		merchant:    "AVATAR NET 06S",
		routers:     make(map[string]RouterNode),
		plans:       make(map[string]BillingPlan),
		subscribers: make(map[string]Subscriber),
		invoices:    make(map[string]Invoice),
		qris:        make(map[string]QrisSession),
		jobs:        make([]ExecutionJob, 0),
	}

	if l.filePath != "" {
		if data, err := os.ReadFile(l.filePath); err == nil && len(data) > 0 {
			var p persistedLedger
			if err := json.Unmarshal(data, &p); err != nil {
				return nil, fmt.Errorf("parse eisp ledger: %w", err)
			}
			l.loadPersisted(p)
			return l, nil
		}
	}

	if seed {
		l.seedDefault(time.Now().UTC())
		if l.filePath != "" {
			_ = l.saveLocked()
		}
	}

	return l, nil
}

func (l *Ledger) loadPersisted(p persistedLedger) {
	if p.Period != "" {
		l.period = p.Period
	}
	if p.Merchant != "" {
		l.merchant = p.Merchant
	}
	for _, r := range p.Routers {
		l.routers[r.ID] = r
	}
	for _, pl := range p.Plans {
		l.plans[pl.ID] = pl
	}
	for _, s := range p.Subscribers {
		l.subscribers[s.ID] = s
	}
	for _, inv := range p.Invoices {
		l.invoices[inv.ID] = inv
	}
	for _, q := range p.Qris {
		l.qris[q.RefID] = q
	}
	l.jobs = append([]ExecutionJob(nil), p.Jobs...)
}

func (l *Ledger) seedDefault(now time.Time) {
	period := now.Format("2006-01")
	ts := now.Format(time.RFC3339)
	l.period = period

	plans := []BillingPlan{
		{ID: "plan-home-20", Name: "Rumahan 20M", Profile: "pppoe-20m", IsolateProfile: "ISOLIR-HALUS", PriceIDR: 165000, Bandwidth: "20 Mbps"},
		{ID: "plan-home-50", Name: "Keluarga 50M", Profile: "pppoe-50m", IsolateProfile: "ISOLIR-HALUS", PriceIDR: 265000, Bandwidth: "50 Mbps"},
		{ID: "plan-warung-100", Name: "Usaha & Warung 100M", Profile: "pppoe-100m", IsolateProfile: "ISOLIR-HALUS", PriceIDR: 450000, Bandwidth: "100 Mbps"},
	}
	for _, p := range plans {
		l.plans[p.ID] = p
	}

	routers := []RouterNode{
		{
			ID: "pop-utara", Name: "POP-UTARA-RB4011", Host: "10.60.1.1", Mode: "pppoe", Discovered: 4, Mapped: 3, LastSyncAt: ts, Online: true,
			PendingDiscov: []DiscoveredClient{
				{Username: "pppoe-bu-sari", RouterID: "pop-utara", RouterName: "POP-UTARA-RB4011", AccessType: "pppoe", IP: "10.60.1.44", MAC: "48:A9:8A:21:09:AA", Profile: "pppoe-20m"},
			},
		},
		{
			ID: "pop-selatan", Name: "POP-SELATAN-HAP", Host: "10.60.2.1", Mode: "hybrid", Discovered: 3, Mapped: 2, LastSyncAt: ts, Online: true,
			PendingDiscov: []DiscoveredClient{
				{Username: "hs-kopi-teras", RouterID: "pop-selatan", RouterName: "POP-SELATAN-HAP", AccessType: "hotspot", IP: "10.60.2.88", MAC: "D4:CA:6D:91:33:1B", Profile: "pppoe-50m"},
			},
		},
	}
	for _, r := range routers {
		l.routers[r.ID] = r
	}

	subs := []Subscriber{
		{ID: "sub-01", Name: "Warung Kopi Pojok", Username: "pppoe-kopi-pojok", AccessType: "pppoe", RouterID: "pop-utara", RouterName: "POP-UTARA-RB4011", IP: "10.60.1.12", MAC: "A8:51:AB:10:11:12", PlanID: "plan-warung-100", PlanName: "Usaha & Warung 100M", PriceIDR: 450000, DueDay: 10, Phone: "6281234001001", Status: "ACTIVE"},
		{ID: "sub-02", Name: "Pak Hendra RT 04", Username: "pppoe-hendra-04", AccessType: "pppoe", RouterID: "pop-utara", RouterName: "POP-UTARA-RB4011", IP: "10.60.1.18", MAC: "B0:6E:BF:22:33:18", PlanID: "plan-home-20", PlanName: "Rumahan 20M", PriceIDR: 165000, DueDay: 10, Phone: "6281234001002", Status: "ISOLATED"},
		{ID: "sub-03", Name: "Studio Sablon Mas Dimas", Username: "pppoe-dimas-sablon", AccessType: "pppoe", RouterID: "pop-utara", RouterName: "POP-UTARA-RB4011", IP: "10.60.1.23", MAC: "D4:3D:7E:44:55:23", PlanID: "plan-home-50", PlanName: "Keluarga 50M", PriceIDR: 265000, DueDay: 15, Phone: "6281234001003", Status: "ACTIVE"},
		{ID: "sub-04", Name: "Kos Putri Melati", Username: "hs-kos-melati", AccessType: "hotspot", RouterID: "pop-selatan", RouterName: "POP-SELATAN-HAP", IP: "10.60.2.15", MAC: "7C:2E:BD:66:77:15", PlanID: "plan-warung-100", PlanName: "Usaha & Warung 100M", PriceIDR: 450000, DueDay: 10, Phone: "6281234001004", Status: "ACTIVE"},
		{ID: "sub-05", Name: "Bengkel Kang Asep", Username: "pppoe-asep-motor", AccessType: "pppoe", RouterID: "pop-selatan", RouterName: "POP-SELATAN-HAP", IP: "10.60.2.29", MAC: "BC:A6:32:88:99:29", PlanID: "plan-home-20", PlanName: "Rumahan 20M", PriceIDR: 165000, DueDay: 10, Phone: "6281234001005", Status: "ACTIVE"},
	}
	for _, s := range subs {
		l.subscribers[s.ID] = s
	}

	invs := []Invoice{
		{ID: "INV-" + period + "-001", SubscriberID: "sub-01", Subscriber: "Warung Kopi Pojok", Username: "pppoe-kopi-pojok", RouterID: "pop-utara", RouterName: "POP-UTARA-RB4011", Period: period, AmountIDR: 450000, DueDate: period + "-10", Status: "PAID", PaidAt: ts},
		{ID: "INV-" + period + "-002", SubscriberID: "sub-02", Subscriber: "Pak Hendra RT 04", Username: "pppoe-hendra-04", RouterID: "pop-utara", RouterName: "POP-UTARA-RB4011", Period: period, AmountIDR: 165000, DueDate: period + "-10", Status: "OVERDUE"},
		{ID: "INV-" + period + "-003", SubscriberID: "sub-03", Subscriber: "Studio Sablon Mas Dimas", Username: "pppoe-dimas-sablon", RouterID: "pop-utara", RouterName: "POP-UTARA-RB4011", Period: period, AmountIDR: 265000, DueDate: period + "-15", Status: "UNPAID"},
		{ID: "INV-" + period + "-004", SubscriberID: "sub-04", Subscriber: "Kos Putri Melati", Username: "hs-kos-melati", RouterID: "pop-selatan", RouterName: "POP-SELATAN-HAP", Period: period, AmountIDR: 450000, DueDate: period + "-10", Status: "OVERDUE"},
		{ID: "INV-" + period + "-005", SubscriberID: "sub-05", Subscriber: "Bengkel Kang Asep", Username: "pppoe-asep-motor", RouterID: "pop-selatan", RouterName: "POP-SELATAN-HAP", Period: period, AmountIDR: 165000, DueDate: period + "-10", Status: "PAID", PaidAt: ts},
	}
	for _, inv := range invs {
		l.invoices[inv.ID] = inv
	}
}

// SyncFromRadar ingests RADAR router profiles & discovered devices and maps any pending clients.
func (l *Ledger) SyncFromRadar(radarRouters []radarclient.RouterProfile, radarDevices []radarclient.Device, now time.Time) (int, Snapshot) {
	l.mu.Lock()
	defer l.mu.Unlock()

	ts := now.UTC().Format(time.RFC3339)
	added := 0

	for _, rr := range radarRouters {
		id := SanitizeToken(rr.ID, "router-radar")
		node, exists := l.routers[id]
		if !exists {
			node = RouterNode{
				ID:   id,
				Name: rr.Name,
				Host: rr.Host,
				Mode: "pppoe",
			}
		}
		node.LastSyncAt = ts
		node.Online = rr.Enabled
		l.routers[id] = node
	}

	existingUsernames := make(map[string]bool, len(l.subscribers))
	for _, s := range l.subscribers {
		existingUsernames[strings.ToLower(s.Username)] = true
	}

	for rID, node := range l.routers {
		if len(node.PendingDiscov) == 0 {
			continue
		}
		for _, dc := range node.PendingDiscov {
			key := strings.ToLower(dc.Username)
			if existingUsernames[key] {
				continue
			}
			plan := l.findPlanByProfileLocked(dc.Profile)
			l.seq++
			subID := fmt.Sprintf("sub-sync-%03d", len(l.subscribers)+1+l.seq)
			sub := Subscriber{
				ID:         subID,
				Name:       humanizeUsername(dc.Username),
				Username:   SanitizeToken(dc.Username, subID),
				AccessType: dc.AccessType,
				RouterID:   node.ID,
				RouterName: node.Name,
				IP:         dc.IP,
				MAC:        dc.MAC,
				PlanID:     plan.ID,
				PlanName:   plan.Name,
				PriceIDR:   plan.PriceIDR,
				DueDay:     20,
				Status:     "ACTIVE",
			}
			l.subscribers[sub.ID] = sub
			existingUsernames[key] = true
			node.Mapped++
			added++
		}
		node.PendingDiscov = nil
		node.LastSyncAt = ts
		l.routers[rID] = node
	}

	for _, dev := range radarDevices {
		uname := SanitizeToken(dev.Hostname, dev.ID)
		key := strings.ToLower(uname)
		if existingUsernames[key] {
			continue
		}
		rID := SanitizeToken(dev.RouterSource, "pop-utara")
		node, ok := l.routers[rID]
		if !ok {
			node = RouterNode{
				ID:         rID,
				Name:       strings.ToUpper(rID),
				Host:       "192.168.88.1",
				Mode:       "pppoe",
				Online:     true,
				LastSyncAt: ts,
			}
		}
		plan := l.findPlanByProfileLocked("pppoe-20m")
		l.seq++
		subID := fmt.Sprintf("sub-radar-%03d", len(l.subscribers)+1+l.seq)
		label := strings.TrimSpace(dev.Owner)
		if label == "" || strings.EqualFold(label, "Unassigned") {
			label = strings.TrimSpace(dev.Label)
		}
		if label == "" {
			label = humanizeUsername(uname)
		}
		l.subscribers[subID] = Subscriber{
			ID:         subID,
			Name:       label,
			Username:   uname,
			AccessType: "dhcp",
			RouterID:   node.ID,
			RouterName: node.Name,
			IP:         dev.IP,
			MAC:        dev.MAC,
			PlanID:     plan.ID,
			PlanName:   plan.Name,
			PriceIDR:   plan.PriceIDR,
			DueDay:     20,
			Status:     "ACTIVE",
		}
		existingUsernames[key] = true
		node.Discovered++
		node.Mapped++
		node.LastSyncAt = ts
		l.routers[rID] = node
		added++
	}

	_ = l.saveLocked()
	return added, l.snapshotLocked(now)
}

// GenerateCycleInvoices creates unpaid invoices for every subscriber lacking one for the period.
func (l *Ledger) GenerateCycleInvoices(period string, now time.Time) (int, Snapshot) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if strings.TrimSpace(period) == "" {
		period = l.period
	}
	existing := make(map[string]bool)
	for _, inv := range l.invoices {
		if inv.Period == period {
			existing[inv.SubscriberID] = true
		}
	}

	created := 0
	for _, sub := range l.subscribers {
		if existing[sub.ID] {
			continue
		}
		l.seq++
		invID := fmt.Sprintf("INV-%s-%03d", period, len(l.invoices)+1+l.seq)
		dueDay := sub.DueDay
		if dueDay < 1 || dueDay > 28 {
			dueDay = 20
		}
		l.invoices[invID] = Invoice{
			ID:           invID,
			SubscriberID: sub.ID,
			Subscriber:   sub.Name,
			Username:     sub.Username,
			RouterID:     sub.RouterID,
			RouterName:   sub.RouterName,
			Period:       period,
			AmountIDR:    sub.PriceIDR,
			DueDate:      fmt.Sprintf("%s-%02d", period, dueDay),
			Status:       "UNPAID",
		}
		created++
	}
	_ = l.saveLocked()
	return created, l.snapshotLocked(now)
}

// CreateQrisSession generates a valid EMVCo QRIS payload (with CRC16-CCITT) for an invoice.
func (l *Ledger) CreateQrisSession(invoiceID string, now time.Time) (QrisSession, Snapshot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	inv, ok := l.invoices[invoiceID]
	if !ok {
		return QrisSession{}, l.snapshotLocked(now), errors.New("invoice not found")
	}
	if inv.Status == "PAID" {
		return QrisSession{}, l.snapshotLocked(now), errors.New("invoice is already paid")
	}

	l.seq++
	refID := fmt.Sprintf("QRIS-%s-%03d", now.UTC().Format("0102"), l.seq)
	payload := BuildQrisPayload(l.merchant, "JAKARTA", inv.AmountIDR, refID)
	session := QrisSession{
		RefID:        refID,
		InvoiceID:    inv.ID,
		SubscriberID: inv.SubscriberID,
		MerchantName: l.merchant,
		AmountIDR:    inv.AmountIDR,
		Payload:      payload,
		Status:       "PENDING",
		CreatedAt:    now.UTC().Format(time.RFC3339),
		ExpiresAt:    now.UTC().Add(15 * time.Minute).Format(time.RFC3339),
	}
	l.qris[refID] = session
	inv.QrisRef = refID
	l.invoices[inv.ID] = inv
	_ = l.saveLocked()
	return session, l.snapshotLocked(now), nil
}

// CalculateMdrFee computes rounded MDR fee and net settlement amount in IDR.
func CalculateMdrFee(amountIDR, mdrRateBps int64) (int64, int64) {
	if amountIDR < 0 {
		amountIDR = 0
	}
	if mdrRateBps < 0 {
		mdrRateBps = 0
	}
	if mdrRateBps > 1000 {
		mdrRateBps = 1000
	}
	mdrFee := (amountIDR*mdrRateBps + 5000) / 10000
	net := amountIDR - mdrFee
	if net < 0 {
		net = 0
	}
	return mdrFee, net
}

// ResolveQrisSession confirms or fails a QRIS session.
// On PAID, records MDR/net settlement, rejects duplicate payments on already-settled invoices,
// and triggers an immediate AUTO_QRIS RESTORE job when the subscriber is ISOLATED.
func (l *Ledger) ResolveQrisSession(refID, outcome string, now time.Time) (QrisSession, *ExecutionJob, Snapshot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	session, ok := l.qris[refID]
	if !ok {
		return QrisSession{}, nil, l.snapshotLocked(now), &DomainError{Code: ErrCodeNotFound, Message: "qris session not found"}
	}
	norm := strings.ToUpper(strings.TrimSpace(outcome))
	if norm != "PAID" && norm != "FAILED" && norm != "EXPIRED" {
		return QrisSession{}, nil, l.snapshotLocked(now), &DomainError{Code: ErrCodeInvalidInput, Message: "outcome must be PAID, FAILED, or EXPIRED"}
	}

	if inv, exists := l.invoices[session.InvoiceID]; exists && norm == "PAID" && inv.Status == "PAID" {
		if inv.QrisRef == refID && session.Status == "PAID" {
			return session, nil, l.snapshotLocked(now), nil
		}
		method := inv.PaymentMethod
		if method == "" {
			method = "QRIS"
		}
		return QrisSession{}, nil, l.snapshotLocked(now), &DomainError{
			Code:    ErrCodeDuplicatePaymentConflict,
			Message: fmt.Sprintf("invoice %s is already settled via %s; duplicate payment rejected", inv.ID, method),
		}
	}

	ts := now.UTC().Format(time.RFC3339)
	session.Status = norm
	session.ResolvedAt = ts
	l.qris[refID] = session

	var autoJob *ExecutionJob
	if norm == "PAID" {
		if inv, exists := l.invoices[session.InvoiceID]; exists {
			mdrFee, netAmt := CalculateMdrFee(inv.AmountIDR, DefaultQrisMdrBps)
			inv.Status = "PAID"
			inv.PaidAt = ts
			inv.PaymentMethod = "QRIS"
			inv.MdrFeeIDR = mdrFee
			inv.NetAmountIDR = netAmt
			l.invoices[inv.ID] = inv
		}
		if sub, exists := l.subscribers[session.SubscriberID]; exists && sub.Status == "ISOLATED" {
			job := l.enqueueActionLocked(sub, "RESTORE", "AUTO_QRIS", true, now)
			autoJob = &job
		}
	}

	_ = l.saveLocked()
	return session, autoJob, l.snapshotLocked(now), nil
}

// RecordCashPayment records an offline technician cash collection ("Bayar Tunai")
// with terminal PAID duplicate guard and automatic line restoration if isolated.
func (l *Ledger) RecordCashPayment(invoiceID, collectedBy string, now time.Time) (Invoice, *ExecutionJob, Snapshot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	tech := strings.TrimSpace(collectedBy)
	if len(tech) > 80 {
		tech = tech[:80]
	}
	if len(tech) < 2 {
		return Invoice{}, nil, l.snapshotLocked(now), &DomainError{
			Code:    ErrCodeInvalidInput,
			Message: "technician collector name must be at least 2 characters",
		}
	}

	inv, ok := l.invoices[invoiceID]
	if !ok {
		return Invoice{}, nil, l.snapshotLocked(now), &DomainError{
			Code:    ErrCodeNotFound,
			Message: fmt.Sprintf("invoice %s not found", invoiceID),
		}
	}
	if inv.Status == "PAID" {
		method := inv.PaymentMethod
		if method == "" {
			method = "QRIS"
		}
		return Invoice{}, nil, l.snapshotLocked(now), &DomainError{
			Code:    ErrCodeDuplicatePaymentConflict,
			Message: fmt.Sprintf("invoice %s is already paid (%s); cannot record duplicate cash payment", inv.ID, method),
		}
	}

	ts := now.UTC().Format(time.RFC3339)
	inv.Status = "PAID"
	inv.PaidAt = ts
	inv.PaymentMethod = "CASH"
	inv.MdrFeeIDR = 0
	inv.NetAmountIDR = inv.AmountIDR
	inv.CollectedBy = tech
	inv.CashSettledAt = ""
	inv.SettlementBatchID = ""
	l.invoices[inv.ID] = inv

	var autoJob *ExecutionJob
	if sub, exists := l.subscribers[inv.SubscriberID]; exists && sub.Status == "ISOLATED" {
		job := l.enqueueActionLocked(sub, "RESTORE", "AUTO_CASH", true, now)
		autoJob = &job
	}

	_ = l.saveLocked()
	return inv, autoJob, l.snapshotLocked(now), nil
}

// SettleTechnicianCash marks all unsettled CASH invoices collected by a technician as settled.
// Strictly idempotent: calling twice yields SettledCount == 0 on the second call.
func (l *Ledger) SettleTechnicianCash(technicianName string, now time.Time) (CashSettlementResult, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	tech := strings.TrimSpace(technicianName)
	if len(tech) < 2 {
		return CashSettlementResult{Snapshot: l.snapshotLocked(now)}, &DomainError{
			Code:    ErrCodeInvalidInput,
			Message: "technician name is required to settle cash",
		}
	}

	targetIDs := make([]string, 0)
	for id, inv := range l.invoices {
		if inv.Status == "PAID" && inv.PaymentMethod == "CASH" && inv.CashSettledAt == "" &&
			strings.EqualFold(strings.TrimSpace(inv.CollectedBy), tech) {
			targetIDs = append(targetIDs, id)
		}
	}
	sort.Strings(targetIDs)

	if len(targetIDs) == 0 {
		return CashSettlementResult{
			TechnicianName:    tech,
			SettledCount:      0,
			SettledAmountIDR:  0,
			SettlementBatchID: nil,
			Snapshot:          l.snapshotLocked(now),
		}, nil
	}

	l.seq++
	ts := now.UTC().Format(time.RFC3339)
	batchID := fmt.Sprintf("SET-%s-%03d", now.UTC().Format("20060102"), l.seq)
	var settledAmount int64
	for _, id := range targetIDs {
		inv := l.invoices[id]
		inv.CashSettledAt = ts
		inv.SettlementBatchID = batchID
		l.invoices[id] = inv
		settledAmount += inv.AmountIDR
	}

	_ = l.saveLocked()
	batchCopy := batchID
	return CashSettlementResult{
		TechnicianName:    tech,
		SettledCount:      len(targetIDs),
		SettledAmountIDR:  settledAmount,
		SettlementBatchID: &batchCopy,
		Snapshot:          l.snapshotLocked(now),
	}, nil
}

// QueueSubscriberAction enqueues (and optionally executes immediately) a router action for one subscriber.
func (l *Ledger) QueueSubscriberAction(subscriberID, action string, executeNow bool, now time.Time) (ExecutionJob, Snapshot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	sub, ok := l.subscribers[subscriberID]
	if !ok {
		return ExecutionJob{}, l.snapshotLocked(now), &DomainError{Code: ErrCodeNotFound, Message: "subscriber not found"}
	}
	norm := strings.ToUpper(strings.TrimSpace(action))
	if norm != "ISOLATE" && norm != "RESTORE" && norm != "SYNC_PROFILE" {
		return ExecutionJob{}, l.snapshotLocked(now), &DomainError{Code: ErrCodeInvalidInput, Message: "action must be ISOLATE, RESTORE, or SYNC_PROFILE"}
	}

	job := l.enqueueActionLocked(sub, norm, "MANUAL", executeNow, now)
	_ = l.saveLocked()
	return job, l.snapshotLocked(now), nil
}

type overdueTarget struct {
	sub              Subscriber
	plan             BillingPlan
	overdueAmountIDR int64
}

func (l *Ledger) eligibleOverdueTargetsLocked() []overdueTarget {
	overdueTotals := make(map[string]int64)
	for _, inv := range l.invoices {
		if inv.Status == "OVERDUE" {
			overdueTotals[inv.SubscriberID] += inv.AmountIDR
		}
	}
	targets := make([]overdueTarget, 0, len(overdueTotals))
	for subID, overdueAmt := range overdueTotals {
		sub, ok := l.subscribers[subID]
		if !ok || sub.Status == "ISOLATED" || overdueAmt <= 0 {
			continue
		}
		plan, ok := l.plans[sub.PlanID]
		if !ok {
			plan = l.findPlanByProfileLocked("pppoe-20m")
		}
		targets = append(targets, overdueTarget{
			sub:              sub,
			plan:             plan,
			overdueAmountIDR: overdueAmt,
		})
	}
	sort.Slice(targets, func(i, j int) bool { return targets[i].sub.ID < targets[j].sub.ID })
	return targets
}

func computeOverdueBatchToken(targets []overdueTarget) string {
	parts := make([]string, 0, len(targets))
	for _, t := range targets {
		parts = append(parts, fmt.Sprintf("%s:%s:%d", t.sub.ID, t.sub.Username, t.overdueAmountIDR))
	}
	canonical := strings.Join(parts, "|")
	var hash uint32 = 2166136261
	for i := 0; i < len(canonical); i++ {
		hash ^= uint32(canonical[i])
		hash *= 16777619
	}
	return fmt.Sprintf("batch_%d_%08x", len(targets), hash)
}

func (l *Ledger) previewIsolateOverdueLocked(now time.Time) BatchIsolirPreview {
	targets := l.eligibleOverdueTargetsLocked()
	token := computeOverdueBatchToken(targets)
	ts := now.UTC().Format(time.RFC3339)

	var fwd strings.Builder
	fwd.WriteString("# AVATAR E-ISP — Batch Isolir DRY-RUN Forward Script\n")
	fwd.WriteString(fmt.Sprintf("# Snapshot Token: %s | Generated: %s\n", token, ts))
	fwd.WriteString(fmt.Sprintf("# Affected Subscribers: %d\n\n", len(targets)))

	var rb strings.Builder
	rb.WriteString("# AVATAR E-ISP — rollback-restore.rsc (Inverse Safety Restore Pack)\n")
	rb.WriteString(fmt.Sprintf("# Snapshot Token: %s | Generated: %s\n", token, ts))
	rb.WriteString(fmt.Sprintf("# Run this script to immediately restore all %d accounts from this batch.\n\n", len(targets)))

	affected := make([]BatchIsolirSubscriber, 0, len(targets))
	for _, t := range targets {
		fwd.WriteString(fmt.Sprintf("# ISOLATE %s (%s) @ %s\n", t.sub.Name, t.sub.Username, t.sub.RouterName))
		fwd.WriteString(BuildRouterOSCommand(t.sub.Username, t.sub.AccessType, "ISOLATE", t.plan.Profile, t.plan.IsolateProfile) + "\n\n")

		rb.WriteString(fmt.Sprintf("# ROLLBACK RESTORE %s (%s) @ %s\n", t.sub.Name, t.sub.Username, t.sub.RouterName))
		rb.WriteString(BuildRouterOSCommand(t.sub.Username, t.sub.AccessType, "RESTORE", t.plan.Profile, t.plan.IsolateProfile) + "\n\n")

		affected = append(affected, BatchIsolirSubscriber{
			SubscriberID:     t.sub.ID,
			Name:             t.sub.Name,
			Username:         t.sub.Username,
			RouterName:       t.sub.RouterName,
			AccessType:       t.sub.AccessType,
			OverdueAmountIDR: t.overdueAmountIDR,
		})
	}

	return BatchIsolirPreview{
		BatchSnapshotToken:  token,
		AffectedCount:       len(targets),
		AffectedSubscribers: affected,
		ForwardScript:       strings.TrimRight(fwd.String(), "\n"),
		RollbackScript:      strings.TrimRight(rb.String(), "\n"),
		GeneratedAt:         ts,
	}
}

// PreviewIsolateOverdue runs Phase-1 Dry-Run without mutating subscriber or job state.
func (l *Ledger) PreviewIsolateOverdue(now time.Time) (BatchIsolirPreview, Snapshot) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.previewIsolateOverdueLocked(now), l.snapshotLocked(now)
}

// IsolateOverdueBatchSafe runs Phase-2 batch isolation with optional stale-snapshot token verification.
func (l *Ledger) IsolateOverdueBatchSafe(executeNow bool, confirmBatchToken string, now time.Time) (BatchIsolirResult, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	preview := l.previewIsolateOverdueLocked(now)
	token := strings.TrimSpace(confirmBatchToken)
	if token != "" && token != preview.BatchSnapshotToken {
		return BatchIsolirResult{Snapshot: l.snapshotLocked(now)}, &DomainError{
			Code: ErrCodeStaleBatchSnapshot,
			Message: fmt.Sprintf(
				"overdue billing state changed since dry-run preview (expected %s, received %s); batch aborted to protect recently-paid subscribers",
				preview.BatchSnapshotToken,
				token,
			),
		}
	}

	targets := l.eligibleOverdueTargetsLocked()
	for _, t := range targets {
		l.enqueueActionLocked(t.sub, "ISOLATE", "BATCH_OVERDUE", executeNow, now)
	}
	_ = l.saveLocked()
	return BatchIsolirResult{
		Count:              len(targets),
		BatchSnapshotToken: preview.BatchSnapshotToken,
		RollbackScript:     preview.RollbackScript,
		Snapshot:           l.snapshotLocked(now),
	}, nil
}

// IsolateOverdueBatch queues (and optionally runs) ISOLATE jobs for all ACTIVE subscribers with OVERDUE invoices.
func (l *Ledger) IsolateOverdueBatch(executeNow bool, now time.Time) (int, Snapshot) {
	res, _ := l.IsolateOverdueBatchSafe(executeNow, "", now)
	return res.Count, res.Snapshot
}

// ExecuteQueuedJobs runs all pending portable jobs and updates subscriber statuses consistently.
func (l *Ledger) ExecuteQueuedJobs(now time.Time) (int, Snapshot) {
	l.mu.Lock()
	defer l.mu.Unlock()

	ts := now.UTC().Format(time.RFC3339)
	executed := 0
	for i := range l.jobs {
		if l.jobs[i].Status != "QUEUED" {
			continue
		}
		l.jobs[i].Status = "EXECUTED"
		l.jobs[i].ExecutedAt = ts
		if sub, ok := l.subscribers[l.jobs[i].SubscriberID]; ok {
			if l.jobs[i].Action == "ISOLATE" {
				sub.Status = "ISOLATED"
			} else if l.jobs[i].Action == "RESTORE" {
				sub.Status = "ACTIVE"
			}
			l.subscribers[sub.ID] = sub
		}
		executed++
	}
	_ = l.saveLocked()
	return executed, l.snapshotLocked(now)
}

// ExportRouterOSScript produces a clean, copy-ready RouterOS v7 script for queued or recent jobs.
func (l *Ledger) ExportRouterOSScript(now time.Time) string {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var b strings.Builder
	b.WriteString("# AVATAR E-ISP (apps/e-isp · Powered by RADAR) — Portable RouterOS v7 Execution Pack\n")
	b.WriteString(fmt.Sprintf("# Generated: %s | Merchant: %s\n\n", now.UTC().Format(time.RFC3339), l.merchant))
	if len(l.jobs) == 0 {
		b.WriteString("# No execution jobs recorded yet. Queue an ISOLATE or RESTORE action first.\n")
		return b.String()
	}
	for _, job := range l.jobs {
		b.WriteString(fmt.Sprintf("# [%s] %s (%s) on %s — Trigger: %s\n", job.Status, job.Action, job.Username, job.RouterName, job.Trigger))
		b.WriteString(job.Command + "\n\n")
	}
	return b.String()
}

// Snapshot returns a read-only point-in-time snapshot of the portable ledger.
func (l *Ledger) Snapshot(now time.Time) Snapshot {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.snapshotLocked(now)
}

func (l *Ledger) enqueueActionLocked(sub Subscriber, action, trigger string, executeNow bool, now time.Time) ExecutionJob {
	plan, ok := l.plans[sub.PlanID]
	if !ok {
		plan = BillingPlan{Profile: "pppoe-20m", IsolateProfile: "ISOLIR-HALUS"}
	}
	cmd := BuildRouterOSCommand(sub.Username, sub.AccessType, action, plan.Profile, plan.IsolateProfile)
	l.seq++
	ts := now.UTC().Format(time.RFC3339)
	job := ExecutionJob{
		ID:           fmt.Sprintf("JOB-%04d", len(l.jobs)+1+l.seq),
		RouterID:     sub.RouterID,
		RouterName:   sub.RouterName,
		SubscriberID: sub.ID,
		Username:     sub.Username,
		AccessType:   sub.AccessType,
		Action:       action,
		Trigger:      trigger,
		Command:      cmd,
		Status:       "QUEUED",
		CreatedAt:    ts,
	}
	if executeNow {
		job.Status = "EXECUTED"
		job.ExecutedAt = ts
		if action == "ISOLATE" {
			sub.Status = "ISOLATED"
		} else if action == "RESTORE" {
			sub.Status = "ACTIVE"
		}
		l.subscribers[sub.ID] = sub
	}
	l.jobs = append([]ExecutionJob{job}, l.jobs...)
	if len(l.jobs) > 100 {
		l.jobs = l.jobs[:100]
	}
	return job
}

func (l *Ledger) findPlanByProfileLocked(profile string) BillingPlan {
	for _, p := range l.plans {
		if strings.EqualFold(p.Profile, profile) {
			return p
		}
	}
	for _, p := range l.plans {
		return p
	}
	return BillingPlan{ID: "plan-home-20", Name: "Rumahan 20M", Profile: "pppoe-20m", IsolateProfile: "ISOLIR-HALUS", PriceIDR: 165000, Bandwidth: "20 Mbps"}
}

func (l *Ledger) snapshotLocked(now time.Time) Snapshot {
	routers := make([]RouterNode, 0, len(l.routers))
	pendingDiscov := 0
	for _, r := range l.routers {
		pendingDiscov += len(r.PendingDiscov)
		routers = append(routers, r)
	}
	sort.Slice(routers, func(i, j int) bool { return routers[i].ID < routers[j].ID })

	plans := make([]BillingPlan, 0, len(l.plans))
	for _, p := range l.plans {
		plans = append(plans, p)
	}
	sort.Slice(plans, func(i, j int) bool { return plans[i].PriceIDR < plans[j].PriceIDR })

	subs := make([]Subscriber, 0, len(l.subscribers))
	activeCount := 0
	isolatedCount := 0
	for _, s := range l.subscribers {
		if s.Status == "ISOLATED" {
			isolatedCount++
		} else {
			activeCount++
		}
		subs = append(subs, s)
	}
	sort.Slice(subs, func(i, j int) bool { return subs[i].ID < subs[j].ID })

	invs := make([]Invoice, 0, len(l.invoices))
	var collected, outstanding, qrisCollected, cashCollected, cashUnsettled, totalMdr, netCollected int64
	overdueCount := 0
	for _, inv := range l.invoices {
		if inv.Status == "PAID" {
			collected += inv.AmountIDR
			mdr := inv.MdrFeeIDR
			totalMdr += mdr
			net := inv.NetAmountIDR
			if net == 0 && inv.AmountIDR > 0 {
				net = inv.AmountIDR - mdr
				if net < 0 {
					net = 0
				}
			}
			netCollected += net
			if inv.PaymentMethod == "CASH" {
				cashCollected += inv.AmountIDR
				if inv.CashSettledAt == "" {
					cashUnsettled += inv.AmountIDR
				}
			} else {
				qrisCollected += inv.AmountIDR
			}
		} else {
			outstanding += inv.AmountIDR
			if inv.Status == "OVERDUE" {
				overdueCount++
			}
		}
		invs = append(invs, inv)
	}
	sort.Slice(invs, func(i, j int) bool { return invs[i].ID < invs[j].ID })

	qrisList := make([]QrisSession, 0, len(l.qris))
	for _, q := range l.qris {
		qrisList = append(qrisList, q)
	}
	sort.Slice(qrisList, func(i, j int) bool { return qrisList[i].CreatedAt > qrisList[j].CreatedAt })

	queuedJobs, execJobs := 0, 0
	for _, j := range l.jobs {
		if j.Status == "QUEUED" {
			queuedJobs++
		} else {
			execJobs++
		}
	}

	return Snapshot{
		Period:    l.period,
		Merchant:  l.merchant,
		UpdatedAt: now.UTC().Format(time.RFC3339),
		Summary: Summary{
			RouterCount:       len(routers),
			SubscriberCount:   len(subs),
			ActiveCount:       activeCount,
			IsolatedCount:     isolatedCount,
			PendingDiscovery:  pendingDiscov,
			CollectedIDR:      collected,
			OutstandingIDR:    outstanding,
			OverdueCount:      overdueCount,
			QueuedJobsCount:   queuedJobs,
			ExecutedJobsCount: execJobs,
			QrisCollectedIDR:  qrisCollected,
			CashCollectedIDR:  cashCollected,
			CashUnsettledIDR:  cashUnsettled,
			TotalMdrFeeIDR:    totalMdr,
			NetCollectedIDR:   netCollected,
		},
		Routers:     routers,
		Plans:       plans,
		Subscribers: subs,
		Invoices:    invs,
		Qris:        qrisList,
		Jobs:        append([]ExecutionJob(nil), l.jobs...),
	}
}

func (l *Ledger) saveLocked() error {
	if l.filePath == "" {
		return nil
	}
	snap := l.snapshotLocked(time.Now().UTC())
	payload := persistedLedger{
		Period:      snap.Period,
		Merchant:    snap.Merchant,
		Routers:     snap.Routers,
		Plans:       snap.Plans,
		Subscribers: snap.Subscribers,
		Invoices:    snap.Invoices,
		Qris:        snap.Qris,
		Jobs:        snap.Jobs,
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(l.filePath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
	}
	tmp := l.filePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, l.filePath)
}

// BuildRouterOSCommand constructs sanitized RouterOS v7 commands for PPPoE, Hotspot, or DHCP.
func BuildRouterOSCommand(username, accessType, action, planProfile, isolateProfile string) string {
	u := SanitizeToken(username, "subscriber")
	plan := SanitizeToken(planProfile, "pppoe-20m")
	iso := SanitizeToken(isolateProfile, "ISOLIR-HALUS")

	switch strings.ToLower(accessType) {
	case "hotspot":
		if action == "ISOLATE" {
			return fmt.Sprintf(`/ip hotspot user set [find name="%s"] profile="%s"; /ip hotspot active remove [find user="%s"]`, u, iso, u)
		}
		return fmt.Sprintf(`/ip hotspot user set [find name="%s"] profile="%s"; /ip hotspot active remove [find user="%s"]`, u, plan, u)
	case "dhcp":
		if action == "ISOLATE" {
			return fmt.Sprintf(`/ip firewall address-list add list=EISP_ISOLIR address=[/ip dhcp-server lease get [find host-name="%s"] address] comment="E-ISP:%s"`, u, u)
		}
		return fmt.Sprintf(`/ip firewall address-list remove [find list=EISP_ISOLIR comment="E-ISP:%s"]`, u)
	default:
		if action == "ISOLATE" {
			return fmt.Sprintf(`/ppp secret set [find name="%s"] profile="%s"; /ppp active remove [find name="%s"]`, u, iso, u)
		}
		return fmt.Sprintf(`/ppp secret set [find name="%s"] profile="%s"; /ppp active remove [find name="%s"]`, u, plan, u)
	}
}

// BuildQrisPayload formats a spec-compliant EMVCo QRIS string with real CRC16-CCITT (0x1021).
func BuildQrisPayload(merchantName, merchantCity string, amountIDR int64, refID string) string {
	cleanName := strings.ToUpper(strings.TrimSpace(merchantName))
	if cleanName == "" {
		cleanName = "AVATAR E-ISP"
	}
	if len(cleanName) > 25 {
		cleanName = cleanName[:25]
	}
	cleanCity := strings.ToUpper(strings.TrimSpace(merchantCity))
	if cleanCity == "" {
		cleanCity = "JAKARTA"
	}
	if len(cleanCity) > 15 {
		cleanCity = cleanCity[:15]
	}
	cleanRef := SanitizeToken(refID, "EISP001")
	if len(cleanRef) > 20 {
		cleanRef = cleanRef[:20]
	}

	merchantAccount := emvTag("00", "ID.CO.QRIS.WWW") + emvTag("01", "936009140000060001") + emvTag("03", "UMI")
	additionalData := emvTag("01", cleanRef)
	amountStr := fmt.Sprintf("%d", amountIDR)

	body := emvTag("00", "01") +
		emvTag("01", "12") +
		emvTag("26", merchantAccount) +
		emvTag("52", "4814") +
		emvTag("53", "360") +
		emvTag("54", amountStr) +
		emvTag("58", "ID") +
		emvTag("59", cleanName) +
		emvTag("60", cleanCity) +
		emvTag("62", additionalData) +
		"6304"

	return body + fmt.Sprintf("%04X", CRC16CCITT([]byte(body)))
}

func emvTag(id, value string) string {
	return fmt.Sprintf("%s%02d%s", id, len(value), value)
}

// CRC16CCITT computes EMVCo / ISO-13239 CRC-16/CCITT-FALSE (poly 0x1021, init 0xFFFF).
func CRC16CCITT(data []byte) uint16 {
	var crc uint16 = 0xFFFF
	for _, b := range data {
		crc ^= uint16(b) << 8
		for i := 0; i < 8; i++ {
			if (crc & 0x8000) != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}

func humanizeUsername(raw string) string {
	s := strings.TrimPrefix(strings.TrimPrefix(raw, "pppoe-"), "hs-")
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' || r == '.' })
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		}
	}
	if len(parts) == 0 {
		return raw
	}
	return strings.Join(parts, " ")
}
