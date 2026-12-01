import type { ReactNode } from 'react'
import { AvatarMarkGlyph } from '@avatar/ui'

export interface AdminShellProps {
  title: string
  kicker?: string
  meta?: string
  actions?: ReactNode
  children: ReactNode
}

export function AdminShell({ title, kicker, meta, actions, children }: AdminShellProps) {
  return (
    <div className="admin-shell">
      <header className="admin-shell-header">
        <AvatarMarkGlyph size={32} variant="standard" />
        <div className="admin-shell-brand">
          <strong>{title}</strong>
          {kicker ? <span>{kicker}</span> : null}
        </div>
        <div className="admin-shell-actions">{actions}</div>
        {meta ? <span className="admin-shell-meta">{meta}</span> : null}
      </header>
      <div className="admin-shell-body">{children}</div>
    </div>
  )
}
