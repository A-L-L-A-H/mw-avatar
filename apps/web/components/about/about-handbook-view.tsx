'use client'

import Link from 'next/link'
import { useEffect, useMemo, useState } from 'react'
import { ArrowUpRight, Check, Copy, RotateCcw } from 'lucide-react'
import {
  ADMIN_ONBOARDING_STEPS,
  AVATAR_RED_LINES,
  CALO_MOE_PROFILES,
  ECOSYSTEM_CARDS,
  HANDBOOK_CHAPTERS,
  USER_ONBOARDING_STEPS,
  calculateChecklistProgress,
  getHandbookHeroCopy,
  parseOnboardingProgress,
  serializeOnboardingProgress,
  type HandbookChapterId,
  type OnboardingStepItem,
} from '@/lib/about-handbook'
import { localizedPath, type Locale } from '@/lib/i18n'
import { BrandAssetPack } from '@/components/about/brand-asset-pack'

const PROGRESS_STORAGE_KEY = 'avatar_onboarding_progress_v1'

export function AboutHandbookView({ locale }: { locale: Locale }) {
  const isId = locale === 'id'
  const hero = useMemo(() => getHandbookHeroCopy(locale), [locale])
  const redLines = AVATAR_RED_LINES[locale]

  const [activeChapter, setActiveChapter] = useState<HandbookChapterId>('story')
  const [readProgress, setReadProgress] = useState(0)
  const [completedSteps, setCompletedSteps] = useState<Record<string, boolean>>({})
  const [copiedKey, setCopiedKey] = useState<string | null>(null)

  useEffect(() => {
    const saved = parseOnboardingProgress(window.localStorage.getItem(PROGRESS_STORAGE_KEY))
    setCompletedSteps(saved)
  }, [])

  useEffect(() => {
    const ids = HANDBOOK_CHAPTERS.map((c) => c.id)
    const elements = ids
      .map((id) => document.getElementById(id))
      .filter((el): el is HTMLElement => Boolean(el))

    const observer = new IntersectionObserver(
      (entries) => {
        const visible = entries
          .filter((entry) => entry.isIntersecting)
          .sort((a, b) => b.intersectionRatio - a.intersectionRatio)
        if (visible[0]?.target?.id) {
          setActiveChapter(visible[0].target.id as HandbookChapterId)
        }
      },
      { rootMargin: '-18% 0px -65% 0px', threshold: [0.05, 0.25, 0.5] },
    )

    elements.forEach((el) => observer.observe(el))

    function onScroll() {
      const scrollable = document.documentElement.scrollHeight - window.innerHeight
      if (scrollable <= 0) {
        setReadProgress(0)
        return
      }
      setReadProgress(Math.min(1, Math.max(0, window.scrollY / scrollable)))
    }

    onScroll()
    window.addEventListener('scroll', onScroll, { passive: true })
    return () => {
      observer.disconnect()
      window.removeEventListener('scroll', onScroll)
    }
  }, [])

  const userProgress = useMemo(
    () => calculateChecklistProgress(USER_ONBOARDING_STEPS, completedSteps),
    [completedSteps],
  )
  const adminProgress = useMemo(
    () => calculateChecklistProgress(ADMIN_ONBOARDING_STEPS, completedSteps),
    [completedSteps],
  )

  function toggleStep(stepId: string) {
    setCompletedSteps((prev) => {
      const next = { ...prev, [stepId]: !prev[stepId] }
      try {
        window.localStorage.setItem(PROGRESS_STORAGE_KEY, serializeOnboardingProgress(next))
      } catch {
        // Ignore storage errors in private contexts
      }
      return next
    })
  }

  function resetTrack(steps: readonly OnboardingStepItem[]) {
    setCompletedSteps((prev) => {
      const next = { ...prev }
      for (const s of steps) {
        delete next[s.id]
      }
      try {
        window.localStorage.setItem(PROGRESS_STORAGE_KEY, serializeOnboardingProgress(next))
      } catch {
        // Ignore storage errors in private contexts
      }
      return next
    })
  }

  async function copySnippet(text: string, id: string) {
    try {
      await navigator.clipboard.writeText(text)
      setCopiedKey(id)
      window.setTimeout(() => setCopiedKey((cur) => (cur === id ? null : cur)), 1800)
    } catch {
      // Ignore clipboard failures in sandboxed contexts
    }
  }

  return (
    <main id="main-content" className="hb-main">
      {/* Editorial Monograph Hero */}
      <section className="hb-hero section-pad">
        <div className="section-kicker">
          <span>{hero.kickerLeft}</span>
          <span>{hero.kickerRight}</span>
        </div>

        <div className="hb-hero-grid">
          <div className="hb-hero-copy">
            <h1>
              {hero.title.map((line, i) => (
                <span key={line}>
                  {i > 0 && <br />}
                  {i === hero.title.length - 1 ? <em className="split-highlight">{line}</em> : line}
                </span>
              ))}
            </h1>
            <p className="hb-lead">{hero.lead}</p>
            <div className="hb-hero-actions">
              <a className="button button-dark" href="#user-onboarding">
                {isId ? 'Mulai Onboarding' : 'Start Onboarding'}
                <ArrowUpRight size={16} />
              </a>
              <a className="text-link" href="#asset-pack">
                {isId ? 'Langsung ke Paket PNG' : 'Jump to PNG Brand Pack'}
                <ArrowUpRight size={15} />
              </a>
            </div>
          </div>

          <figure className="hb-hero-figure">
            <div className="hb-plate-frame">
              <img
                src="/brand/pack/art-avatar-workshop-16x9.png"
                alt={
                  isId
                    ? 'Ilustrasi risograph meja bengkel sistem independen AVATAR 06 derajat selatan'
                    : 'Industrial risograph editorial print of the AVATAR 06°S independent systems workshop bench'
                }
                width={1376}
                height={768}
                referrerPolicy="no-referrer"
              />
            </div>
            <figcaption className="hb-figcaption">
              <span>FIG. 00</span>
              <span aria-hidden="true">·</span>
              <span>
                {isId
                  ? 'Meja Oprek 06°S — Cetak Risograph Merah, Perak & Tinta (AVT-ART-01)'
                  : 'The 06°S Workshop Bench — Sang Saka Crimson, Silver & Ink Risograph (AVT-ART-01)'}
              </span>
            </figcaption>
          </figure>
        </div>

        {/* Full-Width 4-Column Architectural Summary Strip */}
        <div className="hb-summary-strip">
          {hero.summaryStrip.map((cell) => (
            <div key={cell.label} className="hb-summary-cell">
              <span className="hb-summary-label">{cell.label}</span>
              <strong className="hb-summary-value">{cell.value}</strong>
              <span className="hb-summary-note">{cell.note}</span>
            </div>
          ))}
        </div>
      </section>

      {/* Compact Sticky Chapter Jump Rail + Hairline Reading Progress */}
      <nav
        className="hb-chapter-rail"
        aria-label={isId ? 'Navigasi bab panduan AVATAR' : 'AVATAR handbook chapter navigation'}
      >
        <div className="hb-chapter-rail-inner">
          {HANDBOOK_CHAPTERS.map((ch) => (
            <a
              key={ch.id}
              href={`#${ch.id}`}
              className={activeChapter === ch.id ? 'hb-chapter-link is-active' : 'hb-chapter-link'}
              aria-current={activeChapter === ch.id ? 'location' : undefined}
              onClick={() => setActiveChapter(ch.id)}
            >
              <span className="hb-chapter-num">{ch.index}</span>
              <span>{isId ? ch.labelId : ch.labelEn}</span>
            </a>
          ))}
        </div>
        <div
          className="hb-progress-hairline"
          aria-hidden="true"
          style={{ transform: `scaleX(${readProgress})` }}
        />
      </nav>

      {/* CHAPTER 01: STORY & DNA */}
      <section id="story" className="hb-section section-pad" aria-labelledby="hb-story-heading">
        <div className="section-kicker">
          <span>{isId ? '01 / CERITA & DNA AVATAR' : '01 / THE STORY & DNA OF AVATAR'}</span>
          <span>{isId ? 'AGAK NAKAL DI GAYA · LURUS DI NIAT' : 'CHEEKY IN STYLE · CLEAN HANDS IN THE WORK'}</span>
        </div>

        <div className="hb-asymmetric-grid">
          <div className="hb-reading-col">
            <h2 id="hb-story-heading">
              {isId ? (
                <>
                  APASIH <em className="split-highlight">AVATAR</em> SEBENARNYA?
                </>
              ) : (
                <>
                  WHAT ACTUALLY IS <em className="split-highlight">AVATAR</em>?
                </>
              )}
            </h2>

            <p className="hb-prose hb-dropcap">
              {isId
                ? 'AVATAR adalah warung oprek sistem independen yang lahir di 06°S (Indonesia). Kami berdiri dari rasa gerah yang sederhana: terlalu banyak jaringan kantor yang hobi ngambek di jam penting, server yang tumbuh liar tanpa peta, tagihan RT/RW Net yang dipaksa sewa VPS mahal, sampai presentasi vendor 80 slide yang ujungnya tidak menyelesaikan masalah lapangan.'
                : 'AVATAR is an independent systems workshop born at 06°S (Indonesia). We started from a plain frustration: too many office networks melting down mid-call, servers growing wild without a map, community ISPs forced into bloated cloud stacks, and 80-slide vendor theaters that never fix the actual mess.'}
            </p>
            <p className="hb-prose">
              {isId
                ? 'Jadi kami memilih jalur yang lebih membumi. Kami merakit perkakas sendiri yang langsung dipakai di lapangan (RADAR dan E-ISP), menyediakan layanan model AI publik yang jujur dan mudah dicoba siapa saja (CALO berbasis Mixture-of-Experts), sekaligus turun tangan langsung menggarap proyek jaringan, server rumah sendiri, perangkat lunak custom, hingga perawatan sistem.'
                : 'So we took the grounded route. We forge our own field-tested tools (RADAR and E-ISP), run an honest public Mixture-of-Experts AI gateway anyone can test (CALO), and get hands-on with networks, private servers, custom software, and long-term operational care.'}
            </p>
            <p className="hb-prose">
              {isId
                ? 'Kenapa gaya bahasa kami santai dan sedikit nakal? Karena rekayasa yang serius tidak butuh jas kaku. Tapi di balik tampang santai itu, kami memegang empat garis merah yang tidak pernah kami tawar—mulai dari etika privasi hingga kepemilikan penuh di tangan pengguna.'
                : 'Why keep the voice playful and a little rogue? Because serious engineering does not need a stiff suit. Underneath the grin, four non-negotiable red lines govern every system we ship.'}
            </p>

            <blockquote className="hb-pullquote">
              {isId
                ? '“Gaya boleh santai dan agak tengil di permukaan, tapi begitu memegang kepercayaan orang—tangan bersih, adab, dan hasil yang tahan uji adalah garis merah kami.”'
                : '“The voice can stay cheeky on the surface, but the moment someone hands us their trust—clean hands, good manners, and engineering that holds up are our red line.”'}
            </blockquote>
          </div>

          <aside className="hb-margin-col">
            <figure className="hb-margin-figure">
              <div className="hb-plate-frame">
                <img
                  src="/brand/pack/art-avatar-collector-emblem-1x1.png"
                  alt={
                    isId
                      ? 'Cetakan risograph monolit Split-A Merah Perak edisi kolektor'
                      : 'Collector risograph print of the Crimson and Silver Split-A monolith'
                  }
                  width={1024}
                  height={1024}
                  loading="lazy"
                  referrerPolicy="no-referrer"
                />
              </div>
              <figcaption className="hb-figcaption">
                <span>FIG. 01</span>
                <span aria-hidden="true">·</span>
                <span>
                  {isId
                    ? 'Monolit Split-A 22° — separuh Merah Sang Saka untuk keberanian, separuh Perak Kapur untuk niat bersih.'
                    : '22° Split-A Monolith — upper Sang Saka crimson for nerve, lower warm pearl-silver for clean intent.'}
                </span>
              </figcaption>
            </figure>

            <div className="hb-margin-note">
              <span className="hb-margin-label">
                {isId ? 'DUAL-LAYER HANDBOOK' : 'DUAL-LAYER HANDBOOK'}
              </span>
              <p>
                {isId
                  ? 'Setiap bab di halaman ini menggabungkan cerita santai untuk pembaca awam dengan checklist teknis rapi bagi engineer dan operator.'
                  : 'Every chapter here pairs relaxed editorial prose for newcomers with crisp technical checklists for engineers and operators.'}
              </p>
              <Link href={localizedPath(locale, 'brand-studies')} className="text-link">
                {isId ? 'Lihat studi awal Split-A' : 'Peek at early Split-A studies'}
                <ArrowUpRight size={14} />
              </Link>
            </div>
          </aside>
        </div>

        <div className="hb-redlines-grid">
          {redLines.map((item) => (
            <article key={item.index} className="hb-redline-cell">
              <span className="hb-cell-num">{item.index}</span>
              <h3>{item.title}</h3>
              <p>{item.body}</p>
            </article>
          ))}
        </div>
      </section>

      {/* CHAPTER 02: INSIDE THE ECOSYSTEM */}
      <section id="ecosystem" className="hb-section section-pad" aria-labelledby="hb-eco-heading">
        <div className="section-kicker">
          <span>{isId ? '02 / ISI EKOSISTEM AVATAR' : '02 / WHAT LIVES INSIDE AVATAR'}</span>
          <span>{isId ? 'ALAT LOKAL · AI PUBLIK MoE · LAYANAN · OPERASI' : 'LOCAL TOOLS · PUBLIC MoE AI · SERVICES · OPS'}</span>
        </div>

        <div className="hb-chapter-header">
          <h2 id="hb-eco-heading">
            {isId ? (
              <>
                ISI EKOSISTEM &amp; <br />
                <em className="split-highlight">CARA KERJANYA.</em>
              </>
            ) : (
              <>
                INSIDE THE STACK &amp; <br />
                <em className="split-highlight">HOW IT RUNS.</em>
              </>
            )}
          </h2>
          <p className="hb-prose">
            {isId
              ? 'Kami memisahkan secara jujur mana perkakas yang memang dirancang jalan lokal di mesin lo (RADAR & E-ISP), mana layanan model AI publik di server kami tanpa perlu instal aplikasi lokal (CALO MoE), dan bagaimana layanan turun tangan serta konsol admin saling menyambung.'
              : 'We draw a sharp, honest line between tools meant to run locally on your own hardware (RADAR & E-ISP), our hosted public Mixture-of-Experts AI model gateway (CALO — no local app), hands-on engineering services, and the internal operations console.'}
          </p>
        </div>

        {/* 3 Product Art Cards */}
        <div className="hb-product-art-grid">
          {ECOSYSTEM_CARDS.filter((c) => c.artSrc).map((card) => (
            <article key={card.id} className="hb-eco-card">
              <div className="hb-eco-art">
                <img
                  src={card.artSrc}
                  alt={isId ? card.artAltId || card.name : card.artAltEn || card.name}
                  width={1200}
                  height={896}
                  loading="lazy"
                  referrerPolicy="no-referrer"
                />
              </div>
              <div className="hb-eco-body">
                <div className="hb-eco-meta">
                  <span>{card.index}</span>
                  <span aria-hidden="true">·</span>
                  <span>{isId ? card.kindLabelId : card.kindLabelEn}</span>
                </div>
                <h3>
                  {card.name}
                  <span className="merah-dot">.</span>
                </h3>
                <p className="hb-eco-tagline">{isId ? card.taglineId : card.taglineEn}</p>
                <p className="hb-eco-summary">{isId ? card.summaryId : card.summaryEn}</p>
                <div className="hb-eco-foot">
                  <span className="hb-eco-runtime">{isId ? card.runtimeId : card.runtimeEn}</span>
                  <Link href={localizedPath(locale, card.route)} className="text-link">
                    {isId ? card.ctaId : card.ctaEn}
                    <ArrowUpRight size={14} />
                  </Link>
                </div>
              </div>
            </article>
          ))}
        </div>

        {/* Honest CALO MoE Specialist Matrix */}
        <div className="hb-moe-panel">
          <div className="hb-moe-head">
            <div>
              <span className="hb-margin-label">
                {isId ? 'ARSITEKTUR TRANSPARAN · AVATAR CALO MoE' : 'TRANSPARENT ARCHITECTURE · AVATAR CALO MoE'}
              </span>
              <h3>
                {isId
                  ? '5 Persona CALO Publik Berbasis Mixture-of-Experts (MoE)'
                  : '5 Public CALO Personas Powered by Mixture-of-Experts (MoE)'}
              </h3>
            </div>
            <p>
              {isId
                ? 'CALO hanya disediakan sebagai layanan model AI publik (web playground & API /v1)—tidak ada paket aplikasi lokal yang perlu lo pasang. Di balik layar, CALO bekerja jujur sebagai router Mixture-of-Experts: setiap alias sudah dikalibrasi ke jalur spesialisnya lengkap dengan jalur failover otomatis.'
                : 'CALO is offered strictly as a hosted public AI model service (web playground & /v1 API)—no local application is distributed. Under the hood, CALO runs honestly as a Mixture-of-Experts router where each persona is calibrated to its dedicated specialist lane with automatic failover.'}
            </p>
          </div>

          <div className="hb-moe-table-wrap">
            <table className="hb-moe-table">
              <thead>
                <tr>
                  <th>{isId ? 'ALIAS PUBLIK' : 'PUBLIC ALIAS'}</th>
                  <th>{isId ? 'JALUR SPESIALIS MoE' : 'MoE SPECIALIST LANE'}</th>
                  <th>{isId ? 'SPESIALITAS' : 'SPECIALTY'}</th>
                  <th>{isId ? 'PALING PAS UNTUK' : 'BEST FOR'}</th>
                </tr>
              </thead>
              <tbody>
                {CALO_MOE_PROFILES.map((row) => (
                  <tr key={row.alias}>
                    <td className="hb-mono-strong">{row.alias}</td>
                    <td className="hb-mono-muted">{row.lane}</td>
                    <td>{isId ? row.specialtyId : row.specialtyEn}</td>
                    <td>{isId ? row.bestForId : row.bestForEn}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>

        {/* Services + Internal Admin Companion Row */}
        <div className="hb-eco-secondary-grid">
          {ECOSYSTEM_CARDS.filter((c) => !c.artSrc).map((card) => (
            <article key={card.id} className="hb-eco-secondary">
              <div className="hb-eco-meta">
                <span>{card.index}</span>
                <span aria-hidden="true">·</span>
                <span>{isId ? card.kindLabelId : card.kindLabelEn}</span>
              </div>
              <h3>{card.name}</h3>
              <p className="hb-eco-tagline">{isId ? card.taglineId : card.taglineEn}</p>
              <p className="hb-eco-summary">{isId ? card.summaryId : card.summaryEn}</p>
              <div className="hb-eco-foot">
                <span className="hb-eco-runtime">{isId ? card.runtimeId : card.runtimeEn}</span>
                <Link href={localizedPath(locale, card.route)} className="text-link">
                  {isId ? card.ctaId : card.ctaEn}
                  <ArrowUpRight size={14} />
                </Link>
              </div>
            </article>
          ))}
        </div>
      </section>

      {/* VISUAL JOURNEY BRIDGE */}
      <section className="hb-journey-banner section-pad" aria-label={isId ? 'Diagram alur pengalaman AVATAR' : 'AVATAR experience flow diagram'}>
        <figure className="hb-wide-figure">
          <div className="hb-plate-frame">
            <img
              src="/brand/pack/art-avatar-journey-16x9.png"
              alt={
                isId
                  ? 'Poster risograph empat tahap perjalanan pengguna AVATAR dari eksplorasi hingga konsol operasi'
                  : 'Four-stage industrial risograph flow poster from discovery and live workbenches to brief intake and admin delivery'
              }
              width={1376}
              height={768}
              loading="lazy"
              referrerPolicy="no-referrer"
            />
          </div>
          <figcaption className="hb-figcaption">
            <span>FIG. 02</span>
            <span aria-hidden="true">·</span>
            <span>
              {isId
                ? 'Empat Babak Pengalaman AVATAR: 01 Eksplorasi → 02 Uji Meja Kerja (RADAR/E-ISP/CALO) → 03 Kirim Brief & Kode REF → 04 Eksekusi di Konsol Admin.'
                : 'Four Stages of the AVATAR Experience: 01 Discovery → 02 Live Workbenches (RADAR/E-ISP/CALO) → 03 Scoped Brief & REF Code → 04 Admin Console Delivery.'}
            </span>
          </figcaption>
        </figure>
      </section>

      {/* CHAPTER 03: USER EXPERIENCE & VISITOR ONBOARDING */}
      <OnboardingTrackSection
        id="user-onboarding"
        kickerLeft={isId ? '03 / PENGALAMAN & ONBOARDING USER' : '03 / USER EXPERIENCE & VISITOR ONBOARDING'}
        kickerRight={isId ? 'DARI KLIK PERTAMA SAMPAI SERAH TERIMA' : 'FROM FIRST VISIT TO CLEAN HANDOVER'}
        heading={
          isId ? (
            <>
              ALUR PENGALAMAN &amp; <br />
              <em className="split-highlight">ONBOARDING USER.</em>
            </>
          ) : (
            <>
              USER EXPERIENCE &amp; <br />
              <em className="split-highlight">VISITOR ONBOARDING.</em>
            </>
          )
        }
        intro={
          isId
            ? 'Seperti apa rasanya pertama kali mampir ke AVATAR? Mulai dari coba mainan interaktif di browser tanpa login sampai lempar brief proyek yang langsung tercatat rapi. Centang tiap langkah di bawah untuk melacak kesiapanmu—progres tersimpan otomatis di browser.'
            : 'What does it actually feel like to land on AVATAR? Start by testing live browser workbenches with zero login walls, then drop a scoped brief with an instant tracking code. Tick off each step below—progress saves automatically in your browser.'
        }
        steps={USER_ONBOARDING_STEPS}
        progress={userProgress}
        completedMap={completedSteps}
        locale={locale}
        copiedKey={copiedKey}
        onToggle={toggleStep}
        onReset={() => resetTrack(USER_ONBOARDING_STEPS)}
        onCopy={copySnippet}
      />

      {/* CHAPTER 04: OPERATOR & ADMIN ONBOARDING */}
      <OnboardingTrackSection
        id="admin-onboarding"
        kickerLeft={isId ? '04 / ONBOARDING OPERATOR & ADMIN' : '04 / OPERATOR & ADMIN ONBOARDING'}
        kickerRight={isId ? 'RBAC TERVERIFIKASI · TRIAGE · DELIVERY' : 'VERIFIED RBAC · TRIAGE · DELIVERY'}
        heading={
          isId ? (
            <>
              PANDUAN HARI PERTAMA <br />
              <em className="split-highlight">ADMIN &amp; OPERATOR.</em>
            </>
          ) : (
            <>
              DAY-ONE RUNBOOK FOR <br />
              <em className="split-highlight">ADMINS &amp; OPERATORS.</em>
            </>
          )
        }
        intro={
          isId
            ? 'Begitu brief dikirim dari halaman Kontak, tongkat estafet berpindah ke Konsol Operasi Internal (/[locale]/admin). Panduan dual-layer ini menjelaskan verifikasi akses RBAC Firebase, alur triage inquiry, catatan privat, hingga konversi satu klik ke papan proyek.'
            : 'The moment a visitor submits a brief on Contact, the baton passes to the Internal Operations Console (/[locale]/admin). This dual-layer runbook covers Firebase RBAC sign-in, inquiry triage, isolated private notes, and one-click project delivery.'
        }
        steps={ADMIN_ONBOARDING_STEPS}
        progress={adminProgress}
        completedMap={completedSteps}
        locale={locale}
        copiedKey={copiedKey}
        onToggle={toggleStep}
        onReset={() => resetTrack(ADMIN_ONBOARDING_STEPS)}
        onCopy={copySnippet}
      />

      {/* CHAPTER 05: BRAND GUIDELINES & DOWNLOADABLE PNG ASSET PACK */}
      <BrandAssetPack locale={locale} />

      {/* CLOSING INVITATION */}
      <section className="hb-closing section-pad">
        <div className="hb-closing-inner">
          <div>
            <span className="hb-margin-label">AVATAR · 06°S · {isId ? 'SIAP JALAN' : 'READY WHEN YOU ARE'}</span>
            <h2>
              {isId ? 'SUDAH KENAL DALEMANNYA. MAU MULAI DARI MANA?' : 'NOW YOU KNOW THE BENCH. WHERE DO WE START?'}
            </h2>
            <p>
              {isId
                ? 'Coba langsung model publik CALO MoE, bongkar meja kerja RADAR × E-ISP, atau lempar langsung masalah jaringan & software yang lagi bikin pusing.'
                : 'Jump straight into the public CALO MoE playground, test RADAR × E-ISP, or send over the network or software mess you want sorted.'}
            </p>
          </div>
          <div className="hb-closing-actions">
            <Link className="button button-dark" href={localizedPath(locale, 'contact')}>
              {isId ? 'Lempar Brief Sekarang' : 'Drop a Brief Now'}
              <ArrowUpRight size={16} />
            </Link>
            <Link className="button button-outline" href={localizedPath(locale, 'admin')}>
              {isId ? 'Masuk Konsol Admin' : 'Open Admin Console'}
              <ArrowUpRight size={15} />
            </Link>
          </div>
        </div>
      </section>
    </main>
  )
}

function OnboardingTrackSection({
  id,
  kickerLeft,
  kickerRight,
  heading,
  intro,
  steps,
  progress,
  completedMap,
  locale,
  copiedKey,
  onToggle,
  onReset,
  onCopy,
}: {
  id: string
  kickerLeft: string
  kickerRight: string
  heading: React.ReactNode
  intro: string
  steps: readonly OnboardingStepItem[]
  progress: { completed: number; total: number; percent: number }
  completedMap: Record<string, boolean>
  locale: Locale
  copiedKey: string | null
  onToggle: (stepId: string) => void
  onReset: () => void
  onCopy: (text: string, id: string) => Promise<void>
}) {
  const isId = locale === 'id'

  return (
    <section id={id} className="hb-section section-pad" aria-labelledby={`${id}-heading`}>
      <div className="section-kicker">
        <span>{kickerLeft}</span>
        <span>{kickerRight}</span>
      </div>

      <div className="hb-track-top">
        <div className="hb-chapter-header">
          <h2 id={`${id}-heading`}>{heading}</h2>
          <p className="hb-prose">{intro}</p>
        </div>

        <div className="hb-progress-box" data-testid={`${id}-progress`}>
          <div className="hb-progress-meta">
            <span>{isId ? 'PROGRES CHECKLIST' : 'CHECKLIST PROGRESS'}</span>
            <strong>
              {progress.completed} / {progress.total} ({progress.percent}%)
            </strong>
          </div>
          <div className="hb-progress-bar" role="progressbar" aria-valuenow={progress.percent} aria-valuemin={0} aria-valuemax={100}>
            <div className="hb-progress-fill" style={{ width: `${progress.percent}%` }} />
          </div>
          <div className="hb-progress-foot">
            <span>
              {progress.completed === progress.total
                ? isId
                  ? 'Semua langkah selesai.'
                  : 'All steps completed.'
                : isId
                  ? 'Tersimpan otomatis di browser ini.'
                  : 'Saved automatically in this browser.'}
            </span>
            <button
              type="button"
              className="hb-reset-btn"
              onClick={onReset}
              disabled={progress.completed === 0}
            >
              <RotateCcw size={12} aria-hidden="true" />
              <span>{isId ? 'Reset' : 'Reset'}</span>
            </button>
          </div>
        </div>
      </div>

      <ol className="hb-step-list">
        {steps.map((step) => {
          const checked = Boolean(completedMap[step.id])
          const title = isId ? step.titleId : step.titleEn
          const narrative = isId ? step.narrativeId : step.narrativeEn
          const points = isId ? step.technicalPointsId : step.technicalPointsEn

          return (
            <li key={step.id} className={checked ? 'hb-step-card is-done' : 'hb-step-card'}>
              <div className="hb-step-check-col">
                <label className="hb-step-checkbox-label">
                  <input
                    type="checkbox"
                    checked={checked}
                    onChange={() => onToggle(step.id)}
                    aria-label={`${isId ? 'Tandai selesai langkah' : 'Mark complete step'} ${step.stepNumber}: ${title}`}
                  />
                  <span className="hb-step-num">{step.stepNumber}</span>
                </label>
              </div>

              <div className="hb-step-content">
                <div className="hb-step-head">
                  <h3>{title}</h3>
                  <span className="hb-step-status">
                    {checked ? (isId ? 'SELESAI' : 'DONE') : isId ? 'BELUM DICEK' : 'PENDING'}
                  </span>
                </div>

                <div className="hb-step-dual">
                  <div className="hb-step-narrative">
                    <span className="hb-layer-label">{isId ? 'NARASI SINGKAT' : 'IN PLAIN WORDS'}</span>
                    <p>{narrative}</p>
                  </div>

                  <div className="hb-step-tech">
                    <span className="hb-layer-label">{isId ? 'CHECKLIST TEKNIS' : 'TECHNICAL CHECKLIST'}</span>
                    <ul>
                      {points.map((pt) => (
                        <li key={pt}>{pt}</li>
                      ))}
                    </ul>
                  </div>
                </div>

                {step.snippet ? (
                  <div className="hb-snippet-box">
                    <div className="hb-snippet-head">
                      <span>{isId ? step.snippetLabelId : step.snippetLabelEn}</span>
                      <button
                        type="button"
                        className="hb-copy-btn"
                        onClick={() => void onCopy(step.snippet!, step.id)}
                      >
                        {copiedKey === step.id ? <Check size={12} /> : <Copy size={12} />}
                        <span>{copiedKey === step.id ? (isId ? 'Disalin' : 'Copied') : isId ? 'Salin' : 'Copy'}</span>
                      </button>
                    </div>
                    <pre>
                      <code>{step.snippet}</code>
                    </pre>
                  </div>
                ) : null}

                {step.actionHref ? (
                  <div className="hb-step-action">
                    <Link href={localizedPath(locale, step.actionHref)} className="text-link">
                      {isId ? step.actionLabelId : step.actionLabelEn}
                      <ArrowUpRight size={14} />
                    </Link>
                  </div>
                ) : null}
              </div>
            </li>
          )
        })}
      </ol>
    </section>
  )
}
