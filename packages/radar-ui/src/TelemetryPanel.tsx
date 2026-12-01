import { AdminMetricStrip, type AdminMetric } from '@avatar/admin-shell'
import { AvatarDivider, AvatarEmptyState } from '@avatar/ui'

export interface CategoryRow {
  category: string
  sharePct: number
  totalBytes: number
  topDomains: string[]
}

export function fmtBytes(n: number): string {
  if (n < 1024) return `${n} B`
  const units = ['KB', 'MB', 'GB', 'TB']
  let i = -1
  do {
    n /= 1024
    i++
  } while (n >= 1024 && i < units.length - 1)
  return `${n.toFixed(1)} ${units[i]}`
}

export interface TelemetryPanelProps {
  metrics: AdminMetric[]
  categories: CategoryRow[]
}

export function TelemetryPanel({ metrics, categories }: TelemetryPanelProps) {
  return (
    <>
      <AdminMetricStrip metrics={metrics} />
      <AvatarDivider label="CATEGORY / ROUTER / DEVICE" />
      <span className="mono-label">RINGKASAN KATEGORI</span>
      {categories.length ? (
        categories.map((c) => (
          <div key={c.category} style={{ marginBottom: 12 }}>
            <div className="category-row">
              <span>{c.category}</span>
              <span>
                {c.sharePct}% · {fmtBytes(c.totalBytes)}
              </span>
            </div>
            <div className="category-bar">
              <i style={{ width: `${Math.max(2, Math.min(100, c.sharePct))}%` }} />
            </div>
            <div className="muted">{c.topDomains.join(' · ')}</div>
          </div>
        ))
      ) : (
        <AvatarEmptyState
          kicker="EMPTY"
          title="Belum ada data."
          description="Ingest log MikroTik atau hubungkan router untuk mengisi bench ini."
        />
      )}
    </>
  )
}
