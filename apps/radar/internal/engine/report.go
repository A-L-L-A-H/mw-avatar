package engine

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// FormatReport renders a RADAR usage report in json, csv, or markdown format.
func FormatReport(overview model.Overview, format string) (string, string, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "json":
		raw, err := json.MarshalIndent(overview, "", "  ")
		if err != nil {
			return "", "", err
		}
		return string(raw), "application/json; charset=utf-8", nil

	case "csv":
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write([]string{"device_label", "owner", "group", "ip", "mac", "top_category", "queries", "rx_bytes", "tx_bytes", "total_mb"})
		for _, d := range overview.Devices {
			totalMB := float64(d.RxBytes+d.TxBytes) / (1024 * 1024)
			_ = w.Write([]string{
				sanitizeCSVCell(d.Label),
				sanitizeCSVCell(d.Owner),
				sanitizeCSVCell(d.Group),
				sanitizeCSVCell(d.IP),
				sanitizeCSVCell(d.MAC),
				sanitizeCSVCell(d.TopCategory),
				fmt.Sprintf("%d", d.QueryCount),
				fmt.Sprintf("%d", d.RxBytes),
				fmt.Sprintf("%d", d.TxBytes),
				fmt.Sprintf("%.2f", totalMB),
			})
		}
		w.Flush()
		if err := w.Error(); err != nil {
			return "", "", err
		}
		return buf.String(), "text/csv; charset=utf-8", nil

	case "markdown", "md":
		var b strings.Builder
		b.WriteString("# RADAR Usage Report\n\n")
		b.WriteString(fmt.Sprintf("- **Generated**: %s\n", overview.GeneratedAt.UTC().Format(time.RFC3339)))
		b.WriteString(fmt.Sprintf("- **Engine**: `%s` v%s\n", overview.Engine, overview.Version))
		b.WriteString(fmt.Sprintf("- **Total Bandwidth**: RX %s / TX %s\n", HumanBytes(overview.TotalRxBytes), HumanBytes(overview.TotalTxBytes)))
		b.WriteString(fmt.Sprintf("- **Active Devices**: %d | **Observed Signals**: %d\n", overview.ActiveDevices, overview.TotalSignals))
		b.WriteString(fmt.Sprintf("- **Top Observable Category**: %s | **Peak Window**: %s\n\n", overview.TopCategory, overview.PeakHour))

		b.WriteString("## Observable Domain Categories\n\n")
		b.WriteString("| Category | Signals | Share | Bandwidth | Top Domains |\n")
		b.WriteString("| --- | ---: | ---: | ---: | --- |\n")
		for _, c := range overview.Categories {
			b.WriteString(fmt.Sprintf("| %s | %d | %.1f%% | %s | %s |\n",
				c.Category, c.Queries, c.SharePct, HumanBytes(c.TotalBytes), strings.Join(c.TopDomains, ", ")))
		}

		b.WriteString("\n## Mapped Devices\n\n")
		b.WriteString("| Device | Owner | IP | Top Category | Signals | Bandwidth |\n")
		b.WriteString("| --- | --- | --- | --- | ---: | ---: |\n")
		for _, d := range overview.Devices {
			b.WriteString(fmt.Sprintf("| %s | %s | `%s` | %s | %d | %s |\n",
				d.Label, d.Owner, d.IP, d.TopCategory, d.QueryCount, HumanBytes(d.RxBytes+d.TxBytes)))
		}
		b.WriteString("\n_Note: Classification uses observable router metadata and domain signals only; HTTPS traffic is not decrypted._\n")
		return b.String(), "text/markdown; charset=utf-8", nil

	default:
		return "", "", fmt.Errorf("unsupported report format %q (expected json, csv, or markdown)", format)
	}
}

// HumanBytes formats bytes into readable units.
func HumanBytes(n int64) string {
	const unit = 1024.0
	v := float64(n)
	switch {
	case v >= unit*unit*unit:
		return fmt.Sprintf("%.2f GB", v/(unit*unit*unit))
	case v >= unit*unit:
		return fmt.Sprintf("%.1f MB", v/(unit*unit))
	case v >= unit:
		return fmt.Sprintf("%.1f KB", v/unit)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

// sanitizeCSVCell prefixes spreadsheet formula lead characters to prevent CSV injection.
func sanitizeCSVCell(v string) string {
	if len(v) == 0 {
		return v
	}
	switch v[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + v
	default:
		return v
	}
}
