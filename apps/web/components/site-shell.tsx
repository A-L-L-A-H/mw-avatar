'use client'

import Link from 'next/link'
import { usePathname, useRouter, useSearchParams } from 'next/navigation'
import { useEffect, useMemo, useRef, useState } from 'react'
import { ArrowUpRight, Check, Copy, Mail, Menu, Moon, Search, ShieldCheck, Sun, X } from 'lucide-react'
import { AvatarLogo } from '@/components/brand/avatar-logo'
import { AvatarSplitSpinner } from '@/components/brand/avatar-motion'
import { localizedPath, messages, type Locale } from '@/lib/i18n'
import {
  buildMailtoBrief,
  filterQuickRoutes,
  resolveContactTopic,
  type QuickJumpRoute,
} from '@/lib/workshop-utils'
import {
  computeInquiryLookupHash,
  INQUIRY_CATEGORIES,
  INQUIRY_CATEGORY_LABELS,
  type InquiryCategory,
  type InquiryPublicStatus,
  type ValidatedPublicInquiry,
} from '@avatar/db'
import { getOperationsProvider } from '@/lib/repositories/provider'

type LocaleProps = { locale: Locale }

export function SiteHeader() {
  const pathname = usePathname()
  const router = useRouter()
  const locale: Locale = pathname?.split('/')[1] === 'id' ? 'id' : 'en'
  const t = messages[locale]
  const [open, setOpen] = useState(false)
  const [paletteOpen, setPaletteOpen] = useState(false)
  const [paletteQuery, setPaletteQuery] = useState('')
  const [activeIndex, setActiveIndex] = useState(0)
  const paletteInputRef = useRef<HTMLInputElement | null>(null)

  useEffect(() => {
    document.documentElement.lang = locale
  }, [locale])

  useEffect(() => {
    function openFromTrigger() {
      setPaletteQuery('')
      setActiveIndex(0)
      setPaletteOpen(true)
    }
    window.addEventListener('avatar:open-palette', openFromTrigger)
    return () => window.removeEventListener('avatar:open-palette', openFromTrigger)
  }, [])

  useEffect(() => {
    if (paletteOpen) {
      window.setTimeout(() => paletteInputRef.current?.focus(), 10)
    } else {
      setPaletteQuery('')
      setActiveIndex(0)
    }
  }, [paletteOpen])

  const otherLocale: Locale = locale === 'en' ? 'id' : 'en'
  const localPath = (pathname ?? '/en').replace(/^\/(en|id)/, '')
  const navSlugs = ['products', 'services', 'workshop', 'about'] as const
  function rememberLocale(next: Locale) {
    document.cookie = `avatar_locale=${next}; path=/; max-age=31536000; SameSite=Lax`
  }

  const quickRoutes = useMemo<QuickJumpRoute[]>(
    () => [
      { code: '00', label: locale === 'id' ? 'Beranda' : 'Home', href: localizedPath(locale), group: 'CORE', keywords: ['home', 'beranda', 'start'] },
      { code: '01', label: 'RADAR — Live Workbench', href: localizedPath(locale, 'products/radar'), group: 'PRODUCT', keywords: ['mikrotik', 'router', 'dns', 'syslog', 'go'] },
      { code: '02', label: locale === 'id' ? 'E-ISP — Billing ISP Portabel' : 'E-ISP — Portable ISP Billing', href: localizedPath(locale, 'products/e-isp'), group: 'PRODUCT', keywords: ['qris', 'pppoe', 'hotspot', 'isolir', 'billing'] },
      { code: '03', label: locale === 'id' ? 'CALO — Layanan Model AI Publik MoE' : 'CALO — Public MoE AI Service', href: localizedPath(locale, 'products/calo'), group: 'PRODUCT', keywords: ['ai', 'moe', 'calo-kilat', 'dukun-kode', 'penipu-halu', 'openai'] },
      { code: '04', label: locale === 'id' ? 'Layanan (CONNECT / HOST / BUILD / RUN)' : 'Services (CONNECT / HOST / BUILD / RUN)', href: localizedPath(locale, 'services'), group: 'SERVICES', keywords: ['connect', 'host', 'build', 'run', 'jaringan', 'server'] },
      { code: '05', label: locale === 'id' ? 'Lokakarya & Catatan Lapangan' : 'Workshop & Field Notes', href: localizedPath(locale, 'workshop'), group: 'WORKSHOP', keywords: ['notes', 'catatan', 'bench', 'oprek'] },
      { code: '06', label: locale === 'id' ? 'Tentang — Narasi, Onboarding & Paket PNG' : 'About — Story, Onboarding & PNG Pack', href: localizedPath(locale, 'about'), group: 'HANDBOOK', keywords: ['about', 'tentang', 'narasi', 'story', 'docs'] },
      { code: '6A', label: locale === 'id' ? 'Onboarding User & Admin (Checklist)' : 'User & Admin Onboarding (Checklist)', href: localizedPath(locale, 'about#user-onboarding'), group: 'HANDBOOK', keywords: ['onboarding', 'checklist', 'user', 'admin', 'setup'] },
      { code: '6B', label: locale === 'id' ? 'Brand Kit & Paket Aset PNG' : 'Brand Kit & PNG Asset Pack', href: localizedPath(locale, 'about#asset-pack'), group: 'HANDBOOK', keywords: ['png', 'logo', 'brand', 'risograph', 'download', 'aset'] },
      { code: '07', label: locale === 'id' ? 'Kontak / Spill Masalah' : 'Contact / Spill the Mess', href: localizedPath(locale, 'contact'), group: 'CONTACT', keywords: ['contact', 'kontak', 'brief', 'inquiry', 'email'] },
      { code: 'AD', label: locale === 'id' ? 'Admin — Konsol Operasi (RBAC)' : 'Admin — Operations Console (RBAC)', href: localizedPath(locale, 'admin'), group: 'OPERATIONS', keywords: ['admin', 'rbac', 'inquiries', 'projects'] },
      { code: '99', label: locale === 'id' ? 'Studi Identitas Split-A (Hidden)' : 'Split-A Identity Studies (Hidden)', href: localizedPath(locale, 'brand-studies'), group: 'ARCHIVE', keywords: ['split-a', 'studies', 'hidden', 'identity'] },
    ],
    [locale],
  )

  const filteredQuickRoutes = useMemo(
    () => filterQuickRoutes(quickRoutes, paletteQuery),
    [quickRoutes, paletteQuery],
  )

  useEffect(() => {
    setActiveIndex(0)
  }, [paletteQuery])

  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      const target = e.target as HTMLElement | null
      const tag = target?.tagName?.toLowerCase()
      const isEditing =
        tag === 'input' || tag === 'textarea' || tag === 'select' || target?.isContentEditable

      if (e.key === 'Escape' && paletteOpen) {
        setPaletteOpen(false)
        return
      }
      if (e.key === '/' && !isEditing && !e.metaKey && !e.ctrlKey && !e.altKey) {
        e.preventDefault()
        setPaletteOpen((prev) => !prev)
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [paletteOpen])

  function handlePaletteKeyDown(e: React.KeyboardEvent<HTMLInputElement>) {
    if (filteredQuickRoutes.length === 0) return
    if (e.key === 'ArrowDown') {
      e.preventDefault()
      setActiveIndex((prev) => (prev + 1) % filteredQuickRoutes.length)
    } else if (e.key === 'ArrowUp') {
      e.preventDefault()
      setActiveIndex((prev) => (prev - 1 + filteredQuickRoutes.length) % filteredQuickRoutes.length)
    } else if (e.key === 'Enter') {
      e.preventDefault()
      const picked = filteredQuickRoutes[activeIndex] ?? filteredQuickRoutes[0]
      if (picked) {
        setPaletteOpen(false)
        router.push(picked.href)
      }
    }
  }

  return (
    <>
      <a href="#main-content" className="skip-link">
        {locale === 'id' ? 'Langsung ke isi utama' : 'Skip to main content'}
      </a>
      <header className="site-header">
        <AvatarLogo
          size={30}
          href={localizedPath(locale)}
          label={locale === 'id' ? 'Beranda AVATAR' : 'AVATAR home'}
        />
        <button
          type="button"
          className="mobile-toggle"
          onClick={() => setOpen(!open)}
          aria-label={
            locale === 'id'
              ? open
                ? 'Tutup navigasi'
                : 'Buka navigasi'
              : open
                ? 'Close navigation'
                : 'Open navigation'
          }
          aria-expanded={open}
          aria-controls="primary-navigation"
        >
          {open ? <X size={20} /> : <Menu size={20} />}
        </button>
        <nav
          id="primary-navigation"
          className={open ? 'main-nav is-open' : 'main-nav'}
          aria-label={locale === 'id' ? 'Navigasi utama' : 'Main navigation'}
        >
          {t.nav.map((label, index) => {
            const slug = navSlugs[index]
            const href = localizedPath(locale, slug)
            const isCurrent = localPath === `/${slug}` || localPath.startsWith(`/${slug}/`)
            return (
              <Link
                key={label}
                href={href}
                className={isCurrent ? 'nav-link is-current' : 'nav-link'}
                aria-current={isCurrent ? 'page' : undefined}
                onClick={() => setOpen(false)}
              >
                {label}
              </Link>
            )
          })}
          <Link
            className="nav-contact nav-contact-mobile"
            href={localizedPath(locale, 'contact')}
            onClick={() => setOpen(false)}
          >
            {t.start}
            <ArrowUpRight size={15} />
          </Link>
        </nav>
        <div className="header-controls">
          <Link
            className="locale-switch"
            href={localizedPath(otherLocale, localPath)}
            onClick={() => rememberLocale(otherLocale)}
            aria-label={locale === 'en' ? 'Switch language to Indonesian' : 'Ganti bahasa ke Inggris'}
          >
            {locale === 'en' ? 'ID' : 'EN'}
          </Link>
          <ThemeToggle locale={locale} />
          <Link className="nav-contact nav-contact-desktop" href={localizedPath(locale, 'contact')}>
            {t.start}
            <ArrowUpRight size={15} />
          </Link>
        </div>
      </header>

      {paletteOpen && (
        <div
          className="quick-jump-backdrop"
          role="dialog"
          aria-modal="true"
          aria-label={locale === 'id' ? 'Indeks cepat bengkel AVATAR' : 'AVATAR workshop index palette'}
          onClick={() => setPaletteOpen(false)}
        >
          <div className="quick-jump-box" onClick={(e) => e.stopPropagation()}>
            <div className="quick-jump-head">
              <span>AVATAR · WORKSHOP INDEX</span>
              <button
                type="button"
                className="quick-jump-close"
                onClick={() => setPaletteOpen(false)}
                aria-label={locale === 'id' ? 'Tutup pintasan' : 'Close quick jump'}
              >
                ESC <X size={14} />
              </button>
            </div>
            <div className="quick-jump-search">
              <Search size={15} aria-hidden="true" />
              <input
                ref={paletteInputRef}
                type="search"
                value={paletteQuery}
                onChange={(e) => setPaletteQuery(e.target.value)}
                onKeyDown={handlePaletteKeyDown}
                placeholder={
                  locale === 'id'
                    ? 'Ketik RADAR, QRIS, CALO, PNG, onboarding, atau admin...'
                    : 'Type RADAR, QRIS, CALO, PNG, onboarding, or admin...'
                }
                aria-label={locale === 'id' ? 'Cari rute cepat AVATAR' : 'Filter AVATAR routes'}
              />
              <span className="quick-jump-count" aria-live="polite">
                {filteredQuickRoutes.length}/{quickRoutes.length}
              </span>
            </div>
            <div className="quick-jump-list" role="listbox" aria-label="Workshop routes">
              {filteredQuickRoutes.length === 0 ? (
                <div className="quick-jump-empty">
                  {locale === 'id'
                    ? `Nggak ketemu rute untuk "${paletteQuery}". Coba kata seperti RADAR, E-ISP, CALO, atau PNG.`
                    : `No routes match "${paletteQuery}". Try RADAR, E-ISP, CALO, or PNG.`}
                </div>
              ) : (
                filteredQuickRoutes.map((item, idx) => (
                  <button
                    key={item.href}
                    type="button"
                    role="option"
                    aria-selected={idx === activeIndex}
                    className={`quick-jump-item ${idx === activeIndex ? 'is-focused' : ''}`}
                    onMouseEnter={() => setActiveIndex(idx)}
                    onClick={() => {
                      setPaletteOpen(false)
                      router.push(item.href)
                    }}
                  >
                    <span className="quick-jump-code">{item.code}</span>
                    <span className="quick-jump-label">{item.label}</span>
                    <span className="quick-jump-group">{item.group}</span>
                    <ArrowUpRight size={14} />
                  </button>
                ))
              )}
            </div>
            <div className="quick-jump-foot">
              <span>↑↓ {locale === 'id' ? 'PILIH' : 'NAVIGATE'} · ↵ {locale === 'id' ? 'BUKA' : 'OPEN'} · ESC</span>
              <span>A-L-L-A-H.COM X AVATAR.NET.ID</span>
            </div>
          </div>
        </div>
      )}
    </>
  )
}

