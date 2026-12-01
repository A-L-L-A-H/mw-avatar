import Link from 'next/link'
import { AvatarMarkGlyph, type AvatarMarkVariant } from '@avatar/ui'

type LogoProps = {
  className?: string
  size?: number
  reversed?: boolean
  variant?: AvatarMarkVariant
  idPrefix?: string
}

type AvatarLogoProps = LogoProps & {
  href?: string
  subtitle?: string
  label?: string
}

/**
 * AVATAR Two-Tone Split-A Emblem.
 * Delegates directly to @avatar/ui AvatarMarkGlyph so Sang Saka Merah (#CE1126 / #E51932)
 * and canonical Perak Kapur (#E6E2D8 / #ECE8DF) stay unified across every surface.
 */
export function AvatarMark({
  className,
  size = 34,
  reversed = false,
  variant,
  idPrefix,
}: LogoProps) {
  const resolvedVariant: AvatarMarkVariant = variant ?? (reversed ? 'reversed' : 'standard')
  return (
    <AvatarMarkGlyph
      className={className}
      size={size}
      variant={resolvedVariant}
      idPrefix={idPrefix}
    />
  )
}

export function AvatarLogo({
  className = '',
  size = 32,
  reversed = false,
  variant,
  idPrefix,
  href = '/',
  subtitle,
  label = 'AVATAR home',
}: AvatarLogoProps) {
  return (
    <Link href={href} className={`brand-lockup ${className}`.trim()} aria-label={label}>
      <AvatarMark size={size} reversed={reversed} variant={variant} idPrefix={idPrefix} />
      <span className="brand-word">
        AVATAR<span className="brand-period">.</span>
        {subtitle ? <small>{subtitle}</small> : null}
      </span>
    </Link>
  )
}
