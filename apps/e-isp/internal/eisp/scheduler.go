package eisp

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const NotificationTokenKeyEnv = "EISP_NOTIFICATION_TOKEN_KEY"
const minimumNotificationTokenKeyBytes = 32

var ErrNotificationTokenKeyRequired = errors.New("EISP_NOTIFICATION_TOKEN_KEY must contain at least 32 bytes")

// SchedulerRun reports the outcome of one deterministic maintenance cycle.
type SchedulerRun struct {
	RunAt           string   `json:"runAt"`
	Period          string   `json:"period"`
	InvoicesCreated int      `json:"invoicesCreated"`
	ReminderCount   int      `json:"reminderCount"`
	ReminderTokens  []string `json:"reminderTokens"`
}

// NotificationDraft is a zero-PII message addressed only by an opaque account token.
type NotificationDraft struct {
	ID              string `json:"id"`
	AccountToken    string `json:"accountToken"`
	Template        string `json:"template"`
	Subject         string `json:"subject"`
	Body            string `json:"body"`
	AmountIDR       int64  `json:"amountIdr"`
	DueDate         string `json:"dueDate"`
	DeliveryChannel string `json:"deliveryChannel"`
}

// AccountToken derives a stable opaque identifier using a deployment-held secret.
// Tokens are not reversible identifiers; callers must keep the key out of logs and responses.
func AccountToken(subscriberID string, key []byte) (string, error) {
	if len(key) < minimumNotificationTokenKeyBytes {
		return "", ErrNotificationTokenKeyRequired
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte("e-isp-account:" + strings.TrimSpace(subscriberID)))
	return "acct_" + hex.EncodeToString(mac.Sum(nil)[:8]), nil
}

// BuildOverdueReminders creates one zero-PII notice per unpaid invoice at or past its due date.
// Phone numbers, names, usernames, IP addresses and MAC addresses are never included.
func BuildOverdueReminders(snap Snapshot, now time.Time, tokenKey []byte) ([]NotificationDraft, error) {
	if len(tokenKey) < minimumNotificationTokenKeyBytes {
		return nil, ErrNotificationTokenKeyRequired
	}
	today := now.UTC().Format("2006-01-02")
	drafts := make([]NotificationDraft, 0)
	for _, inv := range snap.Invoices {
		if inv.Status == "UNPAID" || inv.Status == "OVERDUE" {
			if inv.DueDate == "" || inv.DueDate > today {
				continue
			}
			token, err := AccountToken(inv.SubscriberID, tokenKey)
			if err != nil {
				return nil, err
			}
			amount := fmt.Sprintf("Rp %d", inv.AmountIDR)
			drafts = append(drafts, NotificationDraft{
				ID:              "NOTIF-" + inv.ID,
				AccountToken:    token,
				Template:        "INVOICE_DUE_ZERO_PII",
				Subject:         "Tagihan AVATAR NET menunggu pembayaran",
				Body:            "Tagihan " + inv.Period + " sebesar " + amount + " jatuh tempo " + inv.DueDate + ". Gunakan kode akun " + token + " di portal pembayaran. Pesan ini sengaja tanpa nama, nomor telepon, atau alamat.",
				AmountIDR:       inv.AmountIDR,
				DueDate:         inv.DueDate,
				DeliveryChannel: "PORTAL_TOKEN",
			})
		}
	}
	sort.Slice(drafts, func(i, j int) bool { return drafts[i].ID < drafts[j].ID })
	return drafts, nil
}

// RunScheduler generates the selected invoice cycle and zero-PII reminder tokens.
// It does not execute queued jobs, isolate subscribers, or send messages.
func (l *Ledger) RunScheduler(period string, now time.Time, tokenKey []byte) (SchedulerRun, error) {
	if len(tokenKey) < minimumNotificationTokenKeyBytes {
		return SchedulerRun{}, ErrNotificationTokenKeyRequired
	}
	invoicesCreated, snap := l.GenerateCycleInvoices(period, now)
	reminders, err := BuildOverdueReminders(snap, now, tokenKey)
	if err != nil {
		return SchedulerRun{}, err
	}
	tokens := make([]string, 0, len(reminders))
	for _, r := range reminders {
		tokens = append(tokens, r.AccountToken)
	}
	return SchedulerRun{
		RunAt:           now.UTC().Format(time.RFC3339),
		Period:          snap.Period,
		InvoicesCreated: invoicesCreated,
		ReminderCount:   len(reminders),
		ReminderTokens:  tokens,
	}, nil
}
