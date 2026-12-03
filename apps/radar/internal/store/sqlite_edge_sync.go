package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
	"github.com/google/uuid"
)

func queryEdgeSyncHistory(db *sql.DB) ([]model.EdgeSyncRecord, error) {
	rows, err := db.Query(`SELECT batch_id, site_id, router_id, received_at, observation_count, device_count FROM edge_sync_history ORDER BY received_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []model.EdgeSyncRecord
	for rows.Next() {
		var record model.EdgeSyncRecord
		if err := rows.Scan(&record.BatchID, &record.SiteID, &record.RouterID, &record.ReceivedAt, &record.ObservationCount, &record.DeviceCount); err != nil {
			return nil, fmt.Errorf("scan edge sync history: %w", err)
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

// InsertEdgeSpool adds a new batch to the durable edge spool.
func (s *SQLiteStore) InsertEdgeSpool(entry model.EdgeSpoolEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if entry.ID == "" {
		entry.ID = uuid.NewString()
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	if entry.NextAttempt.IsZero() {
		entry.NextAttempt = time.Now().UTC()
	}
	if entry.Status == "" {
		entry.Status = "pending"
	}

	_, err := s.db.Exec(`
		INSERT INTO edge_spool (id, batch_id, site_id, router_id, payload, created_at, attempt_count, next_attempt, last_error, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, entry.ID, entry.BatchID, entry.SiteID, entry.RouterID, entry.Payload, entry.CreatedAt, entry.AttemptCount, entry.NextAttempt, entry.LastError, entry.Status)
	return err
}

// GetPendingEdgeSpool returns up to `limit` pending batches whose next_attempt <= now.
func (s *SQLiteStore) GetPendingEdgeSpool(limit int) ([]model.EdgeSpoolEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 10
	}
	now := time.Now().UTC()
	rows, err := s.db.Query(`
		SELECT id, batch_id, site_id, router_id, payload, created_at, attempt_count, next_attempt, last_error, status
		FROM edge_spool
		WHERE status = 'pending' AND next_attempt <= ?
		ORDER BY created_at ASC
		LIMIT ?
	`, now, limit)
	if err != nil {
		return nil, fmt.Errorf("query pending edge spool: %w", err)
	}
	defer rows.Close()

	var entries []model.EdgeSpoolEntry
	for rows.Next() {
		var e model.EdgeSpoolEntry
		if err := rows.Scan(&e.ID, &e.BatchID, &e.SiteID, &e.RouterID, &e.Payload, &e.CreatedAt, &e.AttemptCount, &e.NextAttempt, &e.LastError, &e.Status); err != nil {
			return nil, fmt.Errorf("scan edge spool entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

// MarkEdgeSpoolSent marks a spooled batch as delivered.
func (s *SQLiteStore) MarkEdgeSpoolSent(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(`UPDATE edge_spool SET status = 'sent', last_error = '' WHERE id = ?`, id)
	return err
}

// UpdateEdgeSpoolAttempt records a failed attempt and schedules the next retry.
func (s *SQLiteStore) UpdateEdgeSpoolAttempt(id string, attempt int, nextAttempt time.Time, lastError string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(`UPDATE edge_spool SET attempt_count = ?, next_attempt = ?, last_error = ? WHERE id = ?`, attempt, nextAttempt, lastError, id)
	return err
}

// PoisonEdgeSpool marks a batch as permanently failed (non-retriable).
func (s *SQLiteStore) PoisonEdgeSpool(id string, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.db.Exec(`UPDATE edge_spool SET status = 'poisoned', last_error = ? WHERE id = ?`, reason, id)
	return err
}