function ThemeToggle({ locale }: LocaleProps) {
  const [dark, setDark] = useState(false)
  useEffect(() => {
    const isDark =
      document.documentElement.dataset.theme === 'dark' ||
      document.documentElement.classList.contains('dark')
    setDark(isDark)
    document.documentElement.classList.toggle('dark', isDark)
  }, [])
  function toggleTheme() {
    const next = !dark
    setDark(next)
    document.documentElement.dataset.theme = next ? 'dark' : 'light'
    document.documentElement.classList.toggle('dark', next)
    document
      .querySelector('meta[name="theme-color"]')
      ?.setAttribute('content', next ? '#0f1012' : '#faf9f7')
    document.cookie = `avatar_theme=${next ? 'dark' : 'light'}; path=/; max-age=31536000; SameSite=Lax`
  }
  return (
    <button
      type="button"
      className="theme-toggle"
      onClick={toggleTheme}
      aria-label={
        dark
          ? locale === 'id'
            ? 'Aktifkan tema terang'
            : 'Switch to light theme'
          : locale === 'id'
            ? 'Aktifkan tema gelap'
            : 'Switch to dark theme'
      }
      aria-pressed={dark}
    >
      {dark ? <Sun size={15} /> : <Moon size={15} />}
    </button>
  )
}

