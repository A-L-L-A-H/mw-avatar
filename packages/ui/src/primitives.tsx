import type { ButtonHTMLAttributes, ReactNode } from 'react'

export type StatusTone = 'neutral' | 'ok' | 'warn' | 'alert' | 'accent' | 'info'
export type ButtonTone = 'primary' | 'dark' | 'merah' | 'ghost'

export function AvatarSectionKicker({
  left,
  right,
  className = '',
}: {
  left: string
  right?: string
  className?: string
}) {
  return (
    <div className={`section-kicker ${className}`.trim()}>
      <span>{left}</span>
      {right ? <span>{right}</span> : null}
    </div>
  )
}

export function AvatarStatusLabel({
  label,
  tone = 'neutral',
  className = '',
}: {
  label: string
  tone?: StatusTone
  className?: string
}) {
  return (
    <span className={`avatar-status-label avatar-status-${tone} ${className}`.trim()} data-tone={tone}>
      <span className="avatar-status-bar" aria-hidden="true" />
      <span>{label}</span>
    </span>
  )
}

export function AvatarMetricCell({
  label,
  value,
  note,
  tone,
}: {
  label: string
  value: string | number
  note?: string
  tone?: StatusTone
}) {
  return (
    <div className="avatar-metric-cell" data-tone={tone ?? 'neutral'}>
      <span className="avatar-metric-label">{label}</span>
      <strong className="avatar-metric-value">{value}</strong>
      {note ? <span className="avatar-metric-note">{note}</span> : null}
    </div>
  )
}

export function AvatarEmptyState({
  kicker,
  title,
  description,
  action,
}: {
  kicker: string
  title: string
  description: string
  action?: ReactNode
}) {
  return (
    <div className="avatar-empty-state">
      <span className="mono-label">{kicker}</span>
      <h3>{title}</h3>
      <p>{description}</p>
      {action ? <div className="avatar-empty-action">{action}</div> : null}
    </div>
  )
}

export function AvatarSpecimenPlate({
  serial,
  meta,
  footerLeft,
  footerRight,
  className = '',
  children,
}: {
  serial: string
  meta?: string
  footerLeft?: string
  footerRight?: string
  className?: string
  children: ReactNode
}) {
  return (
    <div className={`avatar-specimen-plate ${className}`.trim()}>
      <div className="avatar-specimen-head">
        <span>{serial}</span>
        {meta ? <span>{meta}</span> : null}
      </div>
      <div className="avatar-specimen-body">{children}</div>
      {footerLeft || footerRight ? (
        <div className="avatar-specimen-foot">
          <span>{footerLeft ?? ''}</span>
          <span>{footerRight ?? ''}</span>
        </div>
      ) : null}
    </div>
  )
}

export function AvatarInstrumentBay({
  kicker,
  status,
  tone = 'ok',
  className = '',
  children,
}: {
  kicker: string
  status?: string
  tone?: StatusTone
  className?: string
  children: ReactNode
}) {
  return (
    <section className={`avatar-instrument-bay ${className}`.trim()}>
      <header className="avatar-instrument-head">
        <span className="avatar-instrument-kicker">{kicker}</span>
        {status ? <AvatarStatusLabel label={status} tone={tone} /> : null}
      </header>
      <div className="avatar-instrument-body">{children}</div>
    </section>
  )
}

export function AvatarNotice({
  tone = 'neutral',
  title,
  children,
  className = '',
}: {
  tone?: StatusTone
  title: string
  children: ReactNode
  className?: string
}) {
  const role = tone === 'alert' || tone === 'warn' ? 'alert' : 'status'
  return (
    <div className={`avatar-notice avatar-notice-${tone} ${className}`.trim()} role={role} data-tone={tone}>
      <div className="avatar-notice-head">
        <AvatarStatusLabel label={title} tone={tone} />
      </div>
      <div className="avatar-notice-body">{children}</div>
    </div>
  )
}

export function AvatarDivider({ label }: { label?: string }) {
  return (
    <div className="avatar-divider" role="separator" aria-label={label}>
      <span className="avatar-divider-line" aria-hidden="true" />
      {label ? <span className="avatar-divider-label">{label}</span> : null}
      <span className="avatar-divider-line" aria-hidden="true" />
    </div>
  )
}

export interface AvatarButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  tone?: ButtonTone
  loading?: boolean
  loadingLabel?: string
}

export function AvatarButton({
  tone = 'dark',
  loading = false,
  loadingLabel,
  disabled,
  className = '',
  children,
  type = 'button',
  ...rest
}: AvatarButtonProps) {
  const toneClass =
    tone === 'merah'
      ? 'button-merah'
      : tone === 'ghost'
        ? 'button-ghost'
        : tone === 'primary'
          ? 'button-merah'
          : 'button-dark'

  return (
    <button
      type={type}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      className={`button ${toneClass} ${loading ? 'is-loading' : ''} ${className}`.trim()}
      {...rest}
    >
      {loading ? (
        <>
          <span className="avatar-btn-spinner" aria-hidden="true" />
          <span>{loadingLabel ?? children}</span>
        </>
      ) : (
        children
      )}
    </button>
  )
}
