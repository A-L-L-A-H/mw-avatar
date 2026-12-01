import { formatBytes, type RadarOverview } from '@/lib/radar-engine'

interface Props {
  overview: RadarOverview
  maxBucketBytes: number
  title: string
  note: string
}

export function RadarTrafficBars({ overview, maxBucketBytes, title, note }: Props) {
  return (
    <div className="radar-panel">
      <div className="radar-panel-head">
        <div>
          <span className="mono-label">01 / {title}</span>
          <p className="radar-panel-sub">{note}</p>
        </div>
      </div>
      <div className="radar-bars" role="img" aria-label={title}>
        {overview.trafficSeries.map((bucket) => {
          const total = bucket.rxBytes + bucket.txBytes
          const pct = total > 0 ? Math.max(6, Math.round((total / maxBucketBytes) * 100)) : 2
          return (
            <div
              key={bucket.hourLabel}
              className="radar-bar-col"
              title={`${bucket.hourLabel} UTC — RX ${formatBytes(bucket.rxBytes)} / TX ${formatBytes(bucket.txBytes)} (${bucket.queries} signals)`}
            >
              <div className="radar-bar-track">
                <div
                  className={`radar-bar-fill ${bucket.hourLabel === overview.peakHour ? 'is-peak' : ''}`}
                  style={{ height: `${pct}%` }}
                />
              </div>
              <span className="radar-bar-label">{bucket.hourLabel.slice(0, 2)}</span>
            </div>
          )
        })}
      </div>
    </div>
  )
}
