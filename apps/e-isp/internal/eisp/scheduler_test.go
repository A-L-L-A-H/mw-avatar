package eisp

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var testNotificationKey = []byte("test-only-eisp-notification-key-32bytes")

func TestBuildOverdueRemindersAreZeroPIIAndDeterministic(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	ledger, err := NewLedger("", true)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	period := now.UTC().Format("2006-01")
	if _, snap := ledger.GenerateCycleInvoices(period, now); snap.Period != period {
		t.Fatalf("expected generated period %s, got %s", period, snap.Period)
	}
	snap := ledger.Snapshot(now)

	var seededPhone, seededName, seededUsername string
	for _, s := range snap.Subscribers {
		if s.Phone != "" && seededPhone == "" {
			seededPhone = s.Phone
			seededName = s.Name
			seededUsername = s.Username
		}
	}
	if seededPhone == "" {
		t.Fatal("expected seeded subscriber phone for negative PII assertion")
	}

	reminders, err := BuildOverdueReminders(snap, now, testNotificationKey)
	if err != nil {
		t.Fatalf("BuildOverdueReminders: %v", err)
	}
	if len(reminders) == 0 {
		t.Fatal("expected overdue reminders from seeded data")
	}

	raw, err := json.Marshal(reminders)
	if err != nil {
		t.Fatalf("marshal reminders: %v", err)
	}
	serialized := strings.ToLower(string(raw))
	for _, forbidden := range []string{seededPhone, seededName, seededUsername, "mac", "\"ip\""} {
		if forbidden != "" && strings.Contains(serialized, strings.ToLower(forbidden)) {
			t.Fatalf("zero-PII leak: reminder JSON contains %q: %s", forbidden, serialized)
		}
	}

	again, err := BuildOverdueReminders(snap, now, testNotificationKey)
	if err != nil {
		t.Fatalf("BuildOverdueReminders repeat: %v", err)
	}
	if len(again) != len(reminders) {
		t.Fatalf("reminder count changed: %d vs %d", len(reminders), len(again))
	}
	for i := range reminders {
		if reminders[i] != again[i] {
			t.Fatalf("reminder %d is nondeterministic: %+v vs %+v", i, reminders[i], again[i])
		}
	}

	token02, err := AccountToken("sub-02", testNotificationKey)
	if err != nil {
		t.Fatal(err)
	}
	token03, err := AccountToken("sub-03", testNotificationKey)
	if err != nil {
		t.Fatal(err)
	}
	if token02 == token03 {
		t.Fatal("different subscribers must receive different opaque tokens")
	}
	trimmedToken, err := AccountToken(" sub-02 ", testNotificationKey)
	if err != nil {
		t.Fatal(err)
	}
	if trimmedToken != token02 {
		t.Fatal("account tokens should normalize surrounding whitespace")
	}
}

func TestRunSchedulerRequiresSecretKey(t *testing.T) {
	ledger, err := NewLedger("", true)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	if _, err := ledger.RunScheduler("2026-12", time.Now(), []byte("short")); err != ErrNotificationTokenKeyRequired {
		t.Fatalf("expected key requirement error, got %v", err)
	}
}

func TestRunSchedulerGeneratesInvoicesAndReminderTokens(t *testing.T) {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	ledger, err := NewLedger("", true)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}

	run, err := ledger.RunScheduler("2026-12", now, testNotificationKey)
	if err != nil {
		t.Fatalf("RunScheduler: %v", err)
	}
	if run.Period != "2026-12" {
		t.Fatalf("expected period 2026-12, got %s", run.Period)
	}
	if run.ReminderCount != len(run.ReminderTokens) {
		t.Fatalf("reminder count %d != token count %d", run.ReminderCount, len(run.ReminderTokens))
	}
	for _, token := range run.ReminderTokens {
		if !strings.HasPrefix(token, "acct_") {
			t.Fatalf("invalid opaque token %q", token)
		}
	}
}
