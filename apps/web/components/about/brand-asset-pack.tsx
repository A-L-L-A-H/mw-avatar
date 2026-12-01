'use client'

import { useEffect, useMemo, useState } from 'react'
import { Check, Copy, Download, Eye, Layers, X } from 'lucide-react'
import {
  BRAND_ASSET_MANIFEST,
  BRAND_COLOR_TOKENS,
  countAssetsByCategory,
  filterBrandAssets,
  type AssetCategory,
  type AssetProduct,
  type BrandAssetItem,
  type PreviewSurface,
} from '@/lib/about-handbook'
import type { Locale } from '@/lib/i18n'

export function BrandAssetPack({ locale }: { locale: Locale }) {
  const isId = locale === 'id'
  const [category, setCategory] = useState<AssetCategory>('all')
  const [product, setProduct] = useState<AssetProduct>('all')
  const [surface, setSurface] = useState<'auto' | PreviewSurface>('auto')
  const [inspected, setInspected] = useState<BrandAssetItem | null>(null)
  const [copiedId, setCopiedId] = useState<string | null>(null)
  const [failedImages, setFailedImages] = useState<Record<string, boolean>>({})

  const categoryCounts = useMemo(() => countAssetsByCategory(BRAND_ASSET_MANIFEST), [])
  const filteredAssets = useMemo(
    () => filterBrandAssets(BRAND_ASSET_MANIFEST, category, product),
    [category, product],
  )

  useEffect(() => {
    if (!inspected) return
    function onKeyDown(e: KeyboardEvent) {
      if (e.key === 'Escape') {
        setInspected(null)
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [inspected])

  async function handleCopyToken(text: string, id: string) {
    try {
      await navigator.clipboard.writeText(text)
      setCopiedId(id)
      window.setTimeout(() => setCopiedId((cur) => (cur === id ? null : cur)), 1800)
    } catch {
      // Clipboard blocked in restricted browser contexts
    }
  }

  const categoryOptions: { id: AssetCategory; label: string }[] = [
    { id: 'all', label: `${isId ? 'Semua' : 'All'} (${categoryCounts.all})` },
    { id: 'logos', label: `${isId ? 'Logo & Mark' : 'Logos & Marks'} (${categoryCounts.logos})` },
    { id: 'editorial', label: `${isId ? 'Art Risograph' : 'Editorial Art'} (${categoryCounts.editorial})` },
    { id: 'apps', label: `${isId ? 'Ikon Aplikasi' : 'App Icons'} (${categoryCounts.apps})` },
    { id: 'social', label: `${isId ? 'Social & OG' : 'Social & OG'} (${categoryCounts.social})` },
  ]

  const productOptions: { id: AssetProduct; label: string }[] = [
    { id: 'all', label: isId ? 'Semua Brand' : 'All Brands' },
    { id: 'avatar', label: 'AVATAR' },
    { id: 'radar', label: 'RADAR' },
    { id: 'e-isp', label: 'E-ISP' },
    { id: 'calo', label: 'CALO' },
  ]

  const surfaceOptions: { id: 'auto' | PreviewSurface; label: string }[] = [
    { id: 'auto', label: isId ? 'Otomatis' : 'Auto' },
    { id: 'paper', label: isId ? 'Kertas' : 'Paper' },
    { id: 'ink', label: isId ? 'Gelap' : 'Ink' },
    { id: 'alpha', label: isId ? 'Transparan' : 'Alpha' },
  ]

  return (
    <section id="asset-pack" className="hb-section section-pad" aria-labelledby="hb-assets-heading">
      <div className="section-kicker">
        <span>{isId ? '05 / IDENTITAS & PAKET ASET PNG' : '05 / BRAND IDENTITY & PNG ASSET PACK'}</span>
        <span>{isId ? 'INDUSTRIAL RISOGRAPH · SWISS 06°S' : 'INDUSTRIAL RISOGRAPH · SWISS 06°S'}</span>
      </div>

      <div className="hb-chapter-header">
        <h2 id="hb-assets-heading">
          {isId ? (
            <>
              BRAND KIT &amp; <em className="split-highlight">PAKET PNG</em> SIAP PAKAI.
            </>
          ) : (
            <>
              BRAND KIT &amp; READY-TO-USE <em className="split-highlight">PNG PACK</em>.
            </>
          )}
        </h2>
        <p className="hb-prose">
          {isId
            ? 'Semua logo Split-A transparan, lockup horizontal/persegi, 6 cetak risograph editorial, ikon aplikasi (AVATAR, RADAR, E-ISP, CALO), dan banner OpenGraph 1200×630 tersedia sebagai file PNG beresolusi penuh. Uji kontras di latar terang, gelap, atau transparan sebelum unduh.'
            : 'Every transparent Split-A logo mark, horizontal and stacked lockup, 6 industrial risograph editorial prints, launcher app icons (AVATAR, RADAR, E-ISP, CALO), and 1200×630 OpenGraph banners—ready as crisp downloadable PNG files.'}
        </p>
      </div>

      {/* Brand Color & Clear-Space Strip */}
      <div className="hb-tokens-grid" aria-label={isId ? 'Palet warna resmi AVATAR' : 'Official AVATAR color palette'}>
        {BRAND_COLOR_TOKENS.map((token) => (
          <button
            key={token.id}
            type="button"
            className="hb-color-card"
            onClick={() => void handleCopyToken(`${token.hex} (${token.cssVar})`, token.id)}
            aria-label={
              isId
                ? `Salin warna ${token.name} ${token.hex}`
                : `Copy color ${token.name} ${token.hex}`
            }
          >
            <div
              className="hb-color-swatch"
              style={{ backgroundColor: token.swatchBg, color: token.swatchFg }}
            >
              <span>{token.hex}</span>
              <span className="hb-color-copy">
                {copiedId === token.id ? <Check size={13} /> : <Copy size={13} />}
                {copiedId === token.id ? (isId ? 'Disalin' : 'Copied') : token.cssVar}
              </span>
            </div>
            <div className="hb-color-body">
              <strong>{token.name}</strong>
              <p>{isId ? token.roleId : token.roleEn}</p>
            </div>
          </button>
        ))}
      </div>

      {/* Interactive Filter & Surface Controls */}
      <div className="hb-asset-toolbar">
        <div className="hb-filter-group" role="group" aria-label={isId ? 'Filter kategori aset PNG' : 'Filter PNG asset category'}>
          {categoryOptions.map((opt) => (
            <button
              key={opt.id}
              type="button"
              className={category === opt.id ? 'hb-filter-btn is-active' : 'hb-filter-btn'}
              aria-pressed={category === opt.id}
              onClick={() => setCategory(opt.id)}
            >
              {opt.label}
            </button>
          ))}
        </div>

        <div className="hb-toolbar-right">
          <div className="hb-filter-group" role="group" aria-label={isId ? 'Filter produk' : 'Filter product'}>
            {productOptions.map((opt) => (
              <button
                key={opt.id}
                type="button"
                className={product === opt.id ? 'hb-filter-btn is-subtle is-active' : 'hb-filter-btn is-subtle'}
                aria-pressed={product === opt.id}
                onClick={() => setProduct(opt.id)}
              >
                {opt.label}
              </button>
            ))}
          </div>

          <div className="hb-surface-group" role="group" aria-label={isId ? 'Latar pratinjau PNG' : 'PNG preview surface'}>
            <span className="hb-surface-label">
              <Layers size={13} aria-hidden="true" />
            </span>
            {surfaceOptions.map((opt) => (
              <button
                key={opt.id}
                type="button"
                className={surface === opt.id ? 'hb-filter-btn is-active' : 'hb-filter-btn'}
                aria-pressed={surface === opt.id}
                onClick={() => setSurface(opt.id)}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* Results Count Meta (clean unboxed text) */}
      <div className="hb-asset-meta-line">
        <span>
          {isId
            ? `Menampilkan ${filteredAssets.length} dari ${BRAND_ASSET_MANIFEST.length} file PNG`
            : `Showing ${filteredAssets.length} of ${BRAND_ASSET_MANIFEST.length} PNG assets`}
        </span>
        <span aria-hidden="true">·</span>
        <span>
          {isId
            ? 'Geometri Split-A 22° · Tipografi Barlow Condensed / IBM Plex'
            : '22° Split-A Geometry · Barlow Condensed / IBM Plex Typography'}
        </span>
      </div>

      {/* Specimen Grid */}
      {filteredAssets.length === 0 ? (
        <div className="hb-empty-state">
          <p>
            {isId
              ? 'Tidak ada aset PNG yang cocok dengan kombinasi filter ini.'
              : 'No PNG assets match this filter combination.'}
          </p>
          <button
            type="button"
            className="button button-outline"
            onClick={() => {
              setCategory('all')
              setProduct('all')
            }}
          >
            {isId ? 'Tampilkan semua aset' : 'Reset filters'}
          </button>
        </div>
      ) : (
        <div className="hb-asset-grid" data-testid="brand-asset-grid">
          {filteredAssets.map((asset) => {
            const activeBackdrop = surface === 'auto' ? asset.defaultSurface : surface
            const isBroken = Boolean(failedImages[asset.id])
            return (
              <article key={asset.id} className="hb-asset-card">
                <div className={`hb-asset-stage is-${activeBackdrop} ${asset.aspectClass}`}>
                  {isBroken ? (
                    <div className="hb-asset-fallback">
                      <span>{asset.accession}</span>
                      <strong>{asset.filename}</strong>
                    </div>
                  ) : (
                    <img
                      src={asset.src}
                      alt={isId ? asset.titleId : asset.titleEn}
                      width={asset.width}
                      height={asset.height}
                      loading="lazy"
                      referrerPolicy="no-referrer"
                      className={asset.category === 'editorial' || asset.category === 'social' ? 'is-cover' : 'is-contain'}
                      onError={() => setFailedImages((prev) => ({ ...prev, [asset.id]: true }))}
                    />
                  )}
                </div>

                <div className="hb-asset-body">
                  <div className="hb-asset-accession">
                    <span>{asset.accession}</span>
                    <span aria-hidden="true">·</span>
                    <span>{asset.dimensions}</span>
                    <span aria-hidden="true">·</span>
                    <span>{asset.format}</span>
                  </div>
                  <h3>{isId ? asset.titleId : asset.titleEn}</h3>
                  <p>{isId ? asset.captionId : asset.captionEn}</p>
                </div>

                <div className="hb-asset-actions">
                  <a
                    href={asset.src}
                    download={asset.filename}
                    className="hb-dl-btn is-primary"
                    aria-label={`${isId ? 'Unduh PNG' : 'Download PNG'} ${isId ? asset.titleId : asset.titleEn}`}
                  >
                    <Download size={14} aria-hidden="true" />
                    <span>{isId ? 'Unduh PNG' : 'Download PNG'}</span>
                  </a>
                  <button
                    type="button"
                    className="hb-dl-btn"
                    onClick={() => setInspected(asset)}
                    aria-label={`${isId ? 'Detail' : 'Inspect'} ${isId ? asset.titleId : asset.titleEn}`}
                  >
                    <Eye size={14} aria-hidden="true" />
                    <span>{isId ? 'Detail' : 'Inspect'}</span>
                  </button>
                </div>
              </article>
            )
          })}
        </div>
      )}

      {/* Accession Detail Modal */}
      {inspected ? (
        <div
          className="hb-modal-backdrop"
          role="dialog"
          aria-modal="true"
          aria-labelledby="hb-modal-title"
          onClick={() => setInspected(null)}
        >
          <div className="hb-modal-box" onClick={(e) => e.stopPropagation()}>
            <div className="hb-modal-head">
              <div className="hb-asset-accession">
                <span>{inspected.accession}</span>
                <span aria-hidden="true">·</span>
                <span>{inspected.product.toUpperCase()}</span>
                <span aria-hidden="true">·</span>
                <span>{inspected.dimensions}</span>
              </div>
              <button
                type="button"
                className="hb-modal-close"
                onClick={() => setInspected(null)}
                aria-label={isId ? 'Tutup detail aset' : 'Close asset detail'}
              >
                <span>ESC</span>
                <X size={15} />
              </button>
            </div>

            <div className={`hb-modal-stage is-${surface === 'auto' ? inspected.defaultSurface : surface}`}>
              <img
                src={inspected.src}
                alt={isId ? inspected.titleId : inspected.titleEn}
                referrerPolicy="no-referrer"
              />
            </div>

            <div className="hb-modal-content">
              <h3 id="hb-modal-title">{isId ? inspected.titleId : inspected.titleEn}</h3>
              <p>{isId ? inspected.captionId : inspected.captionEn}</p>

              <dl className="hb-accession-dl">
                <div>
                  <dt>{isId ? 'Nama Berkas' : 'Filename'}</dt>
                  <dd>{inspected.filename}</dd>
                </div>
                <div>
                  <dt>{isId ? 'Resolusi' : 'Resolution'}</dt>
                  <dd>{inspected.dimensions}</dd>
                </div>
                <div>
                  <dt>{isId ? 'Format' : 'Format'}</dt>
                  <dd>{inspected.format}</dd>
                </div>
                <div>
                  <dt>{isId ? 'Panduan Pakai' : 'Usage Note'}</dt>
                  <dd>{isId ? inspected.usageId : inspected.usageEn}</dd>
                </div>
              </dl>

              <div className="hb-modal-actions">
                <a
                  href={inspected.src}
                  download={inspected.filename}
                  className="button button-dark"
                >
                  <Download size={15} />
                  <span>{isId ? 'Unduh Berkas PNG' : 'Download PNG File'}</span>
                </a>
                <button
                  type="button"
                  className="button button-outline"
                  onClick={() => void handleCopyToken(inspected.src, `modal-${inspected.id}`)}
                >
                  {copiedId === `modal-${inspected.id}` ? <Check size={15} /> : <Copy size={15} />}
                  <span>
                    {copiedId === `modal-${inspected.id}`
                      ? isId
                        ? 'Path Disalin'
                        : 'Path Copied'
                      : isId
                        ? 'Salin Path Publik'
                        : 'Copy Public Path'}
                  </span>
                </button>
              </div>
            </div>
          </div>
        </div>
      ) : null}
    </section>
  )
}
