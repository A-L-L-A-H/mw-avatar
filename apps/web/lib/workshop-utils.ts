import type { Locale } from './i18n'

export interface ContactBriefInput {
  email: string
  name: string
  fromEmail: string
  topic: string
  message: string
  locale: Locale
}

export interface ContactBriefOutput {
  subject: string
  body: string
  mailtoUrl: string
  plainText: string
}

/**
 * Safely resolves an incoming ?topic= query param against the localized list of topics.
 */
export function resolveContactTopic(
  rawTopic: string | null | undefined,
  validTopics: readonly string[],
  fallback: string,
): string {
  if (!rawTopic) return fallback
  const normalized = rawTopic.trim().toLowerCase()
  if (!normalized) return fallback

  const exact = validTopics.find((t) => t.toLowerCase() === normalized)
  if (exact) return exact

  // Cross-locale semantic aliases for deep links like ?topic=products, ?topic=e-isp or ?topic=connect
  const keywordMap: Record<string, readonly string[]> = {
    product: ['product', 'produk'],
    products: ['product', 'produk'],
    produk: ['product', 'produk'],
    radar: ['product', 'produk'],
    'e-isp': ['e-isp'],
    eisp: ['e-isp'],
    'radar x e-isp': ['e-isp'],
    'radar × e-isp': ['e-isp'],
    bundle: ['e-isp'],
    billing: ['e-isp'],
    calo: ['calo'],
    'ai-router': ['calo'],
    gateway: ['calo'],
    joki: ['calo'],
    'penipu-halu': ['calo'],
    network: ['network', 'jaringan'],
    networking: ['network', 'jaringan'],
    connect: ['network', 'jaringan'],
    jaringan: ['network', 'jaringan'],
    host: ['hosting'],
    hosting: ['hosting'],
    server: ['hosting'],
    servers: ['hosting'],
    build: ['software', 'perangkat lunak'],
    software: ['software', 'perangkat lunak'],
    'software development': ['software', 'perangkat lunak'],
    'pengembangan perangkat lunak': ['software', 'perangkat lunak'],
    automation: ['automation', 'otomasi'],
    otomasi: ['automation', 'otomasi'],
    run: ['maintenance', 'pemeliharaan'],
    maintenance: ['maintenance', 'pemeliharaan'],
    pemeliharaan: ['maintenance', 'pemeliharaan'],
    other: ['other', 'lainnya'],
    lainnya: ['other', 'lainnya'],
  }

  const needles = keywordMap[normalized]
  if (needles) {
    const matched = validTopics.find((topic) =>
      needles.some((needle) => topic.toLowerCase().includes(needle)),
    )
    if (matched) return matched
  }
  return fallback
}

/**
 * Builds a properly encoded mailto: URI (with subject & body) and clean plain-text brief.
 */
export function buildMailtoBrief(input: ContactBriefInput): ContactBriefOutput {
  const safeEmail = input.email.trim() || 'hello@avatar.net.id'
  const cleanName = input.name.trim() || (input.locale === 'id' ? 'Anonim' : 'Anonymous')
  const cleanFrom = input.fromEmail.trim()
  const cleanTopic = input.topic.trim() || (input.locale === 'id' ? 'Lainnya' : 'Other')
  const cleanMessage = input.message.trim()

  const subject = `[AVATAR / ${cleanTopic}] ${cleanName}`
  const bodyLines =
    input.locale === 'id'
      ? [
          `Halo tim AVATAR,`,
          ``,
          `Topik : ${cleanTopic}`,
          `Nama  : ${cleanName}`,
          cleanFrom ? `Email : ${cleanFrom}` : null,
          ``,
          `Detail:`,
          cleanMessage || '(belum diisi)',
          ``,
          `---`,
          `Dikirim dari avatar.net.id`,
        ].filter((line): line is string => line !== null)
      : [
          `Hi AVATAR workshop,`,
          ``,
          `Topic : ${cleanTopic}`,
          `Name  : ${cleanName}`,
          cleanFrom ? `Email : ${cleanFrom}` : null,
          ``,
          `Details:`,
          cleanMessage || '(no details provided)',
          ``,
          `---`,
          `Drafted via avatar.net.id`,
        ].filter((line): line is string => line !== null)

  const body = bodyLines.join('\n')
  const mailtoUrl = `mailto:${encodeURIComponent(safeEmail)}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(body)}`
  const plainText = `To: ${safeEmail}\nSubject: ${subject}\n\n${body}`

  return { subject, body, mailtoUrl, plainText }
}