export function SiteFooter() {
  const pathname = usePathname()
  const locale: Locale = pathname?.split('/')[1] === 'id' ? 'id' : 'en'
  const t = messages[locale]
  return (
    <footer className="site-footer">
      <div className="footer-top">
        <AvatarLogo
          size={40}
          reversed
          href={localizedPath(locale)}
          subtitle={locale === 'id' ? 'WARUNG OPREK INDEPENDEN' : 'INDEPENDENT WORKSHOP'}
          label={locale === 'id' ? 'Beranda AVATAR' : 'AVATAR home'}
        />
        <p>
          {t.footerLine1}{' '}
          <br />
          {t.footerLine2}
        </p>
        <Link className="footer-contact" href={localizedPath(locale, 'contact')}>
          {t.footerContact}
          <ArrowUpRight size={17} />
        </Link>
      </div>
      <div className="footer-collab" aria-label="A-L-L-A-H.COM X AVATAR.NET.ID">
        <span className="footer-collab-meta">06°S · WIB · MERAH PERAK</span>
        <div className="footer-collab-mark">
          <span>A-L-L-A-H.COM</span>
          <span className="footer-collab-x" aria-hidden="true">
            X
          </span>
          <span>AVATAR.NET.ID</span>
        </div>
        <span className="footer-collab-meta">{t.built}</span>
      </div>
      <div className="footer-bottom">
        <span>© {new Date().getFullYear()} AVATAR · 06°S</span>
        <div>
          <button
            type="button"
            className="footer-kbd-hint"
            onClick={() => window.dispatchEvent(new CustomEvent('avatar:open-palette'))}
            title={locale === 'id' ? 'Buka indeks cepat bengkel (tombol /)' : 'Open workshop index palette (press /)'}
          >
            PRESS /
          </button>
          <Link href={localizedPath(locale, 'products')}>{t.products}</Link>
          <Link href={localizedPath(locale, 'services')}>{t.services}</Link>
          <Link href={localizedPath(locale, 'workshop')}>
            {locale === 'id' ? 'LOKAKARYA' : 'WORKSHOP'}
          </Link>
          <Link href={localizedPath(locale, 'about')}>{t.about}</Link>
          <Link href={localizedPath(locale, 'about#asset-pack')}>
            {locale === 'id' ? 'PAKET PNG' : 'PNG PACK'}
          </Link>
        </div>
      </div>
    </footer>
  )
}

