import { formatBytes, type RadarOverview } from '@/lib/radar-engine'

interface Props {
  overview: RadarOverview
  labels: {
    kpiRx: string
    kpiTx: string
    kpiDevices: string
    kpiSignals: string
    kpiTopCat: string
    kpiPeak: string
  }
}

export function RadarKpiGrid({ overview, labels }: Props) {
  return (
    <div className="radar-kpi-grid" data-testid="radar-kpi-grid">
      <article className="radar-kpi-card">
        <span className="mono-label">{labels.kpiRx}</span>
        <strong>{formatBytes(overview.totalRxBytes)}</strong>
        <small>DOWNSTREAM</small>
      </article>
      <article className="radar-kpi-card">
        <span className="mono-label">{labels.kpiTx}</span>
        <strong>{formatBytes(overview.totalTxBytes)}</strong>
        <small>UPSTREAM</small>
      </article>
      <article className="radar-kpi-card">
        <span className="mono-label">{labels.kpiDevices}</span>
        <strong>{overview.activeDevices}</strong>
        <small>DHCP / ARP / L3</small>
      </article>
      <article className="radar-kpi-card">
        <span className="mono-label">{labels.kpiSignals}</span>
        <strong>{overview.totalSignals}</strong>
        <small>DNS &amp; METADATA</small>
      </article>
      <article className="radar-kpi-card radar-kpi-accent">
        <span className="mono-label">{labels.kpiTopCat}</span>
        <strong>{overview.topCategory}</strong>
        <small>{labels.kpiPeak}: {overview.peakHour}</small>
      </article>
    </div>
  )
}
