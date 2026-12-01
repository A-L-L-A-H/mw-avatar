'use client'

import { useState } from 'react'
import { motion } from 'motion/react'
import { Check, Copy, Play } from 'lucide-react'
import {
  AVATAR_TOKENS,
  AvatarButton,
  AvatarDivider,
  AvatarEmptyState,
  AvatarInstrumentBay,
  AvatarMarkGlyph,
  AvatarMetricCell,
  AvatarNotice,
  AvatarSectionKicker,
  AvatarSpecimenPlate,
  AvatarStatusLabel,
  CaloSwitchGlyph,
  DatumCrosshairGlyph,
  EispLedgerGlyph,
  RadarPulseGlyph,
  ShutterMarkGlyph,
  SplitSlashGlyph,
  type AvatarThemeMode,
} from '@avatar/ui'
import type { Locale } from '@/lib/i18n'

type DemoState = 'default' | 'loading' | 'disabled' | 'ok' | 'warn' | 'alert' | 'empty'

const SWATCH_SPEC = [
  { key: 'merah', name: 'Sang Saka Merah', roleId: 'Aksen sinyal & penanda aksi', roleEn: 'Primary signal & action mark', contrastLight: '5.5:1', contrastDark: '4.6:1' },
  { key: 'perak', name: 'Perak Kapur', roleId: 'Paruh bawah emblem & highlight kertas', roleEn: 'Lower emblem half & chalk highlight', contrastLight: '1.2:1 (surface)', contrastDark: '14.9:1 (ink)' },
  { key: 'paper', name: 'Archival Paper / Obsidian', roleId: 'Kanvas utama (tanpa glare #000)', roleEn: 'Primary canvas (zero #000 halation)', contrastLight: '1.0:1 (base)', contrastDark: '1.0:1 (base)' },
  { key: 'surface', name: 'Bench Surface', roleId: 'Panel kartu, tabel & area sekunder', roleEn: 'Card plate, table & secondary bay', contrastLight: '1.1:1 (step)', contrastDark: '1.2:1 (step)' },
  { key: 'ink', name: 'Obsidian Ink', roleId: 'Tipografi utama & garis struktural', roleEn: 'Primary typography & structural rule', contrastLight: '17.8:1 AAA', contrastDark: '17.6:1 AAA' },
  { key: 'muted', name: 'Muted Graphite', roleId: 'Paragraf tubuh & keterangan teknis', roleEn: 'Body prose & technical caption', contrastLight: '8.2:1 AAA', contrastDark: '11.9:1 AAA' },
  { key: 'statusOk', name: 'Status OK', roleId: 'Jalur sehat & lunas terverifikasi', roleEn: 'Healthy link & settled ledger', contrastLight: '7.0:1 AAA', contrastDark: '11.2:1 AAA' },
  { key: 'statusWarn', name: 'Status Warn', roleId: 'Batas kuota & peringatan operasional', roleEn: 'Quota ceiling & operational notice', contrastLight: '5.4:1 AA', contrastDark: '10.8:1 AAA' },
  { key: 'statusAlert', name: 'Status Alert', roleId: 'Gangguan keras & batas privasi', roleEn: 'Hard fault & privacy boundary', contrastLight: '5.5:1 AA', contrastDark: '6.1:1 AA' },
] as const

