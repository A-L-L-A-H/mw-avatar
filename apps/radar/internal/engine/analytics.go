package engine

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// BuildOverview aggregates devices and observable signals into a single RADAR snapshot in UTC.
func BuildOverview(devices []model.Device, observations []model.Observation, now time.Time) model.Overview {
	return BuildOverviewInLocation(devices, observations, now, time.UTC)
}

// BuildOverviewInLocation aggregates devices and observable signals, labelling the rolling
// hourly traffic buckets in loc so a report rendered for a chosen timezone shows hours that
// align with that timezone's clock. Timestamps are never shifted; only bucket boundaries and
// the peak-hour label follow loc.
func BuildOverviewInLocation(devices []model.Device, observations []model.Observation, now time.Time, loc *time.Location) model.Overview {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if loc == nil {
		loc = time.UTC
	}

	devMap := make(map[string]model.Device, len(devices))
	devCatBytes := make(map[string]map[string]int64, len(devices))
	for _, d := range devices {
		d.RxBytes = 0
		d.TxBytes = 0
		d.QueryCount = 0
		d.TopCategory = "Unclassified"
		devMap[d.ID] = d
		devCatBytes[d.ID] = make(map[string]int64)
	}

	type catAgg struct {
		queries    int
		totalBytes int64
		domains    map[string]int64
	}
	catMap := make(map[string]*catAgg)

	// Prepare rolling 12-hour traffic buckets ending at the anchor hour on loc's wall clock,
	// so a report rendered for another timezone shows local hour boundaries rather than UTC ones.
	localNow := now.In(loc)
	anchorHour := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), localNow.Hour(), 0, 0, 0, loc)
	buckets := make([]model.TrafficBucket, 12)
	bucketIndex := make(map[string]int, 12)
	for i := 0; i < 12; i++ {
		t := anchorHour.Add(-time.Duration(11-i) * time.Hour)
		label := t.Format("15:00")
		buckets[i] = model.TrafficBucket{
			ID:          fmt.Sprintf("tb-overview-%s-%d", "hourly", t.Unix()),
			RouterID:    "overview",
			BucketType:  "hourly",
			BucketStart: t,
			BucketEnd:   t.Add(time.Hour),
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		bucketIndex[label] = i
	}

	var totalRx, totalTx int64
	for _, obs := range observations {
		totalRx += obs.RxBytes
		totalTx += obs.TxBytes
		bytesTotal := obs.RxBytes + obs.TxBytes

		if d, ok := devMap[obs.DeviceID]; ok {
			d.RxBytes += obs.RxBytes
			d.TxBytes += obs.TxBytes
			d.QueryCount++
			if obs.Timestamp.After(d.LastSeen) {
				d.LastSeen = obs.Timestamp
			}
			devMap[obs.DeviceID] = d
			devCatBytes[obs.DeviceID][obs.Category] += bytesTotal
		}

		agg, ok := catMap[obs.Category]
		if !ok {
			agg = &catAgg{domains: make(map[string]int64)}
			catMap[obs.Category] = agg
		}
		agg.queries++
		agg.totalBytes += bytesTotal
		if obs.Domain != "" {
			agg.domains[obs.Domain] += bytesTotal
		}

		hLabel := obs.Timestamp.In(loc).Format("15:00")
		if idx, exists := bucketIndex[hLabel]; exists {
			buckets[idx].RxBytes += obs.RxBytes
			buckets[idx].TxBytes += obs.TxBytes
			buckets[idx].PacketCount++
		}
	}

	// Finalize device list sorted by total bandwidth descending.
	enrichedDevices := make([]model.Device, 0, len(devMap))
	for id, d := range devMap {
		var bestCat string
		var bestBytes int64 = -1
		for cat, b := range devCatBytes[id] {
			if b > bestBytes {
				bestBytes = b
				bestCat = cat
			}
		}
		if bestCat != "" {
			d.TopCategory = bestCat
		}
		enrichedDevices = append(enrichedDevices, d)
	}
	sort.Slice(enrichedDevices, func(i, j int) bool {
		bi := enrichedDevices[i].RxBytes + enrichedDevices[i].TxBytes
		bj := enrichedDevices[j].RxBytes + enrichedDevices[j].TxBytes
		if bi == bj {
			return enrichedDevices[i].IP < enrichedDevices[j].IP
		}
		return bi > bj
	})

	// Finalize category breakdown sorted by total bytes descending.
	grandTotal := totalRx + totalTx
	categories := make([]model.CategoryStat, 0, len(catMap))
	for name, agg := range catMap {
		share := 0.0
		if grandTotal > 0 {
			share = math.Round((float64(agg.totalBytes)/float64(grandTotal))*1000) / 10
		}
		categories = append(categories, model.CategoryStat{
			Category:   name,
			Queries:    agg.queries,
			TotalBytes: agg.totalBytes,
			SharePct:   share,
			TopDomains: topKeys(agg.domains, 3),
		})
	}
	sort.Slice(categories, func(i, j int) bool {
		if categories[i].TotalBytes == categories[j].TotalBytes {
			return categories[i].Category < categories[j].Category
		}
		return categories[i].TotalBytes > categories[j].TotalBytes
	})

	topCategory := "None"
	if len(categories) > 0 {
		topCategory = categories[0].Category
	}

	peakHour := buckets[len(buckets)-1].BucketStart.Format("15:00")
	var peakBytes int64 = -1
	for _, b := range buckets {
		if total := b.RxBytes + b.TxBytes; total > peakBytes {
			peakBytes = total
			peakHour = b.BucketStart.Format("15:00")
		}
	}

	// Sort observations newest first.
	sortedObs := make([]model.Observation, len(observations))
	copy(sortedObs, observations)
	sort.Slice(sortedObs, func(i, j int) bool {
		return sortedObs[i].Timestamp.After(sortedObs[j].Timestamp)
	})

	return model.Overview{
		Engine:        "radar-go",
		Version:       model.Version,
		GeneratedAt:   now,
		TotalRxBytes:  totalRx,
		TotalTxBytes:  totalTx,
		ActiveDevices: len(enrichedDevices),
		TotalSignals:  len(sortedObs),
		TopCategory:   topCategory,
		PeakHour:      peakHour,
		Categories:    categories,
		TrafficSeries: buckets,
		Devices:       enrichedDevices,
		Observations:  sortedObs,
	}
}

func topKeys(m map[string]int64, limit int) []string {
	type kv struct {
		k string
		v int64
	}
	pairs := make([]kv, 0, len(m))
	for k, v := range m {
		pairs = append(pairs, kv{k: k, v: v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].v == pairs[j].v {
			return pairs[i].k < pairs[j].k
		}
		return pairs[i].v > pairs[j].v
	})
	if len(pairs) > limit {
		pairs = pairs[:limit]
	}
	out := make([]string, len(pairs))
	for i, p := range pairs {
		out[i] = p.k
	}
	return out
}
