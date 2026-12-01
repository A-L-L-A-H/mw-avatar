import type { ReactNode } from 'react'

export interface DataPanelProps {
  label: string
  children: ReactNode
  empty?: boolean
  emptyTitle?: string
  emptyDescription?: string
}

export function DataPanel({ label, children, empty, emptyTitle, emptyDescription }: DataPanelProps) {
  return (
    <section className="admin-data-panel">
      <span className="mono-label">{label}</span>
      {empty ? (
        <div className="avatar-empty-state">
          <span className="mono-label">EMPTY</span>
          <h3>{emptyTitle || 'Belum ada data.'}</h3>
          <p>{emptyDescription || 'Data akan muncul setelah tersedia.'}</p>
        </div>
      ) : (
        children
      )}
    </section>
  )
}