const GLYPH_SPEC = [
  { id: 'split', name: 'SplitSlashGlyph', spec: '68° / 22° Editorial Slash', descId: 'Pemisah struktural & penanda garis merah', descEn: 'Structural divider & crimson index cut', Icon: SplitSlashGlyph },
  { id: 'radar', name: 'RadarPulseGlyph', spec: 'FILE 001 · Telemetry Grid', descId: 'Simbol probe pasif DNS/SNI/DHCP RADAR', descEn: 'RADAR passive DNS/SNI/DHCP probe symbol', Icon: RadarPulseGlyph },
  { id: 'eisp', name: 'EispLedgerGlyph', spec: 'FILE 002 · Portable Ledger', descId: 'Simbol buku tagihan & QRIS E-ISP', descEn: 'E-ISP portable billing & QRIS ledger mark', Icon: EispLedgerGlyph },
  { id: 'calo', name: 'CaloSwitchGlyph', spec: 'FILE 003 · MoE Router', descId: 'Simbol switchboard multi-jalur CALO MoE', descEn: 'CALO multi-lane MoE switchboard symbol', Icon: CaloSwitchGlyph },
  { id: 'datum', name: 'DatumCrosshairGlyph', spec: '06°S · Print Registration', descId: 'Penanda registrasi pelat cetak & koordinat', descEn: 'Print plate registration & coordinate datum', Icon: DatumCrosshairGlyph },
  { id: 'shutter', name: 'ShutterMarkGlyph', spec: '420ms · 22° Split Shutter', descId: 'Emblem transisi rana cetak AVATAR', descEn: 'AVATAR 22-degree shutter wipe emblem', Icon: ShutterMarkGlyph },
] as const

