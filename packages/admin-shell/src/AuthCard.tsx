import type { ReactNode } from 'react'
import { AvatarButton, AvatarSectionKicker } from '@avatar/ui'

export interface AuthCardProps {
  kicker: string
  title: string
  description?: string
  children: ReactNode
  actionLabel: string
  onAction: () => void
  busy?: boolean
  error?: string | null
}

export function AuthCard({
  kicker,
  title,
  description,
  children,
  actionLabel,
  onAction,
  busy,
  error,
}: AuthCardProps) {
  return (
    <div className="avatar-specimen-plate">
      <div className="avatar-specimen-head">
        <span>{kicker}</span>
        <span>ACCESS</span>
      </div>
      <div className="avatar-specimen-body">
        <AvatarSectionKicker left={kicker} right="AVATAR · ACCESS GATE" />
        <h2 style={{ font: '900 42px/1 var(--font-barlow)', margin: 0 }}>{title}</h2>
        {description ? <p className="muted">{description}</p> : null}
        {children}
        {error ? <div className="error">{error}</div> : null}
        <div className="actions">
          <AvatarButton tone="merah" loading={busy} onClick={onAction}>
            {actionLabel}
          </AvatarButton>
        </div>
      </div>
      <div className="avatar-specimen-foot">
        <span>PBKDF2</span>
        <span>HMAC SESSION</span>
      </div>
    </div>
  )
}
