import type { Metadata } from 'next'
import Link from 'next/link'
import { notFound } from 'next/navigation'
import { Suspense } from 'react'
import { ArrowUpRight } from 'lucide-react'
import { AvatarSectionKicker } from '@avatar/ui'
import { ContactForm } from '@/components/site-shell'
import { RadarWorkbench } from '@/components/radar-workbench'
import { EispWorkbench } from '@/components/eisp-workbench'
import { CaloPlayground } from '@/components/calo-playground'
import { AboutHandbookView } from '@/components/about/about-handbook-view'
import { IdentitySpecimen } from '@/components/brand/identity-specimen'
import { CaloSchematic, EispSchematic, RadarSchematic } from '@/components/brand/split-a-graphics'
import { KineticPrincipleRibbon } from '@/components/brand/avatar-motion'
import { localizedPath, messages, type Locale } from '@/lib/i18n'

const routes = ['products','products/radar','products/e-isp','products/calo','services','services/connect','services/host','services/build','services/run','workshop','about','contact','brand-studies']
const pageTitles: Record<string, Record<Locale, string>> = {
  products:{en:'Products',id:'Produk'}, 'products/radar':{en:'RADAR — Network Analytics',id:'RADAR — Analitik Jaringan'}, 'products/e-isp':{en:'E-ISP — Portable ISP Billing (Powered by RADAR)',id:'E-ISP — Billing ISP Portabel (Butuh RADAR)'}, 'products/calo':{en:'CALO — Public MoE AI Router & Specialist Personas',id:'CALO — Layanan Model AI Publik MoE'}, services:{en:'Services',id:'Layanan'}, 'services/connect':{en:'CONNECT',id:'CONNECT'}, 'services/host':{en:'HOST',id:'HOST'}, 'services/build':{en:'BUILD',id:'BUILD'}, 'services/run':{en:'RUN',id:'RUN'}, workshop:{en:'Workshop',id:'Lokakarya'}, about:{en:'About, Onboarding & PNG Brand Pack',id:'Tentang, Onboarding & Paket PNG'}, contact:{en:'Contact',id:'Kontak'}, 'brand-studies':{en:'Brand Studies',id:'Studi Identitas'},
}
export function generateStaticParams(){ return ['en','id'].flatMap(locale => routes.map(path => ({locale,slug:path.split('/')}))) }
export async function generateMetadata({params}:{params:Promise<{locale:string;slug:string[]}>}):Promise<Metadata>{
  const {locale:raw,slug}=await params
  const locale=(raw==='id'?'id':'en') as Locale
  const path=slug.join('/')
  const title=pageTitles[path]?.[locale]||(locale==='id'?'Lokakarya Sistem Independen':'Independent Systems Workshop')
  const description=path==='about'
    ? (locale==='id'
      ? 'Narasi lengkap AVATAR, peta ekosistem RADAR/E-ISP/CALO MoE, panduan onboarding user hingga admin, serta paket aset PNG logo & risograph siap unduh.'
      : 'Complete AVATAR narrative, RADAR/E-ISP/CALO MoE ecosystem map, interactive user-to-admin onboarding handbook, and downloadable PNG brand & risograph asset pack.')
    : (locale==='id'
      ? 'Jelajahi layanan dan produk AVATAR: jaringan, server, perangkat lunak, otomasi, dan dukungan sistem yang praktis.'
      : 'Explore AVATAR services and products: networking, servers, software, automation, and practical systems support.')
  const canonical=`/${locale}/${path}`
  return {
    title, description,
    alternates:{canonical,languages:{en:`/en/${path}`,id:`/id/${path}`,'x-default':`/en/${path}`}},
    openGraph:{title,description,url:canonical,locale:locale==='id'?'id_ID':'en_US',alternateLocale:locale==='id'?['en_US']:['id_ID'],siteName:'AVATAR',type:'website'},
    twitter:{card:'summary',title,description},
  }
}

