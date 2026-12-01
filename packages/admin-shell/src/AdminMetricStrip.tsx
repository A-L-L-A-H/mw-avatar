import { AvatarMetricCell, type StatusTone } from '@avatar/ui'

export interface AdminMetric {
  label: string
  value: string | number
  note?: string
  tone?: StatusTone
}

export function AdminMetricStrip({ metrics }: { metrics: AdminMetric[] }) {
  return (
    <div className="admin-metric-strip">
      {metrics.map((m) => (
        <AvatarMetricCell key={m.label} label={m.label} value={m.value} note={m.note} tone={m.tone} />
      ))}
    </div>
  )
}
