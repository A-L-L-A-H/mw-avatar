'use client'

import Link from 'next/link'
import { ArrowUpRight, RotateCcw } from 'lucide-react'

export default function GlobalErrorBoundary({
  error,
  reset,
}: {
  error: Error & { digest?: string }
  reset: () => void
}) {
  return (
    <main id="main-content" className="not-found-page" role="alert">
      <div className="section-kicker">
        <span>FAULT · RUNTIME RECOVERY</span>
        <span>UTC+7 · 06°S</span>
      </div>

      <div className="not-found-grid">
        <div className="not-found-copy">
          <span className="mono-label">STATUS 500 · GANGGUAN SEMENTARA</span>
          <h1>
            KABEL KEGESEK.
            <br />
            MESIN KITA
            <br />
            <em className="split-highlight">RESET BENTAR.</em>
          </h1>
          <p>
            Ada gangguan tak terduga saat memuat halaman ini. Tidak ada data sensitif yang keluar — coba muat ulang rute ini atau balik ke beranda bengkel.
            <br />
            <span className="not-found-en">
              An unexpected runtime error occurred. Retry this view or head back to the workshop home.
            </span>
          </p>
          {error.digest ? (
            <p className="mono-label">DIGEST · {error.digest}</p>
          ) : null}
          <div className="not-found-actions">
            <button type="button" className="button button-dark" onClick={() => reset()}>
              <RotateCcw size={15} />
              Coba Muat Ulang / Retry
            </button>
            <Link className="text-link" href="/id">
              Beranda (ID)
              <ArrowUpRight size={15} />
            </Link>
            <Link className="text-link" href="/en">
              Home (EN)
              <ArrowUpRight size={15} />
            </Link>
          </div>
        </div>

        <figure className="split-monolith" aria-hidden="true">
          <div className="split-monolith-head">
            <span>FLT—500</span>
            <span>SAFE FALLBACK</span>
          </div>
          <div className="split-monolith-frame">
            <svg viewBox="0 0 220 220" fill="none">
              <line x1="20" y1="186" x2="200" y2="186" stroke="currentColor" strokeOpacity="0.16" strokeWidth="1" />
              <line x1="20" y1="34" x2="200" y2="34" stroke="currentColor" strokeOpacity="0.16" strokeWidth="1" />
              <path d="M36 186 L104 34 H136 L68 186 H36 Z" fill="currentColor" opacity="0.28" />
              <path d="M114 34 H148 L194 186 H160 L114 34 Z" fill="currentColor" opacity="0.28" />
              <path d="M68 126 H166 V154 H56 L68 126 Z" fill="#CE1126" />
            </svg>
          </div>
          <figcaption className="split-monolith-foot">
            <span>AVATAR · FAIL-SAFE</span>
            <span>22° SPLIT</span>
          </figcaption>
        </figure>
      </div>
    </main>
  )
}