export default async function ContentPage({params}:{params:Promise<{locale:string;slug:string[]}>}) {
  const {locale:rawLocale,slug}=await params
  if(rawLocale!=='en'&&rawLocale!=='id') notFound()
  const locale=rawLocale as Locale, t=messages[locale], path=slug.join('/')
  if(!routes.includes(path))notFound()
  if(path==='contact')return <ContactPage locale={locale}/>
  if(path==='brand-studies')return <BrandStudies locale={locale}/>
  if(path==='services')return <ServicesPage locale={locale}/>
  if(path.startsWith('services/'))return <ServicePage locale={locale} serviceKey={slug[1] as keyof typeof t.servicesData}/>
  if(path==='products')return <ProductsPage locale={locale}/>
  if(path==='products/radar')return <RadarPage locale={locale}/>
  if(path==='products/e-isp')return <EispPage locale={locale}/>
  if(path==='products/calo')return <CaloPage locale={locale}/>
  if(path==='workshop')return <WorkshopPage locale={locale}/>
  return <AboutPage locale={locale}/>
}

function PageIntro({locale,index,label,title,description,dark=false}:{locale:Locale;index:string;label:string;title:readonly string[];description:string;dark?:boolean}){
  return (
    <section className={`page-intro ${dark ? 'page-intro-dark' : ''}`}>
      <AvatarSectionKicker
        left={`${index} · ${label}`}
        right={locale === 'id' ? 'AVATAR · LOKAKARYA SISTEM INDEPENDEN' : 'AVATAR · INDEPENDENT SYSTEMS WORKSHOP'}
      />
      <h1>
        {title.map((line, i) => (
          <span key={line}>
            {i > 0 && <br />}
            {i === title.length - 1 ? <em className={dark ? undefined : 'split-highlight'}>{line}</em> : line}
          </span>
        ))}
      </h1>
      <p>{description}</p>
    </section>
  )
}

function ProductsPage({locale}:{locale:Locale}){
  const t = messages[locale].pages.products
  return (
    <main id="main-content">
      <PageIntro locale={locale} index="01" label={t.label} title={t.title} description={t.desc} />
      <section className="catalog-feature section-pad">
        <div className="catalog-copy">
          <span className="mono-label">
            {locale === 'id' ? 'PRODUK 001 · TERSEDIA' : 'PRODUCT 001 · AVAILABLE'}
          </span>
          <h2>RADAR<span className="merah-dot">.</span></h2>
          <p className="catalog-category">{t.category}</p>
          <p>{t.para}</p>
          <Link className="button button-dark" href={localizedPath(locale, 'products/radar')}>
            {t.action}<ArrowUpRight size={17} />
          </Link>
        </div>
        <RadarSchematic locale={locale} large />
      </section>

      <section className="catalog-feature catalog-feature-alt section-pad">
        <div className="catalog-copy">
          <span className="mono-label is-merah">{t.eispKicker}</span>
          <h2>E-ISP<span className="merah-dot">.</span></h2>
          <p className="catalog-category">{t.eispCategory}</p>
          <p>{t.eispPara}</p>
          <div className="catalog-actions">
            <Link className="button button-dark" href={localizedPath(locale, 'products/e-isp')}>
              {t.eispAction}<ArrowUpRight size={17} />
            </Link>
            <Link className="text-link" href={localizedPath(locale, 'products/e-isp#workbench')}>
              {locale === 'id' ? 'Coba simulator QRIS' : 'Try QRIS simulator'}<ArrowUpRight size={15} />
            </Link>
          </div>
        </div>
        <EispSchematic locale={locale} large />
      </section>

      <section className="catalog-bundle-strip">
        <div className="catalog-bundle-copy">
          <span className="mono-label">{t.bundleKicker}</span>
          <h3>{t.bundleTitle}</h3>
          <p>{t.bundleCopy}</p>
        </div>
        <div className="catalog-bundle-actions">
          <Link className="button button-light" href={localizedPath(locale, 'contact?topic=e-isp')}>
            {t.bundleAction}<ArrowUpRight size={17} />
          </Link>
        </div>
      </section>

      <section className="catalog-feature section-pad">
        <div className="catalog-copy">
          <span className="mono-label is-merah">{t.caloKicker}</span>
          <h2>CALO<span className="merah-dot">.</span></h2>
          <p className="catalog-category">{t.caloCategory}</p>
          <p>{t.caloPara}</p>
          <div className="catalog-actions">
            <Link className="button button-dark" href={localizedPath(locale, 'products/calo')}>
              {t.caloAction}<ArrowUpRight size={17} />
            </Link>
            <Link className="text-link" href={localizedPath(locale, 'products/calo#playground')}>
              {locale === 'id' ? 'Coba live playground' : 'Try live playground'}<ArrowUpRight size={15} />
            </Link>
          </div>
        </div>
        <CaloSchematic locale={locale} large />
      </section>

      <section className="catalog-note">
        <span>{t.slot}</span>
        <p>{t.slotCopy}</p>
        <span>{t.notYet}</span>
      </section>
    </main>
  )
}

