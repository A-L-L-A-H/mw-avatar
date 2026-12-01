import { formatBytes, type RadarOverview } from '@/lib/radar-engine'

interface Props {
  overview: RadarOverview
  selectedCategory: string | null
  onSelect: (category: string | null) => void
  title: string
  note: string
}

export function RadarCategoryList({ overview, selectedCategory, onSelect, title, note }: Props) {
  return (
    <div className="radar-panel">
      <div className="radar-panel-head">
        <div>
          <span className="mono-label">02 / {title}</span>
          <p className="radar-panel-sub">{note}</p>
        </div>
      </div>
      <div className="radar-cat-list">
        {overview.categories.map((cat) => {
          const isActive = selectedCategory === cat.category
          return (
            <button
              type="button"
              key={cat.category}
              className={`radar-cat-row ${isActive ? 'is-active' : ''}`}
              onClick={() => onSelect(isActive ? null : cat.category)}
              aria-pressed={isActive}
            >
              <div className="radar-cat-top">
                <strong>{cat.category}</strong>
                <span>
                  {cat.sharePct.toFixed(1)}% · {formatBytes(cat.totalBytes)} · {cat.queries}
                </span>
              </div>
              <div className="radar-cat-bar">
                <span style={{ width: `${Math.max(3, cat.sharePct)}%` }} />
              </div>
              <small>{cat.topDomains.join(' · ')}</small>
            </button>
          )
        })}
      </div>
    </div>
  )
}
