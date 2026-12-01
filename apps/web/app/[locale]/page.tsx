import type { Metadata } from 'next'
import Image from 'next/image'
import { notFound } from 'next/navigation'
import Link from 'next/link'
import { ArrowUpRight } from 'lucide-react'
import { AvatarSectionKicker } from '@avatar/ui'
import { KineticPrincipleRibbon, LivingHeroHeadline } from '@/components/brand/avatar-motion'
import { RadarSchematic, SplitAMonolith, WorkshopPlate } from '@/components/brand/split-a-graphics'
import { locales, localizedPath, messages, type Locale } from '@/lib/i18n'

export function generateStaticParams() { return locales.map((locale) => ({ locale })) }
export async function generateMetadata({ params }: { params: Promise<{ locale: string }> }): Promise<Metadata> {
  const { locale: rawLocale } = await params
  const locale = rawLocale === 'id' ? 'id' : 'en'
  const title = locale === 'id' ? 'AVATAR — Agak Nakal, Kerja Kelar' : 'AVATAR — A Little Rogue, Built To Deliver'
  const description = locale === 'id'
    ? 'Warung oprek independen dari 06°S. Jaringan, server sendiri, app, otomasi, dan kasus nyeleneh lainnya — santai di gaya, bersih di niat.'
    : 'Independent workshop from 06°S. Networks, private servers, custom software, automation, and odd jobs — cheeky in style, clean hands in the work.'
  return {
    title: { absolute: title }, description,
    alternates: { canonical: `/${locale}`, languages: { en: '/en', id: '/id', 'x-default': '/en' } },
    openGraph: { title, description, url: `/${locale}`, locale: locale === 'id' ? 'id_ID' : 'en_US', alternateLocale: locale === 'id' ? ['en_US'] : ['id_ID'], siteName: 'AVATAR', type: 'website' },
    twitter: { card: 'summary', title, description },
  }
}

