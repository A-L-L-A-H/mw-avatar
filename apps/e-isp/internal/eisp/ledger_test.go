package eisp

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/avatar-workshop/e-isp/internal/radarclient"
)

func TestBuildQrisPayloadAndCRC16(t *testing.T) {
	payload := BuildQrisPayload("AVATAR NET 06S", "JAKARTA", 165000, "QRIS-0102-001")
	if !strings.HasPrefix(payload, "000201010212") {
		t.Fatalf("expected dynamic EMVCo header, got %q", payload)
	}
	if !strings.Contains(payload, "5406165000") {
		t.Fatalf("expected IDR amount tag 5406165000 in %q", payload)
	}
	body := payload[:len(payload)-4]
	gotCRC := payload[len(payload)-4:]
	wantCRC := fmtHex4(CRC16CCITT([]byte(body)))
	if gotCRC != wantCRC {
		t.Fatalf("CRC mismatch: got %s, want %s", gotCRC, wantCRC)
	}
}

func fmtHex4(v uint16) string {
	const digits = "0123456789ABCDEF"
	return string([]byte{
		digits[(v>>12)&0xF],
		digits[(v>>8)&0xF],
		digits[(v>>4)&0xF],
		digits[v&0xF],
	})
}

func TestQrisPaidTriggersAutoRestoreForIsolatedSubscriber(t *testing.T) {
	now := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	ledger, err := NewLedger("", true)
	if err != nil {
		t.Fatalf("NewLedger failed: %v", err)
	}

	snap := ledger.Snapshot(now)
	var targetInv string
	for _, inv := range snap.Invoices {
		if inv.SubscriberID == "sub-02" {
			targetInv = inv.ID
			break
		}
	}
	if targetInv == "" {
		t.Fatal("expected seeded invoice for sub-02")
	}

	session, _, err := ledger.CreateQrisSession(targetInv, now)
	if err != nil {
		t.Fatalf("CreateQrisSession failed: %v", err)
	}

	resolved, autoJob, afterSnap, err := ledger.ResolveQrisSession(session.RefID, "PAID", now.Add(time.Minute))
	if err != nil {
		t.Fatalf("ResolveQrisSession failed: %v", err)
	}
	if resolved.Status != "PAID" {
		t.Fatalf("expected PAID, got %s", resolved.Status)
	}
	if autoJob == nil || autoJob.Action != "RESTORE" || autoJob.Trigger != "AUTO_QRIS" {
		t.Fatalf("expected AUTO_QRIS RESTORE job, got %+v", autoJob)
	}
	for _, sub := range afterSnap.Subscribers {
		if sub.ID == "sub-02" && sub.Status != "ACTIVE" {
			t.Fatalf("expected sub-02 ACTIVE after QRIS PAID, got %s", sub.Status)
		}
	}
}

func TestSyncFromRadarAndPortableJSONPersistence(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	file := filepath.Join(t.TempDir(), "eisp-ledger.json")
	ledger, err := NewLedger(file, true)
	if err != nil {
		t.Fatalf("NewLedger failed: %v", err)
	}

	added, snap := ledger.SyncFromRadar(
		[]radarclient.RouterProfile{{ID: "pop-barat", Name: "POP-BARAT-HEX", Host: "10.60.3.1", Enabled: true}},
		[]radarclient.Device{{ID: "dev-99", IP: "10.60.3.50", MAC: "AA:BB:CC:DD:EE:50", Hostname: "pppoe-pak-budi", Label: "Pak Budi", RouterSource: "pop-barat"}},
		now,
	)
	if added < 3 {
		t.Fatalf("expected at least 3 synced subscribers, got %d", added)
	}
	if snap.Summary.PendingDiscovery != 0 {
		t.Fatalf("expected 0 pending discoveries, got %d", snap.Summary.PendingDiscovery)
	}

	reloaded, err := NewLedger(file, false)
	if err != nil {
		t.Fatalf("reload NewLedger failed: %v", err)
	}
	if reloaded.Snapshot(now).Summary.SubscriberCount != snap.Summary.SubscriberCount {
		t.Fatal("subscriber count mismatch after portable JSON reload")
	}
}

