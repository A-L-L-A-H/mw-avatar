package store

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

var sqliteScaleConcurrency = []int{1, 5, 10, 25, 50, 100}

// BenchmarkSQLiteConcurrentEdgeSync measures serialized application transactions
// and SQLite file contention across independent store/DB handles on one host.
// Each operation claims a unique batch and writes one device plus one observation.
// This is a synthetic single-process workload (no network, no batching, unique IDs per op).
// Results are ramp- and duration-specific; they do not establish a universal production capacity.
func BenchmarkSQLiteConcurrentEdgeSync(b *testing.B) {
	for _, concurrency := range sqliteScaleConcurrency {
		b.Run(fmt.Sprintf("connections_%d", concurrency), func(b *testing.B) {
			stores := openScaleStores(b, concurrency)
			b.Cleanup(func() { closeScaleStores(b, stores) })
			b.ReportAllocs()
			successes, busy := runConcurrentScaleBenchmark(b, stores, func(st *SQLiteStore, n int64) error {
				batch := model.EdgeSyncBatch{
					BatchID: fmt.Sprintf("sync-%d", n), SentAt: time.Now().UTC(),
					Devices:      []model.Device{{ID: fmt.Sprintf("device-%d", n), IP: "192.0.2.10"}},
					Observations: []model.Observation{{ID: fmt.Sprintf("observation-%d", n), DeviceID: fmt.Sprintf("device-%d", n), SourceIP: "192.0.2.10"}},
				}
				_, _, _, err := st.IngestEdgeSyncBatch(batch)
				return err
			})
			b.ReportMetric(float64(successes)/b.Elapsed().Seconds(), "successful-batches/s")
			b.ReportMetric(float64(busy), "SQLITE_BUSY_or_LOCKED")
		})
	}
}

// BenchmarkSQLiteConcurrentSyncAndFlowRead measures flow-query throughput
// interleaved with sync writes through independent SQLiteStore handles.
// This is a synthetic single-process workload. Results are ramp- and duration-specific.
func BenchmarkSQLiteConcurrentSyncAndFlowRead(b *testing.B) {
	for _, concurrency := range sqliteScaleConcurrency {
		b.Run(fmt.Sprintf("connections_%d", concurrency), func(b *testing.B) {
			stores := openScaleStores(b, concurrency)
			b.Cleanup(func() { closeScaleStores(b, stores) })
			seed := make([]model.FlowRecord, 100)
			now := time.Now().UTC()
			for i := range seed {
				seed[i] = model.FlowRecord{
					ID: fmt.Sprintf("seed-%d", i), RouterID: "bench-router", ExporterID: "192.0.2.1",
					FlowStart: now.Add(-time.Minute), FlowEnd: now, SrcIP: "192.0.2.10", DstIP: "198.51.100.10",
					ObservationTime: now, CreatedAt: now,
				}
			}
			if got := stores[0].UpsertFlowRecords(seed); got != len(seed) {
				b.Fatalf("seeded %d flow records, want %d", got, len(seed))
			}

			b.ReportAllocs()
			successes, busy := runConcurrentScaleBenchmark(b, stores, func(st *SQLiteStore, n int64) error {
				if _, err := st.GetFlowRecords("bench-router", "", 100); err != nil {
					return fmt.Errorf("read flow records: %w", err)
				}
				batch := model.EdgeSyncBatch{
					BatchID: fmt.Sprintf("mixed-%d", n), SentAt: time.Now().UTC(),
					Observations: []model.Observation{{ID: fmt.Sprintf("mixed-observation-%d", n), DeviceID: "bench-device", SourceIP: "192.0.2.10"}},
				}
				_, _, _, err := st.IngestEdgeSyncBatch(batch)
				return err
			})
			b.ReportMetric(float64(successes)/b.Elapsed().Seconds(), "successful-read-write-pairs/s")
			b.ReportMetric(float64(busy), "SQLITE_BUSY_or_LOCKED")
		})
	}
}

func runConcurrentScaleBenchmark(b *testing.B, stores []*SQLiteStore, operation func(*SQLiteStore, int64) error) (int64, int64) {
	b.Helper()
	var next atomic.Int64
	var successes atomic.Int64
	var busy atomic.Int64
	start := make(chan struct{})
	var workers sync.WaitGroup
	for _, st := range stores {
		workers.Add(1)
		go func(st *SQLiteStore) {
			defer workers.Done()
			<-start
			for {
				n := next.Add(1)
				if n > int64(b.N) {
					return
				}
				if err := operation(st, n); err != nil {
					if isSQLiteBusyOrLocked(err) {
						busy.Add(1)
						continue
					}
					b.Errorf("operation %d: %v", n, err)
					continue
				}
				successes.Add(1)
			}
		}(st)
	}
	b.ResetTimer()
	close(start)
	workers.Wait()
	b.StopTimer()
	return successes.Load(), busy.Load()
}

func isSQLiteBusyOrLocked(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "SQLITE_BUSY") || strings.Contains(s, "SQLITE_LOCKED")
}

func openScaleStores(b *testing.B, concurrency int) []*SQLiteStore {
	b.Helper()
	dbPath := filepath.Join(b.TempDir(), "scale.db")
	stores := make([]*SQLiteStore, concurrency)
	for i := range stores {
		st, err := NewSQLiteStore(dbPath, false)
		if err != nil {
			closeScaleStores(b, stores[:i])
			b.Fatalf("open store %d: %v", i, err)
		}
		stores[i] = st
	}
	return stores
}

func closeScaleStores(b *testing.B, stores []*SQLiteStore) {
	b.Helper()
	for _, st := range stores {
		if err := st.Close(); err != nil {
			b.Errorf("close store: %v", err)
		}
	}
}