function RadarPage({locale}:{locale:Locale}){
  const t = messages[locale].pages.radar
  return (
    <main id="main-content" className="radar-page">
      <PageIntro locale={locale} index="01" label={t.label} title={t.title} description={t.desc} dark />
      <section className="radar-overview section-pad">
        <div>
          <span className="mono-label">{t.eyebrow}</span>
          <h2>{t.headline}</h2>
          {t.paragraphs.map((paragraph) => <p key={paragraph}>{paragraph}</p>)}
        </div>
        <RadarSchematic locale={locale} large />
      </section>
      <section className="radar-capabilities section-pad">
        <AvatarSectionKicker
          left={locale === 'id' ? 'KEMAMPUAN · SINYAL YANG TERPANTAU' : 'CAPABILITIES · OBSERVABLE SIGNALS'}
          right={locale === 'id' ? 'TANPA SULAP. TANPA NGINTIP.' : 'NO MAGIC. NO SNOOPING.'}
        />
        <div className="capability-grid">
          {t.capabilities.map((item, i) => (
            <div key={item}><span>0{i + 1}</span><p>{item}</p></div>
          ))}
        </div>
        <div className="deployment-strip">
          <span>{locale === 'id' ? 'DEPLOYMENT' : 'DEPLOYMENT'}</span>
          <b>LOCAL DESKTOP</b><b>SELF-HOSTED VPS</b><b>OFFLINE-FIRST</b><b>GO-POWERED ENGINE</b>
        </div>
      </section>
      <RadarWorkbench locale={locale} />
      <section className="catalog-bundle-strip">
        <div className="catalog-bundle-copy">
          <span className="mono-label">
            {locale === 'id' ? 'BUTUH BILLING ISP DI ATAS RADAR?' : 'NEED PORTABLE ISP BILLING ON TOP OF RADAR?'}
          </span>
          <h3>{locale === 'id' ? 'LANJUT KE E-ISP (FILE 002)' : 'PAIR IT WITH E-ISP (FILE 002)'}</h3>
          <p>
            {locale === 'id'
              ? 'Ubah data router yang dibaca RADAR langsung jadi tagihan bulanan, kasir QRIS, struk WA sopan, dan tombol isolir/auto-buka kapan saja.'
              : 'Turn RADAR’s live MikroTik discovery straight into monthly invoices, EMVCo QRIS checkout, polite receipts, and execute-anytime line control.'}
          </p>
        </div>
        <div className="catalog-bundle-actions">
          <Link className="button button-light" href={localizedPath(locale, 'products/e-isp')}>
            {locale === 'id' ? 'Bongkar E-ISP' : 'Open up E-ISP'}<ArrowUpRight size={17} />
          </Link>
        </div>
      </section>
      <section className="radar-cta">
        <span>AVATAR · PRODUCT FILE 001</span>
        <h2>{t.closing}</h2>
        <p>{t.closingCopy}</p>
        <Link className="button button-dark" href={localizedPath(locale, `contact?topic=${encodeURIComponent(locale === 'id' ? 'Produk' : 'Products')}`)}>
          {t.CTA}<ArrowUpRight size={17} />
        </Link>
      </section>
    </main>
  )
}