export interface MikrotikScriptOptions {
  targetHost: string
  syslogPort: number
  routerIdentity: string
  includeDhcp?: boolean
}

function sanitizeRouterOsToken(raw: string, fallback: string, pattern: RegExp): string {
  const cleaned = raw.trim().replace(pattern, '').slice(0, 64)
  return cleaned || fallback
}

/**
 * Generates sanitized RouterOS v7 configuration commands to ship observable DNS & DHCP
 * metadata to a self-hosted RADAR collector without touching encrypted HTTPS payloads.
 */
export function generateMikrotikScript(opts: MikrotikScriptOptions): string {
  const host = sanitizeRouterOsToken(opts.targetHost, '192.168.88.10', /[^a-zA-Z0-9.:-]/g)
  const port =
    Number.isInteger(opts.syslogPort) && opts.syslogPort >= 1 && opts.syslogPort <= 65535
      ? opts.syslogPort
      : 5514
  const identity = sanitizeRouterOsToken(
    opts.routerIdentity,
    'rb5009-workshop',
    /[^a-zA-Z0-9._-]/g,
  )
  const includeDhcp = opts.includeDhcp !== false

  const lines = [
    `# RADAR MikroTik RouterOS v7 Quick-Setup (${identity})`,
    `# Observable metadata only (DNS + DHCP). HTTPS payloads are never decrypted.`,
    ``,
    `/system logging action`,
    `add name="radar-collector" target=remote remote=${host} remote-port=${port} src-address=0.0.0.0 bsd-syslog=yes syslog-facility=local6`,
    ``,
    `/system logging`,
    `add topics=dns,!packet action=radar-collector prefix="radar-dns"`,
  ]

  if (includeDhcp) {
    lines.push(`add topics=dhcp,info action=radar-collector prefix="radar-dhcp"`)
  }

  lines.push(
    ``,
    `# Ensure local DNS cache serves LAN clients`,
    `/ip dns set allow-remote-requests=yes cache-size=8192KiB`,
    ``,
    `# Verify active logging rules`,
    `/system logging print where action="radar-collector"`,
  )

  return lines.join('\n')
}

export interface RadarScenarioPreset {
  id: 'studio' | 'office' | 'homelab'
  router: string
  labelEn: string
  labelId: string
  rawLog: string
}

