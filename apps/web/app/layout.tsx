import { Analytics } from '@vercel/analytics/next'
import type { Metadata, Viewport } from 'next'
import { Barlow_Condensed, IBM_Plex_Mono, IBM_Plex_Sans } from 'next/font/google'
import { cookies, headers } from 'next/headers'
import './globals.css'

import { AvatarStageMotion } from '@/components/brand/avatar-motion'
import { SiteFooter, SiteHeader } from '@/components/site-shell'

const barlowCondensed = Barlow_Condensed({
  subsets: ['latin'],
  weight: ['600', '700', '800', '900'],
  variable: '--font-barlow',
  display: 'swap',
})

const ibmPlexSans = IBM_Plex_Sans({
  subsets: ['latin'],
  weight: ['400', '500', '600', '700'],
  variable: '--font-ibm-sans',
  display: 'swap',
})

const ibmPlexMono = IBM_Plex_Mono({
  subsets: ['latin'],
  weight: ['400', '500', '600'],
  variable: '--font-ibm-mono',
  display: 'swap',
})

const siteOrigin = process.env.APP_URL?.trim() || 'https://avatar.net.id'

export const metadata: Metadata = {
  metadataBase: new URL(siteOrigin),
  title: {
    default: 'AVATAR — Agak Nakal, Kerja Kelar · 06°S',
    template: '%s | AVATAR',
  },
  description:
    'Warung oprek independen dari 06°S: jaringan, server rumah sendiri, app, otomasi, dan RADAR. Agak nakal di gaya, bersih di niat & tangan.',
  openGraph: {
    title: 'AVATAR — Agak Nakal, Kerja Kelar · 06°S',
    description:
      'A little rogue in style, clean hands in the work. Independent workshop building networks, servers, custom software, automation, and RADAR.',
    url: siteOrigin,
    siteName: 'AVATAR',
    type: 'website',
  },
  twitter: {
    card: 'summary_large_image',
    title: 'AVATAR — Agak Nakal, Kerja Kelar · 06°S',
    description:
      'Agak nakal di gaya, bersih di niat & tangan. Warung oprek independen dari 06°S.',
  },
  icons: { icon: '/brand/favicon.svg', apple: '/brand/avatar-icon.svg' },
}

export async function generateViewport(): Promise<Viewport> {
  const cookieStore = await cookies()
  return {
    colorScheme: 'light dark',
    themeColor: cookieStore.get('avatar_theme')?.value === 'dark' ? '#0f1012' : '#faf9f7',
  }
}

const structuredData = {
  '@context': 'https://schema.org',
  '@graph': [
    {
      '@type': 'Organization',
      name: 'AVATAR Systems Workshop',
      url: 'https://avatar.net.id',
      email: 'hello@avatar.net.id',
      description:
        'Independent systems workshop from 06°S building networks, private servers, custom software, automation, RADAR, E-ISP portable billing, and CALO public MoE AI.',
    },
    {
      '@type': 'SoftwareApplication',
      name: 'RADAR by AVATAR',
      applicationCategory: 'NetworkingApplication',
      operatingSystem: 'Linux, macOS, Windows',
      description:
        'Offline-first, MikroTik-focused network activity and domain metadata analytics engine written in zero-dependency Go.',
      offers: {
        '@type': 'Offer',
        price: '0',
        priceCurrency: 'USD',
      },
    },
    {
      '@type': 'SoftwareApplication',
      name: 'E-ISP by AVATAR',
      applicationCategory: 'BusinessApplication',
      operatingSystem: 'Linux, macOS, Windows',
      description:
        'Portable ISP billing and EMVCo QRIS auto-restore ledger built directly on top of RADAR.',
    },
    {
      '@type': 'WebApplication',
      name: 'CALO by AVATAR',
      applicationCategory: 'DeveloperApplication',
      description:
        'Hosted public Mixture-of-Experts (MoE) AI router with OpenAI-compatible API and specialist personas.',
    },
  ],
}

export default async function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode
}>) {
  const [requestHeaders, cookieStore] = await Promise.all([headers(), cookies()])
  const locale = requestHeaders.get('x-app-locale') === 'id' ? 'id' : 'en'
  const theme = cookieStore.get('avatar_theme')?.value === 'dark' ? 'dark' : 'light'
  const fontClasses = `${barlowCondensed.variable} ${ibmPlexSans.variable} ${ibmPlexMono.variable}`
  const htmlClass = theme === 'dark' ? `${fontClasses} dark` : fontClasses

  return (
    <html lang={locale} data-theme={theme} data-scroll-behavior="smooth" className={htmlClass}>
      <body className="antialiased">
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(structuredData) }}
        />
        <SiteHeader />
        <AvatarStageMotion>{children}</AvatarStageMotion>
        <SiteFooter />
        {process.env.NODE_ENV === 'production' && <Analytics />}
      </body>
    </html>
  )
}