function EispPage({locale}:{locale:Locale}){
  const t = messages[locale].pages.eisp
  return (
    <main id="main-content" className="radar-page eisp-page">
      <PageIntro locale={locale} index="02" label={t.label} title={t.title} description={t.desc} dark />
      <KineticPrincipleRibbon
        items={t.ribbon}
        ariaLabel={locale === 'id' ? 'Prinsip kerja E-ISP portabel di atas RADAR' : 'Portable E-ISP principles powered by RADAR'}
      />
      <section className="radar-overview section-pad">
        <div>
          <span className="mono-label">{t.eyebrow}</span>
          <h2>{t.headline}</h2>
          {t.paragraphs.map((paragraph) => <p key={paragraph}>{paragraph}</p>)}
          <div className="eisp-requires-box">
            <span className="mono-label">{t.requiresTitle}</span>
            <p>{t.requiresCopy}</p>
            <Link className="text-link eisp-radar-link" href={localizedPath(locale, 'products/radar')}>
              {locale === 'id' ? 'Lihat mesin pembaca RADAR (FILE 001)' : 'Inspect RADAR reader engine (FILE 001)'}
              <ArrowUpRight size={15} />
            </Link>
          </div>
        </div>
        <EispSchematic locale={locale} large />
      </section>
      <section className="radar-capabilities section-pad">
        <AvatarSectionKicker
          left={locale === 'id' ? 'KEMAMPUAN · KASIR & EKSEKUTOR PORTABEL' : 'CAPABILITIES · PORTABLE BILLING & EXECUTION'}
          right={locale === 'id' ? 'TANPA VPS MAHAL. BISA JALAN KAPAN SAJA.' : 'NO HEAVY VPS. RUN ANYTIME.'}
        />
        <div className="capability-grid">
          {t.capabilities.map((item, i) => (
            <div key={item}><span>0{i + 1}</span><p>{item}</p></div>
          ))}
        </div>
        <div className="deployment-strip">
          <span>{locale === 'id' ? 'MODUS PORTABEL' : 'PORTABLE MODES'}</span>
          <b>LAPTOP / MINI PC</b><b>STB ARMBIAN</b><b>JSON LEDGER</b><b>REQUIRES RADAR GO</b>
        </div>
      </section>
      <EispWorkbench locale={locale} />
      <section className="radar-cta">
        <span>AVATAR · PRODUCT FILE 002 · POWERED BY RADAR</span>
        <h2>{t.closing}</h2>
        <p>{t.closingCopy}</p>
        <Link className="button button-dark" href={localizedPath(locale, 'contact?topic=e-isp')}>
          {t.CTA}<ArrowUpRight size={17} />
        </Link>
      </section>
    </main>
  )
}

function CaloPage({locale}:{locale:Locale}){
  const t = messages[locale].pages.calo
  return (
    <main id="main-content" className="radar-page calo-page">
      <PageIntro locale={locale} index="03" label={t.label} title={t.title} description={t.desc} dark />
      <KineticPrincipleRibbon
        items={t.ribbon}
        ariaLabel={locale === 'id' ? 'Prinsip kerja gerbang AI publik AVATAR CALO' : 'AVATAR CALO public AI gateway principles'}
      />
      <section className="radar-overview section-pad">
        <div>
          <span className="mono-label">{t.eyebrow}</span>
          <h2>{t.headline}</h2>
          {t.paragraphs.map((paragraph) => <p key={paragraph}>{paragraph}</p>)}
          <div className="eisp-requires-box">
            <span className="mono-label">{t.ethicsTitle}</span>
            <p>{t.ethicsCopy}</p>
            <a className="text-link eisp-radar-link" href="#playground">
              {locale === 'id' ? 'Langsung uji 5 alias di playground bawah' : 'Jump straight to the 5-alias live playground'}
              <ArrowUpRight size={15} />
            </a>
          </div>
        </div>
        <CaloSchematic locale={locale} large />
      </section>
      <section className="radar-capabilities section-pad">
        <AvatarSectionKicker
          left={locale === 'id' ? 'KEMAMPUAN · ROUTER AI PUBLIK TANPA DRAMA' : 'CAPABILITIES · ZERO-DRAMA PUBLIC AI ROUTER'}
          right={locale === 'id' ? '6 RPM · 30 REQ/HARI · AUTO-FAILOVER' : '6 RPM · 30 REQ/DAY · AUTO-FAILOVER'}
        />
        <div className="capability-grid">
          {t.capabilities.map((item, i) => (
            <div key={item}><span>0{i + 1}</span><p>{item}</p></div>
          ))}
        </div>
        <div className="deployment-strip">
          <span>{locale === 'id' ? 'MODEL AKSES' : 'ACCESS MODEL'}</span>
          <b>PUBLIC MoE ROUTER</b><b>5 SPECIALIST PERSONAS</b><b>OPENAI SDK DROP-IN</b><b>FREE 6 RPM GUEST KEYS</b>
        </div>
      </section>
      <CaloPlayground locale={locale} />
      <section className="radar-cta">
        <span>AVATAR · PRODUCT FILE 003 · PUBLIC MoE AI SERVICE</span>
        <h2>{t.closing}</h2>
        <p>{t.closingCopy}</p>
        <Link className="button button-dark" href={localizedPath(locale, 'contact?topic=calo')}>
          {t.CTA}<ArrowUpRight size={17} />
        </Link>
      </section>
    </main>
  )
}

