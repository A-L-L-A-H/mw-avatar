package store

import (
	"database/sql"
	"fmt"

	"github.com/avatar-workshop/radar/internal/model"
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
