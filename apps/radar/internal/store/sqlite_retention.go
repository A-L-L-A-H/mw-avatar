package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

const defaultRetentionPolicyID = "default"

// GetRetentionPolicy returns the configured retention policy (all zeros = keep forever).
func (s *SQLiteStore) GetRetentionPolicy() (model.RetentionPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var p model.RetentionPolicy
	var updatedAt sql.NullTime
	err := s.db.QueryRow(`
		SELECT observation_days, traffic_bucket_days, device_session_days,
		       audit_log_days, edge_sync_history_days, edge_spool_sent_days,
		       updated_at, updated_by
		FROM retention_policy
		WHERE id = ?
	`, defaultRetentionPolicyID).Scan(
		&p.ObservationDays,
		&p.TrafficBucketDays,
		&p.DeviceSessionDays,
		&p.AuditLogDays,
		&p.EdgeSyncHistoryDays,
		&p.EdgeSpoolSentDays,
		&updatedAt,
		&p.UpdatedBy,
	)
	if err == sql.ErrNoRows {
		return model.RetentionPolicy{}, nil
	}
	if err != nil {
		return model.RetentionPolicy{}, fmt.Errorf("get retention policy: %w", err)
	}
	if updatedAt.Valid {
		t := updatedAt.Time.UTC()
		p.UpdatedAt = &t
	}
	return p, nil
}

// SaveRetentionPolicy persists the global retention policy.
func (s *SQLiteStore) SaveRetentionPolicy(policy model.RetentionPolicy) error {
	if policy.ObservationDays < 0 || policy.TrafficBucketDays < 0 ||
		policy.DeviceSessionDays < 0 || policy.AuditLogDays < 0 ||
		policy.EdgeSyncHistoryDays < 0 || policy.EdgeSpoolSentDays < 0 {
		return fmt.Errorf("retention days must be >= 0")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	if policy.UpdatedAt != nil {
		now = policy.UpdatedAt.UTC()
	}

	_, err := s.db.Exec(`
		INSERT INTO retention_policy (
			id, observation_days, traffic_bucket_days, device_session_days,
			audit_log_days, edge_sync_history_days, edge_spool_sent_days,
			updated_at, updated_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			observation_days = excluded.observation_days,
			traffic_bucket_days = excluded.traffic_bucket_days,
			device_session_days = excluded.device_session_days,
			audit_log_days = excluded.audit_log_days,
			edge_sync_history_days = excluded.edge_sync_history_days,
			edge_spool_sent_days = excluded.edge_spool_sent_days,
			updated_at = excluded.updated_at,
			updated_by = excluded.updated_by
	`, defaultRetentionPolicyID,
		policy.ObservationDays,
		policy.TrafficBucketDays,
		policy.DeviceSessionDays,
		policy.AuditLogDays,
		policy.EdgeSyncHistoryDays,
		policy.EdgeSpoolSentDays,
		now,
		policy.UpdatedBy,
	)
	if err != nil {
		return fmt.Errorf("save retention policy: %w", err)
	}
	return nil
}

// EnforceRetention deletes records older than the configured retention windows.
// A 0-day setting means "keep forever". Active device sessions and pending edge spool
// entries are never deleted by retention.
func (s *SQLiteStore) EnforceRetention(now time.Time) (model.RetentionPurgeResult, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}

	policy, err := s.GetRetentionPolicy()
	if err != nil {
		return model.RetentionPurgeResult{}, err
	}

	res := model.RetentionPurgeResult{ExecutedAt: now}

	s.mu.Lock()
	defer s.mu.Unlock()

	execDelete := func(query string, args ...any) (int, error) {
		r, err := s.db.Exec(query, args...)
		if err != nil {
			return 0, err
		}
		n, _ := r.RowsAffected()
		return int(n), nil
	}

	if policy.ObservationDays > 0 {
		cutoff := now.AddDate(0, 0, -policy.ObservationDays)
		n, err := execDelete(`DELETE FROM observations WHERE timestamp < ?`, cutoff)
		if err != nil {
			return res, fmt.Errorf("purge observations: %w", err)
		}
		res.ObservationsDeleted = n
	}

	if policy.TrafficBucketDays > 0 {
		cutoff := now.AddDate(0, 0, -policy.TrafficBucketDays)
		n, err := execDelete(`DELETE FROM traffic_buckets WHERE bucket_end < ?`, cutoff)
		if err != nil {
			return res, fmt.Errorf("purge traffic_buckets: %w", err)
		}
		res.TrafficBucketsDeleted = n
	}

	if policy.DeviceSessionDays > 0 {
		cutoff := now.AddDate(0, 0, -policy.DeviceSessionDays)
		n, err := execDelete(`DELETE FROM device_sessions WHERE is_active = 0 AND ended_at IS NOT NULL AND ended_at < ?`, cutoff)
		if err != nil {
			return res, fmt.Errorf("purge device_sessions: %w", err)
		}
		res.DeviceSessionsDeleted = n
	}

	if policy.AuditLogDays > 0 {
		cutoff := now.AddDate(0, 0, -policy.AuditLogDays)
		n, err := execDelete(`DELETE FROM audit_log WHERE timestamp < ?`, cutoff)
		if err != nil {
			return res, fmt.Errorf("purge audit_log: %w", err)
		}
		res.AuditLogsDeleted = n
	}

	if policy.EdgeSyncHistoryDays > 0 {
		cutoff := now.AddDate(0, 0, -policy.EdgeSyncHistoryDays)
		n, err := execDelete(`DELETE FROM edge_sync_history WHERE received_at < ?`, cutoff)
		if err != nil {
			return res, fmt.Errorf("purge edge_sync_history: %w", err)
		}
		res.EdgeSyncDeleted = n
	}

	if policy.EdgeSpoolSentDays > 0 {
		cutoff := now.AddDate(0, 0, -policy.EdgeSpoolSentDays)
		n, err := execDelete(`DELETE FROM edge_spool WHERE status IN ('sent', 'poisoned') AND created_at < ?`, cutoff)
		if err != nil {
			return res, fmt.Errorf("purge edge_spool: %w", err)
		}
		res.EdgeSpoolDeleted = n
	}

	// Refresh in-memory observations cache after database purge to stay consistent.
	if policy.ObservationDays > 0 || policy.AuditLogDays > 0 ||
		policy.TrafficBucketDays > 0 || policy.DeviceSessionDays > 0 ||
		policy.EdgeSyncHistoryDays > 0 || policy.EdgeSpoolSentDays > 0 {
		if err := s.reloadObservationsLocked(); err != nil {
			return res, fmt.Errorf("reload observations after purge: %w", err)
		}
	}

	return res, nil
}