function ServicesPage({locale}:{locale:Locale}){
  const t = messages[locale], intro = t.pages.services
  return (
    <main id="main-content">
      <PageIntro locale={locale} index="02" label={intro.label} title={intro.title} description={intro.desc} />
      <section className="service-directory">
        {Object.entries(t.servicesData).map(([key, item], i) => (
          <Link key={key} href={localizedPath(locale, `services/${key}`)} className={`directory-row directory-${key}`}>
            <span className="mono-label">{locale === 'id' ? 'BIDANG' : 'DISCIPLINE'} · 0{i + 1}</span>
            <h2>{item.name}</h2>
            <p>{item.line}</p>
            <span className="directory-purpose">{item.purpose}</span>
            <ArrowUpRight size={22} />
          </Link>
        ))}
      </section>
    </main>
  )
}

function ServicePage({locale,serviceKey}:{locale:Locale;serviceKey:string}){
  const t = messages[locale], item = t.servicesData[serviceKey as keyof typeof t.servicesData]
  if (!item) notFound()
  return (
    <main id="main-content">
      <PageIntro locale={locale} index="02" label={item.kicker} title={[item.name + '.']} description={item.line} />
      <section className="service-detail section-pad">
        <div className="detail-lead">
          <span className="mono-label">{locale === 'id' ? 'INTINYA' : 'THE POINT'}</span>
          <div className="detail-lead-body">
            <h2>{item.purpose}</h2>
            <p>{item.intro}</p>
          </div>
        </div>
        <div className="detail-columns">
          <div><h3>{locale === 'id' ? 'YANG BISA KAMI KERJAKAN' : 'WHAT WE CAN DO'}</h3><ul>{item.capabilities.map(x => <li key={x}>{x}</li>)}</ul></div>
          <div><h3>{locale === 'id' ? 'MASALAH YANG KAMI TANGANI' : 'PROBLEMS WE TAKE ON'}</h3><ul>{item.problems.map(x => <li key={x}>{x}</li>)}</ul></div>
          <div><h3>{locale === 'id' ? 'HASIL YANG BERGUNA' : 'USEFUL DELIVERABLES'}</h3><ul>{item.deliverables.map(x => <li key={x}>{x}</li>)}</ul></div>
        </div>
      </section>
      <section className="service-end">
        <span>{locale === 'id' ? 'BINGUNG MASUK BIDANG YANG MANA?' : 'NOT SURE WHICH DISCIPLINE FITS?'}</span>
        <p>{locale === 'id' ? 'Ceritain aja dulu yang lagi kejadian. Nanti kita petain bareng tanpa ribet.' : 'Tell us what is happening first. We will map out the shape of it together.'}</p>
        <Link className="button button-dark" href={localizedPath(locale, `contact?topic=${encodeURIComponent(serviceKey)}`)}>
          {locale === 'id' ? 'Ngobrolin proyek' : 'Talk through a project'}<ArrowUpRight size={17} />
        </Link>
      </section>
    </main>
  )
}

