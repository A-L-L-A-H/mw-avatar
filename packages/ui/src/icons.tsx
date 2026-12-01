import { AVATAR_BRAND_HEX } from './tokens'

export type AvatarMarkVariant = 'standard' | 'reversed' | 'mono-ink' | 'mono-white' | 'compact'

export interface AvatarMarkGlyphProps {
  className?: string
  size?: number
  variant?: AvatarMarkVariant
  idPrefix?: string
  label?: string
}

/**
 * Canonical AVATAR Two-Tone 22° Split-A Brand Emblem.
 * Upper half: Sang Saka Merah (#CE1126 / #E51932).
 * Lower half: Canonical Perak Kapur (#E6E2D8 / #ECE8DF).
 * Locked by the signature 22-degree crossbar.
 */
export function AvatarMarkGlyph({
  className,
  size = 34,
  variant = 'standard',
  idPrefix,
  label = 'AVATAR Split A mark',
}: AvatarMarkGlyphProps) {
  const isReversed = variant === 'reversed'
  const isMonoInk = variant === 'mono-ink'
  const isMonoWhite = variant === 'mono-white'
  const isCompact = variant === 'compact' || size <= 20

  const topFill = isMonoInk
    ? AVATAR_BRAND_HEX.obsidian
    : isMonoWhite
      ? AVATAR_BRAND_HEX.putih
      : isReversed
        ? AVATAR_BRAND_HEX.merahDark
        : AVATAR_BRAND_HEX.merah

  const bottomFill = isMonoInk
    ? AVATAR_BRAND_HEX.obsidian
    : isMonoWhite
      ? AVATAR_BRAND_HEX.putih
      : isReversed
        ? AVATAR_BRAND_HEX.perakBright
        : AVATAR_BRAND_HEX.perak

  const contour = isMonoInk
    ? AVATAR_BRAND_HEX.obsidian
    : isMonoWhite
      ? AVATAR_BRAND_HEX.putih
      : isReversed
        ? '#0D0E10'
        : AVATAR_BRAND_HEX.obsidian

  const routeBar = isMonoInk
    ? AVATAR_BRAND_HEX.paper
    : isMonoWhite
      ? AVATAR_BRAND_HEX.obsidian
      : isReversed
        ? AVATAR_BRAND_HEX.putih
        : AVATAR_BRAND_HEX.obsidian

  const tipAccent = isMonoInk
    ? AVATAR_BRAND_HEX.obsidian
    : isMonoWhite
      ? AVATAR_BRAND_HEX.putih
      : topFill

  const clipKey = idPrefix ? `av-${idPrefix}-${variant}` : `av-split-${variant}`

  return (
    <svg
      aria-label={label}
      role="img"
      className={className}
      width={size}
      height={size}
      viewBox="0 0 48 48"
      fill="none"
    >
      <defs>
        <clipPath id={`${clipKey}-top`}>
          <rect x="0" y="0" width="48" height="24" />
        </clipPath>
        <clipPath id={`${clipKey}-bot`}>
          <rect x="0" y="24" width="48" height="24" />
        </clipPath>
      </defs>

      <g clipPath={`url(#${clipKey}-top)`}>
        <path d="M7 41 23.3 6h8.1L15.1 41H7Z" fill={topFill} />
        <path d="M25.1 6H34l13 35h-9L25.1 6Z" fill={topFill} />
      </g>

      <g clipPath={`url(#${clipKey}-bot)`}>
        <path d="M7 41 23.3 6h8.1L15.1 41H7Z" fill={bottomFill} />
        <path d="M25.1 6H34l13 35h-9L25.1 6Z" fill={bottomFill} />
      </g>

      {!isCompact && !isMonoInk && !isMonoWhite ? (
        <>
          <path
            d="M7 41 23.3 6h8.1L15.1 41H7Z"
            stroke={contour}
            strokeWidth={isReversed ? '0.9' : '1.45'}
            strokeLinejoin="miter"
          />
          <path
            d="M25.1 6H34l13 35h-9L25.1 6Z"
            stroke={contour}
            strokeWidth={isReversed ? '0.9' : '1.45'}
            strokeLinejoin="miter"
          />
        </>
      ) : null}

      <path
        d={isCompact ? 'M14.5 26H37v8H11.5l3-8Z' : 'M16.1 26.8h20.4v6.8H12.9l3.2-6.8Z'}
        fill={routeBar}
      />
      <rect
        x={isCompact ? '33.2' : '33.5'}
        y={isCompact ? '26' : '26.8'}
        width={isCompact ? '5.2' : '4.4'}
        height={isCompact ? '8' : '6.8'}
        fill={tipAccent}
      />
    </svg>
  )
}