export const RADAR_SCENARIO_PRESETS: readonly RadarScenarioPreset[] = [
  {
    id: 'studio',
    router: 'rb5009-studio',
    labelEn: 'Creative Studio',
    labelId: 'Studio Kreatif',
    rawLog: [
      'dhcp,info defconf assigned 192.168.88.21 to A8:51:AB:4C:22:19 mbp-design',
      'dhcp,info defconf assigned 192.168.88.31 to B0:6E:BF:11:42:88 workstation-render',
      'dns,packet query from 192.168.88.21: #8101 www.figma.com. A',
      'dns,packet query from 192.168.88.21: #8102 api.notion.so. A',
      'dns,packet query from 192.168.88.31: #8103 registry-1.docker.io. A',
      'src=192.168.88.21 host=www.figma.com rx=84200000 tx=26400000',
      'src=192.168.88.31 host=nas.lan rx=412000000 tx=185000000',
      'src=192.168.88.21 host=audio-ak.spotify.com rx=38900000 tx=1400000',
    ].join('\n'),
  },
  {
    id: 'office',
    router: 'ccr2004-kantor',
    labelEn: '20-Seat Office',
    labelId: 'Kantor 20 Orang',
    rawLog: [
      'dhcp,info lan-office assigned 10.10.20.14 to D4:3D:7E:91:0A:14 thinkpad-ops',
      'dhcp,info lan-office assigned 10.10.20.42 to 7C:2E:BD:55:90:E2 meeting-room-tv',
      'dns,packet query from 10.10.20.14: #9201 meet.google.com. A',
      'dns,packet query from 10.10.20.14: #9202 docs.google.com. A',
      'dns,packet query from 10.10.20.14: #9203 api.github.com. A',
      'src=10.10.20.14 host=meet.google.com rx=164000000 tx=92000000',
      'src=10.10.20.42 host=rr1---sn.googlevideo.com rx=288000000 tx=6100000',
      'src=10.10.20.14 host=g.whatsapp.net rx=19500000 tx=8200000',
    ].join('\n'),
  },
  {
    id: 'homelab',
    router: 'hex-s-homelab',
    labelEn: 'Home Lab',
    labelId: 'Lab Rumah',
    rawLog: [
      'dhcp,info lab-bridge assigned 192.168.10.33 to BC:A6:32:77:81:08 proxmox-01',
      'dhcp,info lab-bridge assigned 192.168.10.58 to 48:A9:8A:10:64:CC pixel-field',
      'dns,packet query from 192.168.10.33: #7001 proxy.golang.org. A',
      'dns,packet query from 192.168.10.33: #7002 deb.debian.org. A',
      'dns,packet query from 192.168.10.58: #7003 graph.instagram.com. A',
      'src=192.168.10.33 host=registry-1.docker.io rx=318000000 tx=11200000',
      'src=192.168.10.33 host=proxy.golang.org rx=54600000 tx=3400000',
      'src=192.168.10.58 host=doubleclick.net rx=6400000 tx=900000',
    ].join('\n'),
  },
] as const

/**
 * Strictly validates RADAR_API_URL / EISP_API_URL / CALO_API_URL to prevent SSRF
 * toward cloud instance metadata endpoints, unspecified addresses, or credentialed URLs.
 * Note: RFC1918 LAN and loopback (127.0.0.1/localhost) remain intentionally permitted
 * because RADAR/E-ISP Go daemons run locally alongside the workshop web console via server env.
 */
export function validateRadarDaemonUrl(raw: string | undefined): string | null {
  const trimmed = raw?.trim()
  if (!trimmed) return null
  try {
    const parsed = new URL(trimmed)
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return null
    if (parsed.username || parsed.password) return null

    const host = parsed.hostname.toLowerCase().replace(/^\[|\]$/g, '')
    if (!host) return null

    // Block cloud metadata hosts, unspecified bind addresses, and IPv4/IPv6 link-local ranges
    const blockedHosts = new Set([
      '0.0.0.0',
      '::',
      '0:0:0:0:0:0:0:0',
      '169.254.169.254',
      '169.254.170.2',
      'metadata.google.internal',
      'metadata.goog',
      'fd00:ec2::254',
    ])

    const isBlockedPrefix =
      host.startsWith('169.254.') ||
      host.startsWith('fe80:') ||
      host.startsWith('fe8') ||
      host.startsWith('fe9') ||
      host.startsWith('fea') ||
      host.startsWith('feb') ||
      host.startsWith('::ffff:169.254.') ||
      host.startsWith('::ffff:a9fe:') ||
      host === '::ffff:0.0.0.0' ||
      host === '::ffff:0:0'

    if (blockedHosts.has(host) || isBlockedPrefix) {
      return null
    }

    return parsed.origin
  } catch {
    return null
  }
}

export interface QuickJumpRoute {
  code: string
  label: string
  href: string
  group: string
  keywords?: readonly string[]
}

/**
 * Pure, case-insensitive instant filter for the AVATAR `/` Workshop Index Palette.
 */
export function filterQuickRoutes(
  routes: readonly QuickJumpRoute[],
  rawQuery: string,
): QuickJumpRoute[] {
  const q = rawQuery.trim().toLowerCase()
  if (!q) return [...routes]

  const tokens = q.split(/\s+/).filter(Boolean)
  return routes.filter((route) => {
    const haystack = [
      route.code,
      route.label,
      route.group,
      route.href,
      ...(route.keywords ?? []),
    ]
      .join(' ')
      .toLowerCase()
    return tokens.every((tok) => haystack.includes(tok))
  })
}