export function ContactForm({ locale }: LocaleProps) {
  const t = messages[locale].pages.contact
  const searchParams = useSearchParams()
  const queryTopic = searchParams.get('topic')
  const fallbackTopic = t.topics[t.topics.length - 1]
  const resolvedInitialTopic = resolveContactTopic(queryTopic, t.topics, fallbackTopic)

  const [name, setName] = useState('')
  const [fromEmail, setFromEmail] = useState('')
  const [organization, setOrganization] = useState('')
  const [category, setCategory] = useState<InquiryCategory>('project_proposal')
  const [topic, setTopic] = useState<string>(resolvedInitialTopic)
  const [projectScope, setProjectScope] = useState('')
  const [budgetRange, setBudgetRange] = useState('')
  const [timeline, setTimeline] = useState('')
  const [message, setMessage] = useState('')
  const [website, setWebsite] = useState('') // Anti-bot honeypot

  const [submitting, setSubmitting] = useState(false)
  const [submittedRef, setSubmittedRef] = useState<string | null>(null)
  const [submittedToken, setSubmittedToken] = useState<string | null>(null)
  const [copiedToken, setCopiedToken] = useState(false)
  const [errorNote, setErrorNote] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)
  const [statusNote, setStatusNote] = useState<string | null>(null)

  const idempotencyKeyRef = useRef<string>(
    `inq_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 12)}`,
  )

  // Self-service Zero-PII status tracker state
  const [trackRef, setTrackRef] = useState('')
  const [trackToken, setTrackToken] = useState('')
  const [trackLoading, setTrackLoading] = useState(false)
  const [trackError, setTrackError] = useState<string | null>(null)
  const [trackResult, setTrackResult] = useState<InquiryPublicStatus | null>(null)

  useEffect(() => {
    setTopic(resolveContactTopic(queryTopic, t.topics, fallbackTopic))
  }, [queryTopic, locale, t.topics, fallbackTopic])

  const email = process.env.NEXT_PUBLIC_CONTACT_EMAIL || 'hello@avatar.net.id'

  function buildFullBrief() {
    const contextLines = [
      organization ? `Organization: ${organization}` : '',
      `Category: ${INQUIRY_CATEGORY_LABELS[category]}`,
      projectScope ? `Scope: ${projectScope}` : '',
      budgetRange ? `Budget: ${budgetRange}` : '',
      timeline ? `Timeline: ${timeline}` : '',
      '',
      message,
    ]
      .filter((line, idx, arr) => line !== '' || (idx > 0 && arr[idx - 1] !== ''))
      .join('\n')

    return buildMailtoBrief({
      email,
      name,
      fromEmail,
      topic,
      message: contextLines,
      locale,
    })
  }

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setErrorNote(null)
    setStatusNote(null)
    setSubmitting(true)

    try {
      const response = await fetch('/api/inquiries', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Idempotency-Key': idempotencyKeyRef.current,
        },
        body: JSON.stringify({
          name,
          email: fromEmail,
          organization,
          category,
          topic,
          projectScope,
          budgetRange,
          timeline,
          message,
          locale,
          website,
        }),
      })
      const payload = (await response.json()) as {
        validated?: ValidatedPublicInquiry
        lookupHash?: string
        lookupToken?: string
        error?: string | { code?: string; message?: string }
      }

      if (!response.ok || !payload.validated) {
        const errorMsg =
          typeof payload.error === 'string' ? payload.error : payload.error?.message
        setErrorNote(
          errorMsg ||
            (locale === 'id'
              ? 'Periksa kembali isian formulir sebelum mengirim.'
              : 'Please review the form fields before submitting.'),
        )
        return
      }

      const provider = getOperationsProvider()
      const saved = await provider.inquiries.createPublicInquiry(
        payload.validated,
        payload.lookupHash,
      )
      setSubmittedRef(saved.referenceCode)
      setSubmittedToken(payload.lookupToken || null)
      setTrackRef(saved.referenceCode)
      if (payload.lookupToken) {
        setTrackToken(payload.lookupToken)
      }
      idempotencyKeyRef.current = `inq_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 12)}`
      setStatusNote(
        locale === 'id'
          ? `Inquiry berhasil dicatat dengan kode ${saved.referenceCode}. Simpan token pelacakan sekali tampil di bawah untuk memeriksa status kapan saja tanpa PII.`
          : `Inquiry recorded under reference ${saved.referenceCode}. Save the one-time lookup token below to check status anytime without exposing PII.`,
      )
      // Best-effort async server-side owner webhook notification (never blocks user confirmation)
      void fetch('/api/inquiries/notify', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          referenceCode: saved.referenceCode,
          category: payload.validated.category,
          topic: payload.validated.topic,
          organization: payload.validated.organization,
          locale: payload.validated.locale,
        }),
      }).catch(() => undefined)
      setName('')
      setFromEmail('')
      setOrganization('')
      setProjectScope('')
      setBudgetRange('')
      setTimeline('')
      setMessage('')
    } catch {
      setErrorNote(
        locale === 'id'
          ? `Koneksi penyimpanan sementara tidak tersedia. Kamu tetap bisa klik Buka draf email atau Salin draf brief agar pesanmu langsung sampai ke ${email}.`
          : `Live intake storage is temporarily unreachable. You can still use Open email draft or Copy brief to send straight to ${email}.`,
      )
    } finally {
      setSubmitting(false)
    }
  }

  async function handleCopyLookupToken() {
    if (!submittedRef || !submittedToken) return
    try {
      await navigator.clipboard.writeText(`${submittedRef} | ${submittedToken}`)
      setCopiedToken(true)
      window.setTimeout(() => setCopiedToken(false), 2000)
    } catch {
      // Ignore clipboard denials cleanly
    }
  }

  async function handleTrackStatus(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setTrackError(null)
    setTrackResult(null)
    const cleanRef = trackRef.trim().toUpperCase()
    const cleanToken = trackToken.trim()
    if (!cleanRef || !cleanToken) {
      setTrackError(
        locale === 'id'
          ? 'Masukkan kode referensi (mis. AVT-2026-XXXX) dan token pelacakan.'
          : 'Enter both your reference code (e.g. AVT-2026-XXXX) and lookup token.',
      )
      return
    }
    setTrackLoading(true)
    try {
      const hash = await computeInquiryLookupHash(cleanRef, cleanToken)
      const provider = getOperationsProvider()
      const statusDoc = await provider.inquiries.getPublicStatusByHash(hash)
      if (!statusDoc) {
        setTrackError(
          locale === 'id'
            ? 'Data status tidak ditemukan. Pastikan kode referensi dan token pelacakan sesuai.'
            : 'No status record matched that reference code and lookup token.',
        )
        return
      }
      setTrackResult(statusDoc)
    } catch {
      setTrackError(
        locale === 'id'
          ? 'Gagal memeriksa status inquiry. Coba lagi sebentar.'
          : 'Unable to query inquiry status right now. Please retry shortly.',
      )
    } finally {
      setTrackLoading(false)
    }
  }

  function handleMailtoFallback() {
    const brief = buildFullBrief()
    setStatusNote(
      locale === 'id'
        ? `Draf email disiapkan ke ${email} dengan subjek "${brief.subject}".`
        : `Email draft ready for ${email} with subject "${brief.subject}".`,
    )
    window.location.href = brief.mailtoUrl
  }

  async function handleCopyBrief() {
    const brief = buildFullBrief()
    try {
      await navigator.clipboard.writeText(brief.plainText)
      setCopied(true)
      setStatusNote(
        locale === 'id'
          ? `Draf brief sudah disalin ke clipboard — tinggal tempel ke email atau chat ke ${email}.`
          : `Brief copied to clipboard — paste straight into your email app to ${email}.`,
      )
      setTimeout(() => setCopied(false), 2200)
    } catch {
      setStatusNote(
        locale === 'id'
          ? `Browser membatasi akses clipboard. Kirim langsung ke ${email}.`
          : `Clipboard access was blocked by the browser. Send directly to ${email}.`,
      )
    }
  }

  const publicStatusLabelsId: Record<InquiryPublicStatus['statusLabel'], string> = {
    Received: 'Diterima',
    'Under Review': 'Sedang Ditinjau',
    'Proposal Sent': 'Proposal Dikirim',
    'Active Project': 'Proyek Berjalan',
    Archived: 'Diarsipkan',
  }

  return (
    <div className="contact-intake-stack">
      <form className="contact-form" onSubmit={(e) => void handleSubmit(e)}>
        {/* Anti-bot honeypot field */}
        <div className="sr-only" aria-hidden="true">
          <label>
            Website
            <input
              tabIndex={-1}
              autoComplete="off"
              name="website"
              value={website}
              onChange={(e) => setWebsite(e.target.value)}
            />
          </label>
        </div>

        <div className="contact-form-row">
          <label>
            {t.formName}
            <input
              name="name"
              autoComplete="name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder={t.namePlaceholder}
              required
            />
          </label>
          <label>
            {t.formEmail}
            <input
              type="email"
              name="email"
              autoComplete="email"
              value={fromEmail}
              onChange={(e) => setFromEmail(e.target.value)}
              placeholder={t.emailPlaceholder}
              required
            />
          </label>
        </div>

        <div className="contact-form-row">
          <label>
            {locale === 'id' ? 'Organisasi / Studio (opsional)' : 'Organization / Studio (optional)'}
            <input
              name="organization"
              autoComplete="organization"
              value={organization}
              onChange={(e) => setOrganization(e.target.value)}
              placeholder={locale === 'id' ? 'Nama kantor, tim, atau proyek' : 'Office, studio, or team name'}
            />
          </label>
          <label>
            {locale === 'id' ? 'Jenis Pengajuan' : 'Inquiry Type'}
            <select
              name="category"
              value={category}
              onChange={(e) => setCategory(e.target.value as InquiryCategory)}
            >
              {INQUIRY_CATEGORIES.map((cat) => {
                const idLabels: Record<InquiryCategory, string> = {
                  contact: 'Kontak Umum',
                  project_proposal: 'Proposal Proyek',
                  collaboration: 'Kolaborasi',
                  partnership: 'Kemitraan',
                  general: 'Umum / Lainnya',
                }
                return (
                  <option key={cat} value={cat}>
                    {locale === 'id' ? idLabels[cat] : INQUIRY_CATEGORY_LABELS[cat]}
                  </option>
                )
              })}
            </select>
          </label>
        </div>

        <div className="contact-form-row">
          <label>
            {t.formTopic}
            <select name="topic" value={topic} onChange={(e) => setTopic(e.target.value)}>
              {t.topics.map((item) => (
                <option key={item} value={item}>
                  {item}
                </option>
              ))}
            </select>
          </label>
          <label>
            {locale === 'id' ? 'Ringkasan Ruang Lingkup (opsional)' : 'Project Scope Summary (optional)'}
            <input
              name="projectScope"
              value={projectScope}
              onChange={(e) => setProjectScope(e.target.value)}
              placeholder={
                locale === 'id'
                  ? 'Mis. RADAR 25 device, failover MikroTik, internal app'
                  : 'e.g. RADAR for 25 devices, MikroTik failover, internal tool'
              }
            />
          </label>
        </div>

        <div className="contact-form-row">
          <label>
            {locale === 'id' ? 'Kisaran Budget (opsional)' : 'Budget Range (optional)'}
            <input
              name="budgetRange"
              value={budgetRange}
              onChange={(e) => setBudgetRange(e.target.value)}
              placeholder={locale === 'id' ? 'Mis. IDR 15–30 jt atau belum pasti' : 'e.g. $2k–$5k or still scoping'}
            />
          </label>
          <label>
            {locale === 'id' ? 'Target Waktu (opsional)' : 'Target Timeline (optional)'}
            <input
              name="timeline"
              value={timeline}
              onChange={(e) => setTimeline(e.target.value)}
              placeholder={locale === 'id' ? 'Mis. 2 minggu / bulan depan' : 'e.g. 2 weeks / next quarter'}
            />
          </label>
        </div>

        <label>
          {t.formMessage}
          <textarea
            name="message"
            rows={5}
            value={message}
            onChange={(e) => setMessage(e.target.value)}
            placeholder={t.messagePlaceholder}
            required
          />
        </label>

        <div className="contact-form-actions">
          <button className="button button-dark" type="submit" disabled={submitting}>
            {submitting ? (
              <>
                <AvatarSplitSpinner size={15} label={locale === 'id' ? 'Mengirim' : 'Sending'} />
                {locale === 'id' ? 'Lagi dikirim...' : 'Sending...'}
              </>
            ) : (
              <>
                {t.submit}
                <ArrowUpRight size={17} />
              </>
            )}
          </button>
          <button className="button button-outline" type="button" onClick={handleMailtoFallback}>
            <Mail size={15} />
            {locale === 'id' ? 'Buka draf email' : 'Open email draft'}
          </button>
          <button className="button button-outline" type="button" onClick={() => void handleCopyBrief()}>
            {copied ? <Check size={15} /> : <Copy size={15} />}
            {copied
              ? locale === 'id'
                ? 'Draf tersalin'
                : 'Brief copied'
              : locale === 'id'
                ? 'Salin draf brief'
                : 'Copy brief'}
          </button>
        </div>

        {errorNote && (
          <p className="form-status form-status-error" role="alert">
            {errorNote}
          </p>
        )}
        {statusNote && (
          <div className="form-status form-status-ok" role="status">
            {submittedRef ? <strong>REF · {submittedRef}</strong> : null}
            <p>{statusNote}</p>
            {submittedToken ? (
              <div className="inquiry-token-box">
                <div>
                  <span className="mono-label">
                    {locale === 'id' ? 'TOKEN PELACAKAN (SEKALI TAMPIL)' : 'LOOKUP TOKEN (SHOWN ONCE)'}
                  </span>
                  <code className="inquiry-token-code">{submittedToken}</code>
                </div>
                <button
                  type="button"
                  className="button button-outline inquiry-token-copy"
                  onClick={() => void handleCopyLookupToken()}
                >
                  {copiedToken ? <Check size={14} /> : <Copy size={14} />}
                  <span>
                    {copiedToken
                      ? locale === 'id'
                        ? 'Tersalin'
                        : 'Copied'
                      : locale === 'id'
                        ? 'Salin Kode + Token'
                        : 'Copy Ref + Token'}
                  </span>
                </button>
              </div>
            ) : null}
          </div>
        )}
        <p className="form-note">{t.note}</p>
      </form>

      <section className="inquiry-tracker" aria-labelledby="inquiry-tracker-title">
        <div className="inquiry-tracker-head">
          <div>
            <span className="mono-label">
              {locale === 'id' ? 'PELACAKAN MANDIRI · ZERO-PII' : 'SELF-SERVICE TRACKER · ZERO-PII'}
            </span>
            <h2 id="inquiry-tracker-title">
              {locale === 'id' ? 'Cek Status Inquiry' : 'Track Inquiry Status'}
            </h2>
          </div>
          <ShieldCheck size={18} aria-hidden="true" />
        </div>
        <p className="inquiry-tracker-desc">
          {locale === 'id'
            ? 'Masukkan kode referensi dan token pelacakan yang diberikan setelah mengirim brief. Sistem hanya mencocokkan hash SHA-256 tanpa menampilkan nama atau email.'
            : 'Enter the reference code and one-time lookup token issued upon submission. Lookup verifies via SHA-256 hash without exposing any personal details.'}
        </p>

        <form className="inquiry-tracker-form" onSubmit={(e) => void handleTrackStatus(e)}>
          <div className="contact-form-row">
            <label>
              {locale === 'id' ? 'Kode Referensi' : 'Reference Code'}
              <input
                name="trackRef"
                value={trackRef}
                onChange={(e) => setTrackRef(e.target.value)}
                placeholder="AVT-2026-XXXX"
              />
            </label>
            <label>
              {locale === 'id' ? 'Token Pelacakan' : 'Lookup Token'}
              <input
                name="trackToken"
                value={trackToken}
                onChange={(e) => setTrackToken(e.target.value)}
                placeholder={locale === 'id' ? '32 karakter hex' : '32-character hex token'}
              />
            </label>
          </div>
          <div className="contact-form-actions">
            <button type="submit" className="button button-outline" disabled={trackLoading}>
              {trackLoading ? (
                <>
                  <AvatarSplitSpinner size={14} label={locale === 'id' ? 'Memeriksa' : 'Checking'} />
                  {locale === 'id' ? 'Memeriksa...' : 'Checking...'}
                </>
              ) : (
                <>
                  <Search size={15} />
                  {locale === 'id' ? 'Cek Status' : 'Check Status'}
                </>
              )}
            </button>
          </div>
        </form>

        {trackError && (
          <p className="form-status form-status-error" role="alert">
            {trackError}
          </p>
        )}

        {trackResult && (
          <div className="inquiry-tracker-result" role="status" data-testid="inquiry-tracker-result">
            <div>
              <span className="mono-label">{locale === 'id' ? 'REFERENSI' : 'REFERENCE'}</span>
              <strong>{trackResult.referenceCode}</strong>
            </div>
            <div>
              <span className="mono-label">{locale === 'id' ? 'STATUS TERKINI' : 'CURRENT STATUS'}</span>
              <strong>
                {locale === 'id'
                  ? publicStatusLabelsId[trackResult.statusLabel]
                  : trackResult.statusLabel}
              </strong>
            </div>
            <div>
              <span className="mono-label">{locale === 'id' ? 'DIPERBARUI' : 'UPDATED'}</span>
              <strong>{new Date(trackResult.updatedAt).toLocaleString(locale === 'id' ? 'id-ID' : 'en-US')}</strong>
            </div>
          </div>
        )}
      </section>
    </div>
  )
}
