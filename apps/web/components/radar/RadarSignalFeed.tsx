import { X } from 'lucide-react'
import { formatBytes, type RadarObservation } from '@/lib/radar-engine'

interface Props {
  observations: RadarObservation[]
  hasFilter: boolean
  onClearFilter: () => void
  title: string
  clearFilter: string
  noSignals: string
}

export function RadarSignalFeed({ observations, hasFilter, onClearFilter, title, clearFilter, noSignals }: Props) {
  return (
    <div className="radar-panel">
      <div className="radar-panel-head radar-panel-head-wrap">
        <div>
          <span className="mono-label">04 / {title}</span>
        </div>
        {hasFilter && (
          <button type="button" className="radar-btn radar-btn-sm" onClick={onClearFilter}>
            <X size={12} />
            {clearFilter}
          </button>
        )}
      </div>
      {observations.length === 0 ? (
        <p className="radar-empty-feed">{noSignals}</p>
      ) : (
        <ul className="radar-feed" data-testid="radar-signals-feed">
          {observations.map((obs) => (
            <li key={obs.id} className="radar-feed-item">
              <div className="radar-feed-main">
                <strong>{obs.domain}</strong>
                <span className="radar-cat-cell">{obs.category}</span>
              </div>
              <div className="radar-feed-meta">
                <span>{obs.deviceLabel} · {obs.sourceIp}</span>
                <span>
                  {obs.protocol}:{obs.port} · RX {formatBytes(obs.rxBytes)} / TX{' '}
                  {formatBytes(obs.txBytes)}
                </span>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