export interface AvatarGlyphProps {
  size?: number
  className?: string
  accent?: string
}

/** 22° / 68° editorial structural slash symbol */
export function SplitSlashGlyph({ size = 24, className, accent = 'var(--merah)' }: AvatarGlyphProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={className} aria-hidden="true">
      <path d="M8.5 20L14.2 4H17L11.3 20H8.5Z" fill={accent} />
      <rect x="4" y="11" width="16" height="1.5" fill="currentColor" opacity="0.35" />
    </svg>
  )
}

/** RADAR — 22°-cut network visibility & passive DNS/SNI probe emblem */
export function RadarPulseGlyph({ size = 24, className, accent = 'var(--merah)' }: AvatarGlyphProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={className} aria-hidden="true">
      <rect x="2.5" y="2.5" width="19" height="19" stroke="currentColor" strokeWidth="1.5" />
      <line x1="2.5" y1="12" x2="21.5" y2="12" stroke="currentColor" strokeWidth="1" opacity="0.35" />
      <line x1="12" y1="2.5" x2="12" y2="21.5" stroke="currentColor" strokeWidth="1" opacity="0.35" />
      <path d="M6 16.5L11.2 6.5H13.8L8.6 16.5H6Z" fill={accent} />
      <rect x="13" y="13.5" width="5.5" height="3" fill="currentColor" />
    </svg>
  )
}

/** E-ISP — 22°-cut portable billing ledger & QRIS execution emblem */
export function EispLedgerGlyph({ size = 24, className, accent = 'var(--merah)' }: AvatarGlyphProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={className} aria-hidden="true">
      <rect x="3" y="3" width="18" height="18" stroke="currentColor" strokeWidth="1.5" />
      <rect x="3" y="3" width="18" height="4.5" fill={accent} />
      <line x1="6" y1="11.5" x2="14" y2="11.5" stroke="currentColor" strokeWidth="1.5" />
      <line x1="6" y1="15.5" x2="11.5" y2="15.5" stroke="currentColor" strokeWidth="1.5" />
      <rect x="14.5" y="13.5" width="3.5" height="3.5" fill={accent} />
    </svg>
  )
}

/** CALO — 22°-cut public MoE multi-lane router switch emblem */
export function CaloSwitchGlyph({ size = 24, className, accent = 'var(--merah)' }: AvatarGlyphProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={className} aria-hidden="true">
      <path d="M3 12H9.5" stroke="currentColor" strokeWidth="1.6" />
      <path d="M9.5 12L14.5 6H21" stroke="currentColor" strokeWidth="1.5" />
      <path d="M9.5 12H21" stroke={accent} strokeWidth="2" />
      <path d="M9.5 12L14.5 18H21" stroke="currentColor" strokeWidth="1.5" />
      <rect x="18" y="4.5" width="3" height="3" fill="currentColor" />
      <rect x="18" y="10.5" width="3" height="3" fill={accent} />
      <rect x="18" y="16.5" width="3" height="3" fill="currentColor" />
    </svg>
  )
}

/** 06°S Editorial print registration datum crosshair */
export function DatumCrosshairGlyph({ size = 24, className, accent = 'var(--merah)' }: AvatarGlyphProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={className} aria-hidden="true">
      <line x1="12" y1="2" x2="12" y2="22" stroke="currentColor" strokeWidth="1.2" />
      <line x1="2" y1="12" x2="22" y2="12" stroke="currentColor" strokeWidth="1.2" />
      <rect x="8" y="8" width="8" height="8" stroke="currentColor" strokeWidth="1.4" />
      <rect x="10.5" y="10.5" width="3" height="3" fill={accent} />
    </svg>
  )
}

/** 22° Split-Shutter transition / workshop press seal emblem */
export function ShutterMarkGlyph({ size = 24, className, accent = 'var(--merah)' }: AvatarGlyphProps) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" className={className} aria-hidden="true">
      <path d="M3 5H21V11.2H3V5Z" fill={accent} />
      <path d="M3 12.8H21V19H3V12.8Z" fill="currentColor" opacity="0.22" />
      <path d="M8.8 19L13.2 5H15.8L11.4 19H8.8Z" fill="currentColor" />
    </svg>
  )
}
