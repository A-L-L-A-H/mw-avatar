import { AvatarEmptyState, AvatarStatusLabel } from '@avatar/ui'

export interface RouterRow {
  id: string
  name: string
  host: string
  protocol: string
  port: number
  enabled: boolean
  lastCheckOK: boolean
}

export function RouterHealthPanel({ routers }: { routers: RouterRow[] }) {
  if (!routers.length) {
    return (
      <AvatarEmptyState
        kicker="EMPTY"
        title="Belum ada router."
        description="Isi router saat onboarding atau tambahkan melalui API daemon."
      />
    )
  }

  return (
    <div>
      {routers.map((r) => (
        <div
          key={r.id}
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            gap: 12,
            padding: '10px 0',
            borderBottom: '1px solid var(--line-on-dark)',
          }}
        >
          <div>
            <b>{r.name}</b>
            <div className="muted">
              {r.host} · {r.protocol}:{r.port}
            </div>
          </div>
          <AvatarStatusLabel
            label={r.enabled ? (r.lastCheckOK ? 'SEHAT' : 'GAGAL') : 'NONAKTIF'}
            tone={r.enabled && r.lastCheckOK ? 'ok' : 'alert'}
          />
        </div>
      ))}
    </div>
  )
}