function WorkshopPage({locale}:{locale:Locale}){
  const t = messages[locale].pages.workshop
  return (
    <main id="main-content">
      <PageIntro locale={locale} index="03" label={t.label} title={t.title} description={t.desc} />
      <section className="workshop-page section-pad">
        <div className="workshop-page-title">
          <span className="mono-label">{t.kicker}</span>
          <h2>{t.title2.map((line, i) => <span key={line}>{i > 0 && <br />}{line}</span>)}</h2>
        </div>
        <div className="workshop-notes-ledger">
          {t.notes.map((note) => (
            <article className="field-note-row" key={note.id}>
              <div className="field-note-meta">
                <span>{note.id}</span>
                <i className="split-slash" aria-hidden="true" />
                <span>{note.tag}</span>
              </div>
              <h3>{note.title}</h3>
              <p>{note.summary}</p>
              <Link href={localizedPath(locale, note.href)} className="text-link">
                {note.linkLabel}<ArrowUpRight size={15} />
              </Link>
            </article>
          ))}
          <div className="empty-note empty-note-slot">
            <div className="empty-index">
              <span>OPEN SLOT 004</span>
              <i className="split-slash" aria-hidden="true" />
              <span>{locale === 'id' ? 'BELUM DITERBITKAN' : 'UNPUBLISHED'}</span>
            </div>
            <h3>{t.empty}</h3>
            <p>{t.emptyCopy}</p>
            <Link href={localizedPath(locale, 'contact')} className="text-link">
              {t.action}<ArrowUpRight size={16} />
            </Link>
          </div>
        </div>
      </section>
    </main>
  )
}

function AboutPage({locale}:{locale:Locale}){
  return <AboutHandbookView locale={locale} />
}

function ContactPage({locale}:{locale:Locale}){
  const t = messages[locale].pages.contact, email = process.env.NEXT_PUBLIC_CONTACT_EMAIL || 'hello@avatar.net.id'
  return (
    <main id="main-content">
      <PageIntro locale={locale} index="05" label={t.label} title={t.title} description={t.desc} />
      <section className="contact-layout section-pad">
        <div className="contact-aside">
          <span className="mono-label">{t.kicker}</span>
          <h2>{t.headline[0]}{' '}<br />{t.headline[1]}</h2>
          <p>{t.intro}</p>
          <div className="contact-address">
            <span>{t.direct}</span>
            <a href={`mailto:${email}`}>{email} <ArrowUpRight size={15} /></a>
          </div>
        </div>
        <Suspense fallback={null}>
          <ContactForm locale={locale} />
        </Suspense>
      </section>
    </main>
  )
}

function BrandStudies({locale}:{locale:Locale}){
  const t = messages[locale].pages.studies
  return (
    <main id="main-content" className="brand-studies">
      <PageIntro locale={locale} index="00" label={t.label} title={t.title} description={t.desc} />
      <IdentitySpecimen locale={locale} />
      <section className="study-grid section-pad">
        {t.cards.map((card, i) => (
          <article className="study-card" key={card[0]}>
            <span className="mono-label">{locale === 'id' ? 'STUDI ARSIP' : 'ARCHIVAL STUDY'} · 0{i + 1}</span>
            <div className={`study-mark study-${['split', 'gate', 'stamp'][i]}`}><span>A</span></div>
            <h2>{card[0]}</h2>
            <p>{card[1]}</p>
          </article>
        ))}
      </section>
      <section className="selected-study">
        <span className="mono-label">{t.selected}</span>
        <h2>{t.selectedTitle[0]}<br /><em>{t.selectedTitle[1]}</em></h2>
        <p>{t.selectedCopy}</p>
        <Link href={localizedPath(locale)} className="text-link">{t.back}<ArrowUpRight size={16} /></Link>
      </section>
    </main>
  )
}