func TestBuildRouterOSCommandSanitizesInjection(t *testing.T) {
	cmd := BuildRouterOSCommand(`bad"; /system reboot; #`, "pppoe", "ISOLATE", "pppoe-20m", "ISOLIR-HALUS")
	if strings.Contains(cmd, "; /system") {
		t.Fatalf("expected RouterOS injection tokens stripped, got %q", cmd)
	}
}

func TestCashPaymentSettlementAndTwoPhaseSafeIsolir(t *testing.T) {
	mdr, net := CalculateMdrFee(100000, DefaultQrisMdrBps)
	if mdr != 700 || net != 99300 {
		t.Fatalf("unexpected MDR calculation: mdr=%d net=%d", mdr, net)
	}

	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	ledger, err := NewLedger("", true)
	if err != nil {
		t.Fatalf("NewLedger failed: %v", err)
	}

	// Phase 1 dry-run captures sub-04 (ACTIVE + OVERDUE)
	preview, _ := ledger.PreviewIsolateOverdue(now)
	if preview.AffectedCount < 1 || !strings.HasPrefix(preview.BatchSnapshotToken, "batch_") {
		t.Fatalf("expected valid dry-run preview, got %+v", preview)
	}
	if !strings.Contains(preview.RollbackScript, "rollback-restore.rsc") {
		t.Fatalf("expected rollback script header, got %q", preview.RollbackScript)
	}

	// Paying sub-02 via cash triggers AUTO_CASH restore; paying sub-04 invalidates batch token
	snap := ledger.Snapshot(now)
	var invSub02, invSub04 string
	for _, inv := range snap.Invoices {
		if inv.SubscriberID == "sub-02" {
			invSub02 = inv.ID
		}
		if inv.SubscriberID == "sub-04" {
			invSub04 = inv.ID
		}
	}

	paid02, autoJob, _, err := ledger.RecordCashPayment(invSub02, "Teknisi Budi", now)
	if err != nil {
		t.Fatalf("RecordCashPayment(sub-02) failed: %v", err)
	}
	if paid02.PaymentMethod != "CASH" || autoJob == nil || autoJob.Trigger != "AUTO_CASH" {
		t.Fatalf("expected CASH + AUTO_CASH restore, got inv=%+v job=%+v", paid02, autoJob)
	}

	// Duplicate payment guard
	_, _, _, dupErr := ledger.RecordCashPayment(invSub02, "Teknisi Budi", now)
	var domErr *DomainError
	if !errors.As(dupErr, &domErr) || domErr.Code != ErrCodeDuplicatePaymentConflict {
		t.Fatalf("expected DUPLICATE_PAYMENT_CONFLICT, got %v", dupErr)
	}

	// Pay sub-04 via cash -> invalidates preview.BatchSnapshotToken
	_, _, afterCashSnap, err := ledger.RecordCashPayment(invSub04, "Teknisi Budi", now)
	if err != nil {
		t.Fatalf("RecordCashPayment(sub-04) failed: %v", err)
	}
	if afterCashSnap.Summary.CashUnsettledIDR != paid02.AmountIDR+450000 {
		t.Fatalf("unexpected unsettled cash: %d", afterCashSnap.Summary.CashUnsettledIDR)
	}

	// Phase 2 with stale token must abort with STALE_BATCH_SNAPSHOT
	_, staleErr := ledger.IsolateOverdueBatchSafe(true, preview.BatchSnapshotToken, now)
	var staleDom *DomainError
	if !errors.As(staleErr, &staleDom) || staleDom.Code != ErrCodeStaleBatchSnapshot {
		t.Fatalf("expected STALE_BATCH_SNAPSHOT, got %v", staleErr)
	}

	// Idempotent technician settlement
	settle1, err := ledger.SettleTechnicianCash("Teknisi Budi", now)
	if err != nil || settle1.SettledCount != 2 || settle1.SettlementBatchID == nil {
		t.Fatalf("unexpected settle1: %+v err=%v", settle1, err)
	}
	if settle1.Snapshot.Summary.CashUnsettledIDR != 0 {
		t.Fatalf("expected 0 unsettled cash after settlement, got %d", settle1.Snapshot.Summary.CashUnsettledIDR)
	}
	settle2, err := ledger.SettleTechnicianCash("Teknisi Budi", now)
	if err != nil || settle2.SettledCount != 0 || settle2.SettlementBatchID != nil {
		t.Fatalf("expected idempotent 0 on second settlement, got %+v err=%v", settle2, err)
	}
}