export function IdentitySpecimen({ locale }: { locale: Locale }) {
  const isId = locale === 'id'
  const [tokenMode, setTokenMode] = useState<AvatarThemeMode>('light')
  const [copiedKey, setCopiedKey] = useState<string | null>(null)
  const [demoState, setDemoState] = useState<DemoState>('default')
  const [motionPulse, setMotionPulse] = useState(0)

  const semanticMap = AVATAR_TOKENS.semantic[tokenMode]

  async function handleCopyHex(key: string, hex: string) {
    try {
      await navigator.clipboard.writeText(hex)
      setCopiedKey(key)
      window.setTimeout(() => setCopiedKey((prev) => (prev === key ? null : prev)), 1600)
    } catch {
      setCopiedKey(key)
    }
  }

  return (
    <div className="identity-specimen-root">
      {/* 01 · LOGO MATRIX & LEGIBILITY BENCH */}
      <section className="section-pad identity-specimen-section" id="logo-matrix">
        <AvatarSectionKicker
          left={isId ? '01 · MATRIKS LOGO SPLIT-A 22°' : '01 · 22° SPLIT-A LOGO MATRIX'}
          right="CANONICAL PERAK #E6E2D8 · MERAH #CE1126"
        />
        <div className="identity-section-head">
          <h2>{isId ? 'Sistem Emblem SPLIT\u2011A & Uji Ukuran Minimum' : 'SPLIT\u2011A Emblem System & Minimum Size Bench'}</h2>
          <p>
            {isId
              ? 'Paruh atas Sang Saka Merah dan paruh bawah Perak Kapur (#E6E2D8) dikunci palang miring 22°. Seluruh varian dirender dari satu sumber tunggal @avatar/ui.'
              : 'Upper Sang Saka Merah and lower Perak Kapur (#E6E2D8) locked by the 22° crossbar. Every variant renders from a single @avatar/ui source of truth.'}
          </p>
        </div>

        <div className="specimen-logo-grid">
          <div className="specimen-logo-tile tile-light">
            <span className="mono-label">STANDARD · ARCHIVAL PAPER</span>
            <div className="specimen-logo-stage">
              <AvatarMarkGlyph size={64} variant="standard" idPrefix="spec-std" />
            </div>
            <span className="specimen-logo-meta">#CE1126 / #E6E2D8 / #111214</span>
          </div>

          <div className="specimen-logo-tile tile-dark">
            <span className="mono-label">REVERSED · OBSIDIAN CHASSIS</span>
            <div className="specimen-logo-stage">
              <AvatarMarkGlyph size={64} variant="reversed" idPrefix="spec-rev" />
            </div>
            <span className="specimen-logo-meta">#E51932 / #ECE8DF / #FFFFFF</span>
          </div>

          <div className="specimen-logo-tile tile-light">
            <span className="mono-label">MONO-INK · RISO / STAMP</span>
            <div className="specimen-logo-stage">
              <AvatarMarkGlyph size={64} variant="mono-ink" idPrefix="spec-mink" />
            </div>
            <span className="specimen-logo-meta">1-COLOR #111214 KNOCKOUT</span>
          </div>

          <div className="specimen-logo-tile tile-merah">
            <span className="mono-label">MONO-WHITE · CRIMSON SEAL</span>
            <div className="specimen-logo-stage">
              <AvatarMarkGlyph size={64} variant="mono-white" idPrefix="spec-mwht" />
            </div>
            <span className="specimen-logo-meta">1-COLOR #FFFFFF ON MERAH</span>
          </div>
        </div>

        <div className="specimen-scale-dual">
          <div className="specimen-scale-strip strip-light">
            <span className="mono-label">{isId ? 'TANGGA OPTIK · KERTAS TERANG (64PX → 16PX)' : 'OPTICAL LADDER · ARCHIVAL LIGHT (64PX → 16PX)'}</span>
            <div className="specimen-scale-row">
              {[64, 48, 32, 24, 16].map((px) => (
                <div className="specimen-scale-cell" key={`l-${px}`}>
                  <AvatarMarkGlyph
                    size={px}
                    variant={px <= 20 ? 'compact' : 'standard'}
                    idPrefix={`scale-l-${px}`}
                  />
                  <span>{px}px{px <= 20 ? ' · compact' : ''}</span>
                </div>
              ))}
            </div>
          </div>
          <div className="specimen-scale-strip strip-dark">
            <span className="mono-label">{isId ? 'TANGGA OPTIK · CHASSIS OBSIDIAN (64PX → 16PX)' : 'OPTICAL LADDER · OBSIDIAN DARK (64PX → 16PX)'}</span>
            <div className="specimen-scale-row">
              {[64, 48, 32, 24, 16].map((px) => (
                <div className="specimen-scale-cell" key={`d-${px}`}>
                  <AvatarMarkGlyph
                    size={px}
                    variant="reversed"
                    idPrefix={`scale-d-${px}`}
                  />
                  <span>{px}px · rev</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>

      {/* 02 · 5-LAYER COLOR SYSTEM & CONTRAST LEDGER */}
      <section className="section-pad identity-specimen-section identity-surface-alt" id="color-system">
        <AvatarSectionKicker
          left={isId ? '02 · SISTEM WARNA 5-LAPIS & KONTRAST WCAG/APCA' : '02 · 5-LAYER COLOR SYSTEM & WCAG/APCA LEDGER'}
          right="W3C DTCG 2025.10 · tokens.json"
        />
        <div className="identity-section-head identity-head-row">
          <div>
            <h2>{isId ? 'Spektrum Semantik Terkalibrasi Light & Dark' : 'Calibrated Light & Dark Semantic Spectrum'}</h2>
            <p>
              {isId
                ? 'Setiap token warna diuji otomatis melalui unit test kontras WCAG AA/AAA sebelum dikompilasi ke CSS Custom Properties.'
                : 'Every color token is unit-tested against WCAG AA/AAA contrast ratios before compilation into CSS Custom Properties.'}
            </p>
          </div>
          <div className="specimen-mode-tabs" role="tablist" aria-label="Token theme mode">
            <button
              type="button"
              role="tab"
              aria-selected={tokenMode === 'light'}
              className={`specimen-tab ${tokenMode === 'light' ? 'is-active' : ''}`}
              onClick={() => setTokenMode('light')}
            >
              LIGHT · ARCHIVAL
            </button>
            <button
              type="button"
              role="tab"
              aria-selected={tokenMode === 'dark'}
              className={`specimen-tab ${tokenMode === 'dark' ? 'is-active' : ''}`}
              onClick={() => setTokenMode('dark')}
            >
              DARK · OBSIDIAN
            </button>
          </div>
        </div>

        <div className="specimen-swatch-grid">
          {SWATCH_SPEC.map((item) => {
            const hex = semanticMap[item.key]
            const isCopied = copiedKey === item.key
            const ratio = tokenMode === 'light' ? item.contrastLight : item.contrastDark
            return (
              <button
                key={item.key}
                type="button"
                className="specimen-swatch-card"
                onClick={() => handleCopyHex(item.key, hex)}
              >
                <span className="specimen-swatch-chip" style={{ backgroundColor: hex }} aria-hidden="true" />
                <span className="specimen-swatch-body">
                  <span className="specimen-swatch-top">
                    <strong>{item.name}</strong>
                    <span className="specimen-swatch-copy">
                      {isCopied ? <Check size={13} /> : <Copy size={13} />}
                      {hex}
                    </span>
                  </span>
                  <span className="specimen-swatch-role">{isId ? item.roleId : item.roleEn}</span>
                  <span className="specimen-swatch-meta">
                    <span>--{item.key.replace(/([A-Z])/g, '-$1').toLowerCase()}</span>
                    <span>{ratio}</span>
                  </span>
                </span>
              </button>
            )
          })}
        </div>
      </section>

      {/* 03 · TYPOGRAPHY & TABULAR NUMERALS */}
      <section className="section-pad identity-specimen-section" id="typography-system">
        <AvatarSectionKicker
          left={isId ? '03 · HIERARKI TIPOGRAFI & NUMERIK TABULAR' : '03 · TYPOGRAPHY HIERARCHY & TABULAR NUMERALS'}
          right="BARLOW CONDENSED · IBM PLEX SANS · IBM PLEX MONO"
        />
        <div className="specimen-type-stack">
          <div className="specimen-type-row">
            <div className="specimen-type-meta">
              <span>DISPLAY · BARLOW CONDENSED 900</span>
              <span>clamp(54px, 7.6vw, 112px) / 0.92 · balance</span>
            </div>
            <p className="specimen-type-display">AGAK NAKAL, KERJA KELAR<span className="merah-dot">.</span></p>
          </div>

          <div className="specimen-type-row">
            <div className="specimen-type-meta">
              <span>EDITORIAL BODY · IBM PLEX SANS 400</span>
              <span>16px / 1.62 · max-width 64ch</span>
            </div>
            <p className="specimen-type-body">
              {isId
                ? 'Setiap antarmuka AVATAR dirancang layaknya lembaran cetak teknik yang menyatu dengan meja instrumen telemetri. Tegas tanpa sudut tumpul, jujur tanpa kabut pemasaran.'
                : 'Every AVATAR interface is engineered like a technical print specimen fused with a live telemetry bench. Crisp rectilinear hardware without rounded soft-SaaS fog.'}
            </p>
          </div>

          <div className="specimen-type-row">
            <div className="specimen-type-meta">
              <span>TELEMETRY MONO · IBM PLEX MONO 600</span>
              <span>tabular-nums · tracking +0.06em</span>
            </div>
            <p className="specimen-type-mono">
              06°S · 106.8456°E · LATENCY 11.42ms · 00:14:28 WIB · RPM 06/06 · IDR 175.000
            </p>
          </div>
        </div>
      </section>

      {/* 04 · BESPOKE 22° TECHNICAL ICONOGRAPHY */}
      <section className="section-pad identity-specimen-section identity-surface-alt" id="iconography">
        <AvatarSectionKicker
          left={isId ? '04 · IKONOGRAFI TEKNIS POTONGAN 22°' : '04 · BESPOKE 22° TECHNICAL ICONOGRAPHY'}
          right="24×24 GRID · 1.5PX STROKE · 0PX RADIUS"
        />
        <div className="identity-section-head">
          <h2>{isId ? 'Simbol Produk & Datum Asli AVATAR' : 'Original AVATAR Product & Datum Symbols'}</h2>
          <p>
            {isId
              ? 'Chrome antarmuka universal tetap memakai Lucide untuk keterbacaan instan, sementara simbol produk, datum 06°S, dan penanda arsitektur digambar khusus dengan geometri Split-A 22°.'
              : 'Universal UI chrome remains on Lucide for instant legibility, while product marks, 06°S registration datums, and architectural symbols are crafted on AVATAR’s 22° Split-A grid.'}
          </p>
        </div>

        <div className="specimen-glyph-grid">
          {GLYPH_SPEC.map(({ id, name, spec, descId, descEn, Icon }) => (
            <div className="specimen-glyph-card" key={id}>
              <div className="specimen-glyph-preview">
                <Icon size={36} />
                <Icon size={20} />
              </div>
              <div className="specimen-glyph-info">
                <strong>{name}</strong>
                <span className="specimen-glyph-spec">{spec}</span>
                <p>{isId ? descId : descEn}</p>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* 05 · LIVE @avatar/ui COMPONENT STATE BENCH */}
      <section className="section-pad identity-specimen-section" id="component-bench">
        <AvatarSectionKicker
          left={isId ? '05 · MEJA UJI KOMPONEN @avatar/ui' : '05 · LIVE @avatar/ui COMPONENT STATE BENCH'}
          right="ZERO PILLS · 44PX TOUCH · ALL STATES"
        />
        <div className="identity-section-head identity-head-row">
          <div>
            <h2>{isId ? 'Uji Status Komponen Secara Langsung' : 'Interactive Component State Verification'}</h2>
            <p>
              {isId
                ? 'Ganti status di kanan untuk menguji perilaku Default, Loading, Disabled, OK, Warn, Alert, dan Empty State pada primitif @avatar/ui.'
                : 'Switch states to inspect Default, Loading, Disabled, OK, Warn, Alert, and Empty states across live @avatar/ui primitives.'}
            </p>
          </div>
          <div className="specimen-state-bar" role="group" aria-label="Component demo state">
            {(['default', 'loading', 'disabled', 'ok', 'warn', 'alert', 'empty'] as const).map((st) => (
              <button
                key={st}
                type="button"
                className={`specimen-tab ${demoState === st ? 'is-active' : ''}`}
                onClick={() => setDemoState(st)}
              >
                {st.toUpperCase()}
              </button>
            ))}
          </div>
        </div>

        <div className="specimen-bench-grid">
          <AvatarSpecimenPlate
            serial="PLATE 01 · TACTILE CONTROLS"
            meta={`STATE: ${demoState.toUpperCase()}`}
            footerLeft="RADIUS 0PX · DETENT 4PX"
            footerRight="MIN-HEIGHT 44PX"
          >
            <div className="specimen-button-row">
              <AvatarButton
                tone="merah"
                loading={demoState === 'loading'}
                loadingLabel={isId ? 'MEMPROSES...' : 'PROCESSING...'}
                disabled={demoState === 'disabled'}
              >
                {isId ? 'Aksi Utama Merah' : 'Primary Merah Action'}
              </AvatarButton>
              <AvatarButton
                tone="dark"
                loading={demoState === 'loading'}
                loadingLabel={isId ? 'SINKRON...' : 'SYNCING...'}
                disabled={demoState === 'disabled'}
              >
                {isId ? 'Aksi Obsidian' : 'Obsidian Action'}
              </AvatarButton>
              <AvatarButton tone="ghost" disabled={demoState === 'disabled'}>
                {isId ? 'Sekunder Ghost' : 'Secondary Ghost'}
              </AvatarButton>
            </div>

            <AvatarDivider label="STATUS SIGNALS · PAIRED BAR + LABEL" />

            <div className="specimen-status-row">
              <AvatarStatusLabel label="RADAR · ACTIVE" tone="ok" />
              <AvatarStatusLabel label="QUOTA · 82%" tone="warn" />
              <AvatarStatusLabel label="PRIVACY · LOCKED" tone="alert" />
              <AvatarStatusLabel label="CALO · MoE PUBLIC" tone="accent" />
              <AvatarStatusLabel label="LEDGER · SYNCED" tone="info" />
            </div>

            {demoState === 'empty' ? (
              <AvatarEmptyState
                kicker="BENCH · EMPTY STATE"
                title={isId ? 'Belum ada perangkat terhubung' : 'No routers connected yet'}
                description={
                  isId
                    ? 'Colokkan MikroTik atau jalankan mode simulasi RADAR untuk melihat pembacaan telemetri secara langsung.'
                    : 'Connect a MikroTik router or launch RADAR simulation mode to inspect live telemetry readings.'
                }
                action={
                  <AvatarButton tone="dark" onClick={() => setDemoState('default')}>
                    {isId ? 'Muat Contoh Data' : 'Load Sample Telemetry'}
                  </AvatarButton>
                }
              />
            ) : (
              <AvatarNotice
                tone={demoState === 'alert' ? 'alert' : demoState === 'warn' ? 'warn' : demoState === 'ok' ? 'ok' : 'info'}
                title={
                  demoState === 'alert'
                    ? 'ALERT · BOUNDARY GUARD'
                    : demoState === 'warn'
                      ? 'WARN · RATE LIMIT 80%'
                      : demoState === 'ok'
                        ? 'OK · VERIFIED SETTLEMENT'
                        : 'INFO · BENCH READY'
                }
              >
                <p>
                  {demoState === 'alert'
                    ? (isId ? 'Inspeksi payload HTTPS/chat ditolak keras oleh arsitektur RADAR.' : 'HTTPS/chat payload inspection is hard-blocked by RADAR architecture.')
                    : demoState === 'warn'
                      ? (isId ? 'Kunci tamu CALO mendekati batas adil 6 RPM / 30 permintaan harian.' : 'CALO guest key is approaching the fair 6 RPM / 30 daily quota.')
                      : demoState === 'ok'
                        ? (isId ? 'Tagihan QRIS lunas — jalur pelanggan PPPoE dibuka otomatis.' : 'QRIS invoice settled — subscriber PPPoE line restored automatically.')
                        : (isId ? 'Seluruh 5 lapisan token DTCG terverifikasi dengan 0 drift.' : 'All 5 W3C DTCG token layers verified with zero drift.')}
                </p>
              </AvatarNotice>
            )}
          </AvatarSpecimenPlate>

          <AvatarInstrumentBay
            kicker="INSTRUMENT BAY · OBSIDIAN CHASSIS"
            status={demoState === 'alert' ? 'FAULT SIMULATION' : demoState === 'warn' ? 'ELEVATED LOAD' : 'NOMINAL · 06°S'}
            tone={demoState === 'alert' ? 'alert' : demoState === 'warn' ? 'warn' : 'ok'}
          >
            <div className="specimen-metrics-grid">
              <AvatarMetricCell label="CONTRAST · INK" value="17.8:1" note="WCAG AAA PASS" />
              <AvatarMetricCell label="SPLIT ANGLE" value="22°" note="CROSSBAR LOCK" />
              <AvatarMetricCell label="BORDER RADIUS" value="0px" note="ZERO PILL RULE" />
              <AvatarMetricCell label="MOTION SNAP" value="160ms" note="MECHANICAL DETENT" />
            </div>
            <div className="specimen-motion-bench">
              <div className="specimen-motion-head">
                <span className="mono-label">MOTION CADENCE · CUBIC-BEZIER(0.16, 1, 0.3, 1)</span>
                <AvatarButton tone="merah" onClick={() => setMotionPulse((p) => p + 1)}>
                  <Play size={14} />
                  {isId ? 'Picu Rana 22°' : 'Trigger 22° Shutter'}
                </AvatarButton>
              </div>
              <div className="specimen-motion-tracks">
                {[
                  { label: 'SNAP · 160ms', duration: 0.16 },
                  { label: 'PRESS · 240ms', duration: 0.24 },
                  { label: 'SHUTTER · 420ms', duration: 0.42 },
                ].map((track) => (
                  <div className="specimen-motion-row" key={track.label}>
                    <span>{track.label}</span>
                    <div className="specimen-motion-rail">
                      <motion.div
                        key={`${track.label}-${motionPulse}`}
                        className="specimen-motion-bar"
                        initial={{ scaleX: 0.08 }}
                        animate={{ scaleX: 1 }}
                        transition={{ duration: track.duration, ease: [0.16, 1, 0.3, 1] }}
                      />
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </AvatarInstrumentBay>
        </div>
      </section>
    </div>
  )
}