export default async function HomePage({ params }: { params: Promise<{ locale: string }> }) {
  const { locale: rawLocale } = await params
  if (!locales.includes(rawLocale as Locale)) notFound()
  const locale = rawLocale as Locale
  const t = messages[locale].home
  const serviceRoutes = ['services/connect', 'services/host', 'services/build', 'services/run']

  return (
    <main id="main-content">
      <section className={locale === 'id' ? 'hero hero-id' : 'hero'}>
        <div className="hero-meta">
          <span>{t.eyebrow}</span>
          <span>{messages[locale].open}</span>
        </div>
        <div className="hero-main">
          <LivingHeroHeadline lines={t.headline} />
          <SplitAMonolith locale={locale} />
        </div>
        <div className="hero-bottom">
          <p>{t.sub}</p>
          <div className="hero-actions">
            <Link className="button button-dark" href={localizedPath(locale, 'products')}>
              {t.see}<ArrowUpRight size={17} />
            </Link>
            <Link className="text-link" href={localizedPath(locale, 'contact')}>
              {t.weird}<ArrowUpRight size={16} />
            </Link>
          </div>
        </div>
      </section>

      <KineticPrincipleRibbon
        items={[t.ticker, t.ticker2, t.ticker3, t.ticker4, t.ticker5]}
        ariaLabel={t.tickerAria}
      />

      <section className="manifesto section-pad">
        <AvatarSectionKicker left={t.manifestoKicker} right="NO. 001—004" />
        <div className="manifesto-grid">
          <h2>
            {t.manifesto[0]}<br />
            {t.manifesto[1]}<br />
            <em>{t.manifesto[2]}</em><span className="merah-dot">.</span>
          </h2>
          <div className="manifesto-copy">
            <p>{t.manifestoCopy[0]}</p>
            <p>{t.manifestoCopy[1]}</p>
            <p>{t.manifestoCopy[2]}</p>
            <p className="small-copy">{t.manifestoCopy[3]}</p>
          </div>
        </div>
        <div className="manifesto-mark">
          <span>{locale === 'id' ? 'AVATAR · WARUNG OPREK 06°S' : 'AVATAR · INDEPENDENT WORKSHOP 06°S'}</span>
          <span>{locale === 'id' ? 'NAKAL DI GAYA · ADEM DI HATI' : 'ROGUE IN STYLE · CALM AT HEART'}</span>
        </div>
      </section>

      <section className="services-section section-pad">
        <AvatarSectionKicker
          left={t.serviceKicker}
          right={locale === 'id' ? 'MAU DIBIKIN? DIBENERIN? ATAU DIBIKIN WARAS?' : 'NEED IT BUILT? FIXED? MADE SANE?'}
        />
        <div className="services-heading">
          <h2>{t.serviceTitle[0]}<br /><span>{t.serviceTitle[1]}</span></h2>
          <p>{t.serviceIntro}</p>
        </div>
        <div className="service-list">
          {serviceRoutes.map((route, index) => (
            <Link href={localizedPath(locale, route)} className="service-row" key={route}>
              <span className="service-num">0{index + 1}</span>
              <span className="service-name">
                {['CONNECT', 'HOST', 'BUILD', 'RUN'][index]}
                <small>{t.categories[index]}</small>
              </span>
              <span className="service-description">{t.serviceBlurbs[index]}</span>
              <ArrowUpRight className="service-arrow" size={22} />
            </Link>
          ))}
        </div>
        <Link className="text-link service-more" href={localizedPath(locale, 'services')}>
          {t.seeServices}<ArrowUpRight size={16} />
        </Link>
      </section>

      <section className="product-section section-pad">
        <AvatarSectionKicker left={t.productKicker} right="FILE 001" />
        <div className="product-layout">
          <div className="product-copy">
            <p className="mono-label">{t.productEyebrow}</p>
            <h2>
              {t.productTitle[0]}<br />
              {t.productTitle[1]}<br />
              {t.productTitle[2]}<br />
              <span>{t.productTitle[3]}</span>
            </h2>
            <p>{t.productIntro}</p>
            <Link className="button button-dark" href={localizedPath(locale, 'products/radar')}>
              {t.meetRadar}<ArrowUpRight size={17} />
            </Link>
          </div>
          <RadarSchematic locale={locale} />
        </div>
        <div className="home-companions-grid">
          <div className="home-eisp-companion">
            <div className="home-companion-art">
              <Image
                src="/brand/pack/art-eisp-billing-4x3.png"
                alt={locale === 'id' ? 'Ilustrasi risograph E-ISP Billing Portabel di atas RADAR' : 'E-ISP Portable ISP Billing risograph artwork'}
                width={640}
                height={480}
                referrerPolicy="no-referrer"
              />
              <span className="home-companion-plate">PLATE 002 · E-ISP × RADAR</span>
            </div>
            <div className="home-eisp-companion-copy">
              <span className="mono-label is-merah">
                {locale === 'id' ? 'FILE 002 · MANDIRI · BUTUH RADAR' : 'FILE 002 · STANDALONE · REQUIRES RADAR'}
              </span>
              <h3>
                {locale === 'id'
                  ? 'E-ISP — Billing ISP Portabel di atas RADAR.'
                  : 'E-ISP — Portable ISP Billing riding on RADAR.'}
              </h3>
              <p>
                {locale === 'id'
                  ? 'Baca akun PPPoE & Hotspot MikroTik via RADAR, terbitkan QRIS lunas auto-buka isolir, dan eksekusi kapan saja.'
                  : 'Pull MikroTik PPPoE & Hotspot clients via RADAR, issue QRIS bills with auto-restore, and execute anytime.'}
              </p>
            </div>
            <div className="home-eisp-companion-actions">
              <Link className="button button-dark" href={localizedPath(locale, 'products/e-isp')}>
                {locale === 'id' ? 'Bongkar E-ISP' : 'Explore E-ISP'}<ArrowUpRight size={16} />
              </Link>
              <Link className="text-link" href={localizedPath(locale, 'products/e-isp#workbench')}>
                {locale === 'id' ? 'Simulator QRIS' : 'QRIS Simulator'}<ArrowUpRight size={15} />
              </Link>
            </div>
          </div>

          <div className="home-eisp-companion">
            <div className="home-companion-art">
              <Image
                src="/brand/pack/art-calo-moe-switchboard-4x3.png"
                alt={locale === 'id' ? 'Ilustrasi risograph AVATAR CALO Switchboard MoE' : 'AVATAR CALO MoE switchboard risograph artwork'}
                width={640}
                height={480}
                referrerPolicy="no-referrer"
              />
              <span className="home-companion-plate">PLATE 003 · CALO MoE</span>
            </div>
            <div className="home-eisp-companion-copy">
              <span className="mono-label is-merah">
                {locale === 'id' ? 'FILE 003 · LAYANAN AI PUBLIK MoE' : 'FILE 003 · PUBLIC MoE AI SERVICE'}
              </span>
              <h3>
                {locale === 'id'
                  ? 'CALO — Layanan Model AI Publik 5 Persona MoE.'
                  : 'CALO — Public MoE AI Service with 5 Specialist Personas.'}
              </h3>
              <p>
                {locale === 'id'
                  ? 'Panggil calo-kilat, dukun-kode, sampai penipu-halu lewat web & API OpenAI-compatible—tanpa instal app lokal, gratis 6 RPM.'
                  : 'Call calo-kilat, dukun-kode, or penipu-halu via web & OpenAI-compatible API—no local app needed, free 6 RPM keys.'}
              </p>
            </div>
            <div className="home-eisp-companion-actions">
              <Link className="button button-dark" href={localizedPath(locale, 'products/calo')}>
                {locale === 'id' ? 'Bongkar CALO' : 'Explore CALO'}<ArrowUpRight size={16} />
              </Link>
              <Link className="text-link" href={localizedPath(locale, 'products/calo#playground')}>
                {locale === 'id' ? 'Coba Playground' : 'Live Playground'}<ArrowUpRight size={15} />
              </Link>
            </div>
          </div>
        </div>
        <div className="product-bottom">
          <span>{locale === 'id' ? 'JALAN DI TEMPAT LO · NGGAK KEPO PRIVASI · BUATAN SINI' : 'RUNS ON YOUR GEAR · ZERO SNOOPING · MADE AT 06°S'}</span>
          <Link href={localizedPath(locale, 'products')}>{t.see}<ArrowUpRight size={15} /></Link>
        </div>
      </section>

      <section className="workshop-section section-pad">
        <AvatarSectionKicker
          left={t.workshopKicker}
          right={locale === 'id' ? 'STATUS: KOPI PANAS, IDE LIAR' : 'STATUS: HOT COFFEE, WILD IDEAS'}
        />
        <div className="workshop-grid">
          <div className="workshop-copy">
            <p className="mono-label">{locale === 'id' ? 'CORETAN DARI MEJA OPREK' : 'NOTES FROM THE BENCH'}</p>
            <h2>
              {t.workshopTitle[0]}<br />
              {t.workshopTitle[1]}<br />
              <em className="split-highlight">{t.workshopTitle[2]}</em>
            </h2>
            <p>{t.workshopCopy}</p>
            <Link className="text-link" href={localizedPath(locale, 'workshop')}>
              {t.workshopLink}<ArrowUpRight size={16} />
            </Link>
          </div>
          <WorkshopPlate locale={locale} />
        </div>
        <div className="home-handbook-strip">
          <div className="home-handbook-copy">
            <span className="mono-label">
              {locale === 'id' ? 'BUKU PANDUAN · ONBOARDING & PAKET PNG' : 'HANDBOOK · ONBOARDING & PNG PACK'}
            </span>
            <p>
              {locale === 'id'
                ? 'Baru pertama mampir? Baca narasi lengkap AVATAR, checklist onboarding user hingga admin RBAC, dan unduh 19 aset PNG logo serta ilustrasi Risograph resmi.'
                : 'First time at the bench? Read the full AVATAR narrative, run the interactive user-to-admin onboarding checklist, and download all 19 official PNG brand & Risograph assets.'}
            </p>
          </div>
          <div className="home-handbook-actions">
            <Link className="button button-dark" href={localizedPath(locale, 'about')}>
              {locale === 'id' ? 'Buka Handbook AVATAR' : 'Open AVATAR Handbook'}<ArrowUpRight size={16} />
            </Link>
            <Link className="text-link" href={localizedPath(locale, 'about#asset-pack')}>
              {locale === 'id' ? 'Paket Aset PNG (19)' : 'PNG Asset Pack (19)'}<ArrowUpRight size={15} />
            </Link>
          </div>
        </div>
      </section>

      <section className="closing-cta">
        <AvatarSectionKicker
          left={t.closingKicker}
          right={locale === 'id' ? 'BRIEF-NYA BOLEH NYELENEH' : 'THE BRIEF CAN BE WEIRD'}
        />
        <h2>{t.closingTitle[0]}<br />{t.closingTitle[1]} <span>{t.closingTitle[2]}</span></h2>
        <div className="closing-bottom">
          <p>{t.closingCopy}</p>
          <Link className="button button-merah" href={localizedPath(locale, 'contact')}>
            {t.closingCta}<ArrowUpRight size={17} />
          </Link>
        </div>
      </section>
    </main>
  )
}
