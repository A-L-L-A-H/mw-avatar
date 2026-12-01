'use client'

import { AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { usePathname } from 'next/navigation'
import { useEffect, useRef, useState } from 'react'
import { AvatarMark } from '@/components/brand/avatar-logo'

const INTRO_BEATS = {
  id: [
    { step: '01', word: 'NYALAIN', note: 'KOPI PANAS · 06°S' },
    { step: '02', word: 'BONGKAR', note: 'NAKAL TAPI BERADAB' },
    { step: '03', word: 'GAS.', note: 'A-L-L-A-H.COM X AVATAR.NET.ID' },
  ],
  en: [
    { step: '01', word: 'SPARK', note: 'HOT COFFEE · 06°S' },
    { step: '02', word: 'BREAK', note: 'ROGUE STYLE · CLEAN HANDS' },
    { step: '03', word: 'SHIP.', note: 'A-L-L-A-H.COM X AVATAR.NET.ID' },
  ],
} as const

/**
 * Custom mechanical 22-degree Split-A shutter loader (zero generic spinning rings).
 * Alternates Sang Saka Merah, Perak Kapur, and Obsidian bars like a kinetic print stamp.
 */
export function AvatarSplitSpinner({
  size = 18,
  label = 'Loading',
}: {
  size?: number
  label?: string
}) {
  return (
    <span
      className="avatar-split-spinner"
      role="status"
      aria-label={label}
      style={{ '--spinner-size': `${size}px` } as React.CSSProperties}
    >
      <span className="avatar-spinner-bar is-merah" aria-hidden="true" />
      <span className="avatar-spinner-bar is-perak" aria-hidden="true" />
      <span className="avatar-spinner-bar is-merah-alt" aria-hidden="true" />
    </span>
  )
}

/**
 * First-visit Split-A Kinetic Shutter Preloader + Route Slash Transition Curtain.
 * Deliberately fast, sharp, tactile, and punk-editorial — zero sluggish AI progress bars.
 */
export function AvatarStageMotion({ children }: { children: React.ReactNode }) {
  const pathname = usePathname() || '/id'
  const locale = pathname.startsWith('/en') ? 'en' : 'id'
  const beats = INTRO_BEATS[locale]
  const reducedMotion = useReducedMotion()

  const [introState, setIntroState] = useState<'idle' | 'playing' | 'exiting' | 'done'>('idle')
  const [beatIndex, setBeatIndex] = useState(0)
  const [slashCount, setSlashCount] = useState(0)
  const [slashActive, setSlashActive] = useState(false)
  const prevPathRef = useRef<string | null>(null)

  // First-entry kinetic shutter preloader (once per tab session, skippable with ?autostart=1, replayable with ?intro=1)
  useEffect(() => {
    if (reducedMotion) {
      setIntroState('done')
      return
    }
    const params = new URLSearchParams(window.location.search)
    const forceIntro = params.get('intro') === '1'
    const skipIntro = params.get('autostart') === '1'
    const alreadySeen = window.sessionStorage.getItem('avatar_shutter_seen') === '1'

    if (skipIntro || (alreadySeen && !forceIntro)) {
      setIntroState('done')
      return
    }

    window.sessionStorage.setItem('avatar_shutter_seen', '1')
    setIntroState('playing')
    setBeatIndex(0)

    const t1 = window.setTimeout(() => setBeatIndex(1), 190)
    const t2 = window.setTimeout(() => setBeatIndex(2), 390)
    const t3 = window.setTimeout(() => setIntroState('exiting'), 590)
    const t4 = window.setTimeout(() => setIntroState('done'), 940)

    function onSkipKey(e: KeyboardEvent) {
      if (e.key === 'Escape' || e.key === ' ' || e.key === 'Enter') {
        setIntroState('done')
      }
    }
    window.addEventListener('keydown', onSkipKey)

    return () => {
      window.clearTimeout(t1)
      window.clearTimeout(t2)
      window.clearTimeout(t3)
      window.clearTimeout(t4)
      window.removeEventListener('keydown', onSkipKey)
    }
  }, [reducedMotion])

  // Snappy 22-degree diagonal slash transition on every route change
  useEffect(() => {
    if (prevPathRef.current === null) {
      prevPathRef.current = pathname
      return
    }
    if (prevPathRef.current === pathname) return
    prevPathRef.current = pathname

    if (reducedMotion) return

    setSlashCount((c) => c + 1)
    setSlashActive(true)
    const done = window.setTimeout(() => setSlashActive(false), 380)
    return () => window.clearTimeout(done)
  }, [pathname, reducedMotion])

  const currentBeat = beats[beatIndex]

  return (
    <>
      {/* Wild First-Entry Split-Shutter Curtain (click or ESC skips immediately) */}
      <AnimatePresence>
        {(introState === 'playing' || introState === 'exiting') && (
          <motion.div
            key="avatar-preloader"
            className="avatar-shutter-overlay"
            data-state={introState}
            aria-hidden="true"
            onClick={() => setIntroState('done')}
            initial={{ opacity: 1 }}
            exit={{ opacity: 0, transition: { duration: 0.1 } }}
          >
            {/* Top Merah Blade */}
            <motion.div
              className="avatar-shutter-blade avatar-shutter-top"
              initial={{ y: '0%' }}
              animate={introState === 'exiting' ? { y: '-104%' } : { y: '0%' }}
              transition={{ duration: 0.54, ease: [0.85, 0, 0.15, 1] }}
            >
              <div className="avatar-shutter-meta">
                <span>AVATAR.NET.ID</span>
                <span>06°S · WIB</span>
              </div>
            </motion.div>

            {/* Bottom Obsidian & Perak-Putih Blade */}
            <motion.div
              className="avatar-shutter-blade avatar-shutter-bottom"
              initial={{ y: '0%' }}
              animate={introState === 'exiting' ? { y: '104%' } : { y: '0%' }}
              transition={{ duration: 0.54, ease: [0.85, 0, 0.15, 1] }}
            >
              <div className="avatar-shutter-foot">
                <span>{currentBeat.note}</span>
                <span>22° SPLIT SHUTTER</span>
              </div>
            </motion.div>

            {/* Center Kinetic Split-A Stamp & Horizon Slash */}
            <motion.div
              className="avatar-shutter-core"
              initial={{ scale: 0.94, opacity: 0 }}
              animate={
                introState === 'exiting'
                  ? { scale: 1.08, opacity: 0 }
                  : { scale: 1, opacity: 1 }
              }
              transition={{ duration: 0.24, ease: [0.16, 1, 0.3, 1] }}
            >
              <div className="avatar-shutter-stamp">
                <motion.div
                  key={`mark-${beatIndex}`}
                  initial={{ rotate: -6, scale: 0.92 }}
                  animate={{ rotate: 0, scale: 1 }}
                  transition={{ type: 'spring', stiffness: 520, damping: 24 }}
                >
                  <AvatarMark size={64} reversed />
                </motion.div>
                <div className="avatar-shutter-wording">
                  <span className="avatar-shutter-step">{currentBeat.step} / 03</span>
                  <motion.strong
                    key={`word-${beatIndex}`}
                    initial={{ y: 12, opacity: 0 }}
                    animate={{ y: 0, opacity: 1 }}
                    transition={{ duration: 0.16, ease: [0.16, 1, 0.3, 1] }}
                  >
                    {currentBeat.word}
                  </motion.strong>
                </div>
              </div>
              <div className="avatar-shutter-rail">
                <motion.div
                  className="avatar-shutter-rail-fill"
                  initial={{ scaleX: 0.08 }}
                  animate={{ scaleX: beatIndex === 0 ? 0.34 : beatIndex === 1 ? 0.72 : 1 }}
                  transition={{ duration: 0.26, ease: [0.22, 1, 0.36, 1] }}
                />
              </div>
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Snappy 22° Route Slash Transition Bar */}
      <AnimatePresence>
        {slashActive && (
          <motion.div
            key={`slash-${slashCount}`}
            className="avatar-route-slash"
            aria-hidden="true"
            initial={{ x: '-115%', skewX: -22 }}
            animate={{ x: '115%', skewX: -22 }}
            exit={{ opacity: 0 }}
            transition={{ duration: 0.4, ease: [0.76, 0, 0.24, 1] }}
          >
            <span className="avatar-route-slash-merah" />
            <span className="avatar-route-slash-perak" />
          </motion.div>
        )}
      </AnimatePresence>

      {/* Living Route Entry Wrapper */}
      <motion.div
        key={pathname}
        initial={reducedMotion ? false : { opacity: 0.92, y: 8 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.26, ease: [0.16, 1, 0.3, 1] }}
      >
        {children}
      </motion.div>
    </>
  )
}

/**
 * Staggered kinetic poster headline for the Home Hero (compositor-only transforms).
 */
export function LivingHeroHeadline({
  lines,
}: {
  lines: readonly string[]
}) {
  const reducedMotion = useReducedMotion()
  return (
    <h1>
      {lines.map((line, index) => (
        <span key={line} className="hero-line-mask">
          <motion.span
            className={index === lines.length - 1 ? 'hero-line-inner hero-last' : 'hero-line-inner'}
            initial={reducedMotion ? false : { y: '105%', opacity: 0 }}
            animate={{ y: '0%', opacity: 1 }}
            transition={{
              duration: 0.44,
              delay: 0.05 + index * 0.075,
              ease: [0.16, 1, 0.3, 1],
            }}
          >
            {line}
          </motion.span>
        </span>
      ))}
    </h1>
  )
}

/**
 * Living kinetic Merah Putih marquee band — smooth, punk-editorial, pauses on hover,
 * respects prefers-reduced-motion.
 */
export function KineticPrincipleRibbon({
  items,
  ariaLabel,
}: {
  items: readonly string[]
  ariaLabel: string
}) {
  return (
    <div className="principle-band principle-marquee" aria-label={ariaLabel}>
      <div className="principle-track">
        {[0, 1].map((dup) => (
          <div className="principle-group" aria-hidden={dup === 1 || undefined} key={dup}>
            {items.map((item, idx) => (
              <span className="principle-item" key={`${dup}-${idx}`}>
                <span>{item}</span>
                <i className="split-slash" aria-hidden="true" />
              </span>
            ))}
          </div>
        ))}
      </div>
    </div>
  )
}
