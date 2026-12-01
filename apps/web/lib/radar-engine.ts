export interface RadarDevice {
  id: string
  ip: string
  mac: string
  hostname: string
  label: string
  owner: string
  group: string
  interface: string
  rxBytes: number
  txBytes: number
  queryCount: number
  topCategory: string
  lastSeen: string
  routerSource: string
}

export interface RadarObservation {
  id: string
  timestamp: string
  sourceIp: string
  deviceId: string
  deviceLabel: string
  domain: string
  category: string
  matchedRule: string
  protocol: string
  port: number
  rxBytes: number
  txBytes: number
  signalType: 'dns' | 'connection' | 'dhcp' | 'mikrotik-syslog'
  router: string
}

export interface RadarCategoryStat {
  category: string
  queries: number
  totalBytes: number
  sharePct: number
  topDomains: string[]
}

export interface RadarTrafficBucket {
  hourLabel: string
  rxBytes: number
  txBytes: number
  queries: number
}

export interface RadarClassificationResult {
  domain: string
  normalized: string
  category: string
  matchedRule: string
  confidence: 'high' | 'low'
  note: string
}

export interface RadarOverview {
  engine: string
  version: string
  generatedAt: string
  totalRxBytes: number
  totalTxBytes: number
  activeDevices: number
  totalSignals: number
  topCategory: string
  peakHour: string
  categories: RadarCategoryStat[]
  trafficSeries: RadarTrafficBucket[]
  devices: RadarDevice[]
  observations: RadarObservation[]
}

export interface RadarIngestResult {
  parsedCount: number
  skippedCount: number
  newDevices: number
  observations: RadarObservation[]
  warnings: string[]
}

export const RADAR_VERSION = '0.1.0'

const DOMAIN_RULES: ReadonlyArray<{ suffix: string; category: string }> = [
  // Streaming
  { suffix: 'youtube.com', category: 'Streaming' },
  { suffix: 'googlevideo.com', category: 'Streaming' },
  { suffix: 'ytimg.com', category: 'Streaming' },
  { suffix: 'netflix.com', category: 'Streaming' },
  { suffix: 'nflxvideo.net', category: 'Streaming' },
  { suffix: 'spotify.com', category: 'Streaming' },
  { suffix: 'scdn.co', category: 'Streaming' },
  { suffix: 'twitch.tv', category: 'Streaming' },
  { suffix: 'vimeo.com', category: 'Streaming' },
  { suffix: 'vidio.com', category: 'Streaming' },
  // Social
  { suffix: 'instagram.com', category: 'Social' },
  { suffix: 'cdninstagram.com', category: 'Social' },
  { suffix: 'tiktok.com', category: 'Social' },
  { suffix: 'tiktokcdn.com', category: 'Social' },
  { suffix: 'x.com', category: 'Social' },
  { suffix: 'twitter.com', category: 'Social' },
  { suffix: 'facebook.com', category: 'Social' },
  { suffix: 'fbcdn.net', category: 'Social' },
  { suffix: 'reddit.com', category: 'Social' },
  { suffix: 'linkedin.com', category: 'Social' },
  // Messaging
  { suffix: 'whatsapp.net', category: 'Messaging' },
  { suffix: 'whatsapp.com', category: 'Messaging' },
  { suffix: 'telegram.org', category: 'Messaging' },
  { suffix: 'discord.com', category: 'Messaging' },
  { suffix: 'discordapp.com', category: 'Messaging' },
  { suffix: 'slack.com', category: 'Messaging' },
  { suffix: 'zoom.us', category: 'Messaging' },
  { suffix: 'meet.google.com', category: 'Messaging' },
  // Dev & Cloud
  { suffix: 'github.com', category: 'Dev & Cloud' },
  { suffix: 'githubusercontent.com', category: 'Dev & Cloud' },
  { suffix: 'gitlab.com', category: 'Dev & Cloud' },
  { suffix: 'npmjs.org', category: 'Dev & Cloud' },
  { suffix: 'golang.org', category: 'Dev & Cloud' },
  { suffix: 'go.dev', category: 'Dev & Cloud' },
  { suffix: 'docker.io', category: 'Dev & Cloud' },
  { suffix: 'docker.com', category: 'Dev & Cloud' },
  { suffix: 'cloudflare.com', category: 'Dev & Cloud' },
  { suffix: 'amazonaws.com', category: 'Dev & Cloud' },
  { suffix: 'googleapis.com', category: 'Dev & Cloud' },
  { suffix: 'vercel.com', category: 'Dev & Cloud' },
  { suffix: 'mikrotik.com', category: 'Dev & Cloud' },
  // Productivity
  { suffix: 'docs.google.com', category: 'Productivity' },
  { suffix: 'drive.google.com', category: 'Productivity' },
  { suffix: 'mail.google.com', category: 'Productivity' },
  { suffix: 'notion.so', category: 'Productivity' },
  { suffix: 'figma.com', category: 'Productivity' },
  { suffix: 'office.com', category: 'Productivity' },
  { suffix: 'linear.app', category: 'Productivity' },
  // Gaming
  { suffix: 'steampowered.com', category: 'Gaming' },
  { suffix: 'steamcontent.com', category: 'Gaming' },
  { suffix: 'riotgames.com', category: 'Gaming' },
  { suffix: 'epicgames.com', category: 'Gaming' },
  { suffix: 'roblox.com', category: 'Gaming' },
  // Telemetry & Ads
  { suffix: 'doubleclick.net', category: 'Telemetry & Ads' },
  { suffix: 'googlesyndication.com', category: 'Telemetry & Ads' },
  { suffix: 'google-analytics.com', category: 'Telemetry & Ads' },
  { suffix: 'telemetry.mozilla.org', category: 'Telemetry & Ads' },
  { suffix: 'metrics.icloud.com', category: 'Telemetry & Ads' },
  { suffix: 'events.data.microsoft.com', category: 'Telemetry & Ads' },
  { suffix: 'ads-twitter.com', category: 'Telemetry & Ads' },
]

export const SAMPLE_MIKROTIK_LOG = `dhcp,info defconf assigned 192.168.88.64 for E4:8D:8C:22:19:01 mikrotik-bench-pc
dns,packet query from 192.168.88.64: #4410 api.github.com. A
2026-12-01T10:12:00Z rb5009-workshop src=192.168.88.64 domain=proxy.golang.org rx=31457280 tx=942000
2026-12-01T10:14:22Z rb5009-workshop src=192.168.88.47 domain=rr3---sn.googlevideo.com rx=128400000 tx=2150000
192.168.88.21,www.figma.com,19200000,4800000`

export function normalizeDomain(raw: string): string {
  let d = raw.trim().toLowerCase()
  d = d.replace(/^https?:\/\//, '')
  const cut = d.search(/[/?#]/)
  if (cut >= 0) d = d.slice(0, cut)
  const portCut = d.indexOf(':')
  if (portCut >= 0) d = d.slice(0, portCut)
  return d.replace(/^\.+|\.+$/g, '')
}

export function classifyDomain(rawDomain: string): RadarClassificationResult {
  const normalized = normalizeDomain(rawDomain)
  if (!normalized) {
    return {
      domain: rawDomain,
      normalized: '',
      category: 'Unclassified',
      matchedRule: 'none',
      confidence: 'low',
      note: 'Empty domain signal.',
    }
  }

  if (
    normalized.endsWith('.local') ||
    normalized.endsWith('.lan') ||
    normalized.endsWith('.internal') ||
    normalized === 'router.lan'
  ) {
    return {
      domain: rawDomain,
      normalized,
      category: 'Local Network',
      matchedRule: '*.local / *.lan',
      confidence: 'high',
      note: 'Local LAN hostname observed via DNS/DHCP metadata.',
    }
  }

  for (const rule of DOMAIN_RULES) {
    if (normalized === rule.suffix || normalized.endsWith(`.${rule.suffix}`)) {
      return {
        domain: rawDomain,
        normalized,
        category: rule.category,
        matchedRule: `*.${rule.suffix}`,
        confidence: 'high',
        note: 'Classified from observable domain metadata only; HTTPS traffic is never decrypted.',
      }
    }
  }

  return {
    domain: rawDomain,
    normalized,
    category: 'Unclassified',
    matchedRule: 'fallback',
    confidence: 'low',
    note: 'No built-in domain signature matched; recorded as observable metadata.',
  }
}

export function deviceIdFromIp(ip: string): string {
  return `dev-${ip.trim().replace(/[.:]/g, '-')}`
}

function isValidIpv4(ip: string): boolean {
  const parts = ip.split('.')
  if (parts.length !== 4) return false
  return parts.every((part) => {
    if (!/^\d{1,3}$/.test(part)) return false
    const num = Number(part)
    return num >= 0 && num <= 255
  })
}

const RE_DNS_QUERY = /query\s+from\s+([0-9]{1,3}(?:\.[0-9]{1,3}){3})(?::\d+)?[:\s]+(?:#\d+\s+)?([a-zA-Z0-9.-]+\.[a-zA-Z]{2,})\.?/i
const RE_KV_SRC = /(?:src|ip)=([0-9]{1,3}(?:\.[0-9]{1,3}){3})/i
const RE_KV_DOMAIN = /(?:domain|host|qname)=([a-zA-Z0-9.-]+\.[a-zA-Z]{2,})\.?/i
const RE_KV_RX = /(?:rx|bytes_in|len)=(\d+)/i
const RE_KV_TX = /(?:tx|bytes_out)=(\d+)/i
const RE_DHCP = /assigned\s+([0-9]{1,3}(?:\.[0-9]{1,3}){3})\s+(?:for|to)\s+([0-9A-Fa-f]{2}(?::[0-9A-Fa-f]{2}){5})(?:\s+([a-zA-Z0-9._-]+))?/i
const RE_FIREWALL = /proto\s+(TCP|UDP).*?([0-9]{1,3}(?:\.[0-9]{1,3}){3}):\d+->([0-9]{1,3}(?:\.[0-9]{1,3}){3}):(\d+)/i

function extractBytes(line: string, defaultRx: number, defaultTx: number): [number, number] {
  const rxMatch = line.match(RE_KV_RX)
  const txMatch = line.match(RE_KV_TX)
  const rx = rxMatch ? Math.max(0, Number.parseInt(rxMatch[1], 10)) : defaultRx
  const tx = txMatch ? Math.max(0, Number.parseInt(txMatch[1], 10)) : defaultTx
  return [Number.isFinite(rx) ? rx : defaultRx, Number.isFinite(tx) ? tx : defaultTx]
}

export function parseMikrotikLines(
  rawLog: string,
  routerName = 'mikrotik-core',
  now = new Date(),
): {
  devices: RadarDevice[]
  observations: RadarObservation[]
  skipped: number
  warnings: string[]
} {
  const router = routerName.trim() || 'mikrotik-core'
  const devices: RadarDevice[] = []
  const observations: RadarObservation[] = []
  const warnings: string[] = []
  let skipped = 0

  const lines = rawLog.split(/\r?\n/)
  lines.forEach((rawLine, idx) => {
    const line = rawLine.trim()
    if (!line || line.startsWith('#')) return

    const dhcpMatch = line.match(RE_DHCP)
    if (dhcpMatch) {
      const ip = dhcpMatch[1]
      const mac = dhcpMatch[2].toUpperCase()
      const hostname = (dhcpMatch[3] || '').trim()
      if (!isValidIpv4(ip)) {
        skipped++
        return
      }
      devices.push({
        id: deviceIdFromIp(ip),
        ip,
        mac,
        hostname,
        label: hostname || `Device ${ip}`,
        owner: 'Unassigned',
        group: 'LAN',
        interface: 'bridge-local',
        rxBytes: 0,
        txBytes: 0,
        queryCount: 0,
        topCategory: 'Unclassified',
        lastSeen: now.toISOString(),
        routerSource: router,
      })
      return
    }

    const dnsMatch = line.match(RE_DNS_QUERY)
    if (dnsMatch) {
      const ip = dnsMatch[1]
      const domain = normalizeDomain(dnsMatch[2])
      if (!isValidIpv4(ip) || !domain) {
        skipped++
        return
      }
      const cls = classifyDomain(domain)
      const [rxBytes, txBytes] = extractBytes(line, 64_000, 12_000)
      observations.push({
        id: `obs-${now.getTime()}-${idx + 1}`,
        timestamp: new Date(now.getTime() - idx * 1000).toISOString(),
        sourceIp: ip,
        deviceId: deviceIdFromIp(ip),
        deviceLabel: ip,
        domain,
        category: cls.category,
        matchedRule: cls.matchedRule,
        protocol: 'DNS',
        port: 53,
        rxBytes,
        txBytes,
        signalType: 'dns',
        router,
      })
      return
    }

    const srcMatch = line.match(RE_KV_SRC)
    const domMatch = line.match(RE_KV_DOMAIN)
    const fwMatch = line.match(RE_FIREWALL)
    if (srcMatch && domMatch) {
      const ip = srcMatch[1]
      const domain = normalizeDomain(domMatch[1])
      if (!isValidIpv4(ip) || !domain) {
        skipped++
        return
      }
      const cls = classifyDomain(domain)
      const [rxBytes, txBytes] = extractBytes(line, 320_000, 48_000)
      const protocol = fwMatch ? fwMatch[1].toUpperCase() : 'HTTPS'
      const port = fwMatch ? Number.parseInt(fwMatch[4], 10) || 443 : 443
      observations.push({
        id: `obs-${now.getTime()}-${idx + 1}`,
        timestamp: new Date(now.getTime() - idx * 1000).toISOString(),
        sourceIp: ip,
        deviceId: deviceIdFromIp(ip),
        deviceLabel: ip,
        domain,
        category: cls.category,
        matchedRule: cls.matchedRule,
        protocol,
        port,
        rxBytes,
        txBytes,
        signalType: 'mikrotik-syslog',
        router,
      })
      return
    }

    if (fwMatch) {
      const srcIp = fwMatch[2]
      const dstIp = fwMatch[3]
      const port = Number.parseInt(fwMatch[4], 10) || 0
      if (!isValidIpv4(srcIp) || !isValidIpv4(dstIp)) {
        skipped++
        return
      }
      const [rxBytes, txBytes] = extractBytes(line, 24_000, 8_000)
      observations.push({
        id: `obs-${now.getTime()}-${idx + 1}`,
        timestamp: new Date(now.getTime() - idx * 1000).toISOString(),
        sourceIp: srcIp,
        deviceId: deviceIdFromIp(srcIp),
        deviceLabel: srcIp,
        domain: dstIp,
        category: 'Unclassified',
        matchedRule: 'ip-metadata',
        protocol: fwMatch[1].toUpperCase(),
        port,
        rxBytes,
        txBytes,
        signalType: 'connection',
        router,
      })
      return
    }

    const csvParts = line.split(',')
    if (csvParts.length >= 2) {
      const ip = csvParts[0].trim()
      const domain = normalizeDomain(csvParts[1])
      if (isValidIpv4(ip) && domain && domain.includes('.')) {
        const rxParsed = csvParts[2] ? Number.parseInt(csvParts[2].trim(), 10) : 128_000
        const txParsed = csvParts[3] ? Number.parseInt(csvParts[3].trim(), 10) : 24_000
        const rxBytes = Number.isFinite(rxParsed) && rxParsed >= 0 ? rxParsed : 128_000
        const txBytes = Number.isFinite(txParsed) && txParsed >= 0 ? txParsed : 24_000
        const cls = classifyDomain(domain)
        observations.push({
          id: `obs-${now.getTime()}-${idx + 1}`,
          timestamp: new Date(now.getTime() - idx * 1000).toISOString(),
          sourceIp: ip,
          deviceId: deviceIdFromIp(ip),
          deviceLabel: ip,
          domain,
          category: cls.category,
          matchedRule: cls.matchedRule,
          protocol: 'DNS',
          port: 53,
          rxBytes,
          txBytes,
          signalType: 'dns',
          router,
        })
        return
      }
    }

    skipped++
    if (warnings.length < 5) {
      warnings.push(`Line ${idx + 1} did not match MikroTik DNS/DHCP/firewall or CSV syntax.`)
    }
  })

  return { devices, observations, skipped, warnings }
}

export function createSeedDataset(anchor = new Date()): {
  devices: RadarDevice[]
  observations: RadarObservation[]
} {
  const devices: RadarDevice[] = [
    {
      id: 'dev-192-168-88-14',
      ip: '192.168.88.14',
      mac: 'D4:3D:7E:91:0A:14',
      hostname: 'thinkpad-reza',
      label: 'Reza ThinkPad X1',
      owner: 'Reza',
      group: 'Engineering',
      interface: 'vlan10-work',
      rxBytes: 0,
      txBytes: 0,
      queryCount: 0,
      topCategory: 'Dev & Cloud',
      lastSeen: new Date(anchor.getTime() - 2 * 60_000).toISOString(),
      routerSource: 'rb5009-workshop',
    },
    {
      id: 'dev-192-168-88-21',
      ip: '192.168.88.21',
      mac: 'A8:51:AB:4C:22:19',
      hostname: 'mbp-studio',
      label: 'Studio MacBook Pro',
      owner: 'Nadia',
      group: 'Design',
      interface: 'vlan10-work',
      rxBytes: 0,
      txBytes: 0,
      queryCount: 0,
      topCategory: 'Productivity',
      lastSeen: new Date(anchor.getTime() - 4 * 60_000).toISOString(),
      routerSource: 'rb5009-workshop',
    },
    {
      id: 'dev-192-168-88-33',
      ip: '192.168.88.33',
      mac: 'DC:A6:32:77:B1:08',
      hostname: 'proxmox-node01',
      label: 'Proxmox Lab Node 01',
      owner: 'Infra',
      group: 'Servers',
      interface: 'vlan20-lab',
      rxBytes: 0,
      txBytes: 0,
      queryCount: 0,
      topCategory: 'Dev & Cloud',
      lastSeen: new Date(anchor.getTime() - 1 * 60_000).toISOString(),
      routerSource: 'rb5009-workshop',
    },
    {
      id: 'dev-192-168-88-47',
      ip: '192.168.88.47',
      mac: '7C:2E:BD:55:90:E2',
      hostname: 'apple-tv-lounge',
      label: 'Workshop Lounge TV',
      owner: 'Shared',
      group: 'Media',
      interface: 'vlan30-guest',
      rxBytes: 0,
      txBytes: 0,
      queryCount: 0,
      topCategory: 'Streaming',
      lastSeen: new Date(anchor.getTime() - 7 * 60_000).toISOString(),
      routerSource: 'rb5009-workshop',
    },
    {
      id: 'dev-192-168-88-58',
      ip: '192.168.88.58',
      mac: '48:A9:8A:10:64:CC',
      hostname: 'pixel-field',
      label: 'Field Phone',
      owner: 'Dika',
      group: 'Mobile',
      interface: 'wifi-workshop',
      rxBytes: 0,
      txBytes: 0,
      queryCount: 0,
      topCategory: 'Social',
      lastSeen: new Date(anchor.getTime() - 9 * 60_000).toISOString(),
      routerSource: 'rb5009-workshop',
    },
  ]

  const rows: Array<[number, string, string, number, number, number, number, number]> = [
    [0, 'api.github.com', 'HTTPS', 443, 14_800_000, 3_420_000, 0, 6],
    [0, 'proxy.golang.org', 'HTTPS', 443, 42_600_000, 1_120_000, 0, 14],
    [2, 'registry-1.docker.io', 'HTTPS', 443, 186_400_000, 4_200_000, 1, 5],
    [1, 'www.figma.com', 'HTTPS', 443, 64_200_000, 18_900_000, 1, 22],
    [3, 'rr2---sn.googlevideo.com', 'QUIC', 443, 318_500_000, 6_100_000, 2, 11],
    [4, 'graph.instagram.com', 'HTTPS', 443, 48_900_000, 8_400_000, 2, 35],
    [4, 'g.whatsapp.net', 'TCP', 5222, 12_400_000, 9_800_000, 3, 8],
    [1, 'docs.google.com', 'HTTPS', 443, 21_500_000, 7_300_000, 3, 29],
    [0, 'download.mikrotik.com', 'HTTPS', 443, 76_800_000, 920_000, 4, 15],
    [3, 'nflxvideo.net', 'HTTPS', 443, 245_000_000, 4_900_000, 4, 48],
    [2, 'api.cloudflare.com', 'HTTPS', 443, 9_600_000, 2_850_000, 5, 19],
    [4, 'doubleclick.net', 'HTTPS', 443, 6_400_000, 1_900_000, 5, 42],
    [1, 'audio-ak.spotify.com', 'HTTPS', 443, 54_100_000, 1_400_000, 6, 12],
    [0, 'nas.lan', 'TCP', 445, 92_300_000, 44_100_000, 6, 39],
    [2, 'events.data.microsoft.com', 'HTTPS', 443, 3_800_000, 1_250_000, 7, 17],
    [4, 'v16.tiktokcdn.com', 'HTTPS', 443, 112_700_000, 5_600_000, 7, 44],
    [0, 'discord.com', 'HTTPS', 443, 18_400_000, 6_200_000, 8, 9],
    [1, 'api.notion.so', 'HTTPS', 443, 15_200_000, 4_800_000, 9, 25],
    [3, 'steamcontent.com', 'HTTPS', 443, 142_000_000, 2_300_000, 10, 18],
    [2, 'deb.debian.org', 'HTTP', 80, 88_900_000, 1_100_000, 11, 31],
  ]

  const observations: RadarObservation[] = rows.map(
    ([devIdx, domain, protocol, port, rxBytes, txBytes, hoursAgo, minutesAgo], i) => {
      const dev = devices[devIdx]
      const cls = classifyDomain(domain)
      const ts = new Date(anchor.getTime() - hoursAgo * 3_600_000 - minutesAgo * 60_000)
      return {
        id: `seed-${String(i + 1).padStart(3, '0')}`,
        timestamp: ts.toISOString(),
        sourceIp: dev.ip,
        deviceId: dev.id,
        deviceLabel: dev.label,
        domain: cls.normalized,
        category: cls.category,
        matchedRule: cls.matchedRule,
        protocol,
        port,
        rxBytes,
        txBytes,
        signalType: 'dns',
        router: dev.routerSource,
      }
    },
  )

  return { devices, observations }
}

function formatHourUtc(date: Date): string {
  return `${String(date.getUTCHours()).padStart(2, '0')}:00`
}

export function buildRadarOverview(
  devices: RadarDevice[],
  observations: RadarObservation[],
  now = new Date(),
  engineName = 'radar-go-mirror',
): RadarOverview {
  const devMap = new Map<string, RadarDevice>()
  const devCatBytes = new Map<string, Map<string, number>>()

  for (const d of devices) {
    devMap.set(d.id, {
      ...d,
      rxBytes: 0,
      txBytes: 0,
      queryCount: 0,
      topCategory: 'Unclassified',
    })
    devCatBytes.set(d.id, new Map())
  }

  const catMap = new Map<
    string,
    { queries: number; totalBytes: number; domains: Map<string, number> }
  >()

  const anchorHour = new Date(now)
  anchorHour.setUTCMinutes(0, 0, 0)
  const buckets: RadarTrafficBucket[] = []
  const bucketIndex = new Map<string, number>()
  for (let i = 0; i < 12; i++) {
    const t = new Date(anchorHour.getTime() - (11 - i) * 3_600_000)
    const hourLabel = formatHourUtc(t)
    buckets.push({ hourLabel, rxBytes: 0, txBytes: 0, queries: 0 })
    bucketIndex.set(hourLabel, i)
  }

  let totalRxBytes = 0
  let totalTxBytes = 0

  for (const obs of observations) {
    totalRxBytes += obs.rxBytes
    totalTxBytes += obs.txBytes
    const total = obs.rxBytes + obs.txBytes

    const dev = devMap.get(obs.deviceId)
    if (dev) {
      dev.rxBytes += obs.rxBytes
      dev.txBytes += obs.txBytes
      dev.queryCount += 1
      if (obs.timestamp > dev.lastSeen) dev.lastSeen = obs.timestamp
      const catTotals = devCatBytes.get(obs.deviceId)
      if (catTotals) {
        catTotals.set(obs.category, (catTotals.get(obs.category) ?? 0) + total)
      }
    }

    let agg = catMap.get(obs.category)
    if (!agg) {
      agg = { queries: 0, totalBytes: 0, domains: new Map() }
      catMap.set(obs.category, agg)
    }
    agg.queries += 1
    agg.totalBytes += total
    if (obs.domain) {
      agg.domains.set(obs.domain, (agg.domains.get(obs.domain) ?? 0) + total)
    }

    const obsDate = new Date(obs.timestamp)
    if (!Number.isNaN(obsDate.getTime())) {
      const hLabel = formatHourUtc(obsDate)
      const idx = bucketIndex.get(hLabel)
      if (idx !== undefined) {
        buckets[idx].rxBytes += obs.rxBytes
        buckets[idx].txBytes += obs.txBytes
        buckets[idx].queries += 1
      }
    }
  }

  const enrichedDevices = Array.from(devMap.values()).map((d) => {
    const catTotals = devCatBytes.get(d.id)
    let topCategory = d.topCategory
    let maxBytes = -1
    if (catTotals) {
      for (const [cat, bytes] of catTotals.entries()) {
        if (bytes > maxBytes) {
          maxBytes = bytes
          topCategory = cat
        }
      }
    }
    return { ...d, topCategory }
  })

  enrichedDevices.sort((a, b) => {
    const diff = b.rxBytes + b.txBytes - (a.rxBytes + a.txBytes)
    return diff !== 0 ? diff : a.ip.localeCompare(b.ip)
  })

  const grandTotal = totalRxBytes + totalTxBytes
  const categories: RadarCategoryStat[] = Array.from(catMap.entries()).map(([category, agg]) => {
    const sharePct = grandTotal > 0 ? Math.round((agg.totalBytes / grandTotal) * 1000) / 10 : 0
    const topDomains = Array.from(agg.domains.entries())
      .sort((a, b) => (b[1] !== a[1] ? b[1] - a[1] : a[0].localeCompare(b[0])))
      .slice(0, 3)
      .map(([domain]) => domain)
    return {
      category,
      queries: agg.queries,
      totalBytes: agg.totalBytes,
      sharePct,
      topDomains,
    }
  })

  categories.sort((a, b) =>
    b.totalBytes !== a.totalBytes ? b.totalBytes - a.totalBytes : a.category.localeCompare(b.category),
  )

  let peakHour = buckets[buckets.length - 1]?.hourLabel ?? '00:00'
  let peakBytes = -1
  for (const bucket of buckets) {
    const sum = bucket.rxBytes + bucket.txBytes
    if (sum > peakBytes) {
      peakBytes = sum
      peakHour = bucket.hourLabel
    }
  }

  const sortedObservations = [...observations].sort((a, b) => b.timestamp.localeCompare(a.timestamp))

  return {
    engine: engineName,
    version: RADAR_VERSION,
    generatedAt: now.toISOString(),
    totalRxBytes,
    totalTxBytes,
    activeDevices: enrichedDevices.length,
    totalSignals: sortedObservations.length,
    topCategory: categories[0]?.category ?? 'None',
    peakHour,
    categories,
    trafficSeries: buckets,
    devices: enrichedDevices,
    observations: sortedObservations,
  }
}

export function formatBytes(bytes: number): string {
  const unit = 1024
  if (bytes >= unit ** 3) return `${(bytes / unit ** 3).toFixed(2)} GB`
  if (bytes >= unit ** 2) return `${(bytes / unit ** 2).toFixed(1)} MB`
  if (bytes >= unit) return `${(bytes / unit).toFixed(1)} KB`
  return `${Math.max(0, Math.round(bytes))} B`
}

export function sanitizeCsvCell(value: string): string {
  const safe = /^[=+\-@\t\r]/.test(value) ? `'${value}` : value
  if (/[",\n]/.test(safe)) {
    return `"${safe.replace(/"/g, '""')}"`
  }
  return safe
}

export function anonymizeRadarOverview(overview: RadarOverview): RadarOverview {
  const aliasByDeviceId = new Map<string, { label: string; ipToken: string; host: string }>()
  overview.devices.forEach((d, idx) => {
    const seq = String(idx + 1).padStart(2, '0')
    aliasByDeviceId.set(d.id, {
      label: `HOST-${seq}`,
      ipToken: `REDACTED-IP-${seq}`,
      host: `host-${seq}`,
    })
  })

  const anonymizedDevices: RadarDevice[] = overview.devices.map((d, idx) => {
    const seq = String(idx + 1).padStart(2, '0')
    const mapped = aliasByDeviceId.get(d.id) ?? {
      label: `HOST-${seq}`,
      ipToken: `REDACTED-IP-${seq}`,
      host: `host-${seq}`,
    }
    return {
      ...d,
      ip: mapped.ipToken,
      mac: 'MAC-REDACTED',
      hostname: mapped.host,
      label: mapped.label,
      owner: 'ANON',
      group: 'ANON-GROUP',
    }
  })

  const ipv4Re = /^\d{1,3}(?:\.\d{1,3}){3}$/
  const anonymizedObservations: RadarObservation[] = overview.observations.map((obs) => {
    const mapped = aliasByDeviceId.get(obs.deviceId)
    return {
      ...obs,
      sourceIp: mapped?.ipToken ?? 'REDACTED-IP-00',
      deviceLabel: mapped?.label ?? 'HOST-00',
      domain: ipv4Re.test(obs.domain) ? 'redacted-ip.internal' : obs.domain,
    }
  })

  const anonymizedCategories: RadarCategoryStat[] = overview.categories.map((cat) => ({
    ...cat,
    topDomains: cat.topDomains.map((dom) => (ipv4Re.test(dom) ? 'redacted-ip.internal' : dom)),
  }))

  return {
    ...overview,
    categories: anonymizedCategories,
    devices: anonymizedDevices,
    observations: anonymizedObservations,
  }
}

export function formatUsageReport(
  overview: RadarOverview,
  format: 'json' | 'csv' | 'markdown',
  options?: { anonymize?: boolean },
): { body: string; contentType: string } {
  const target = options?.anonymize ? anonymizeRadarOverview(overview) : overview

  if (format === 'json') {
    return {
      body: JSON.stringify(
        options?.anonymize ? { ...target, anonymized: true } : target,
        null,
        2,
      ),
      contentType: 'application/json; charset=utf-8',
    }
  }

  if (format === 'csv') {
    const header = 'device_label,owner,group,ip,mac,top_category,queries,rx_bytes,tx_bytes,total_mb'
    const rows = target.devices.map((d) => {
      const totalMb = ((d.rxBytes + d.txBytes) / (1024 * 1024)).toFixed(2)
      return [
        sanitizeCsvCell(d.label),
        sanitizeCsvCell(d.owner),
        sanitizeCsvCell(d.group),
        sanitizeCsvCell(d.ip),
        sanitizeCsvCell(d.mac),
        sanitizeCsvCell(d.topCategory),
        String(d.queryCount),
        String(d.rxBytes),
        String(d.txBytes),
        totalMb,
      ].join(',')
    })
    return {
      body: [header, ...rows].join('\n') + '\n',
      contentType: 'text/csv; charset=utf-8',
    }
  }

  const lines = [
    '# RADAR Usage Report',
    '',
    `- **Generated**: ${target.generatedAt}`,
    `- **Engine**: \`${target.engine}\` v${target.version}`,
    ...(options?.anonymize
      ? ['- **Privacy Mode**: Anonymized (Zero IP/MAC/Owner identifiers)']
      : []),
    `- **Total Bandwidth**: RX ${formatBytes(target.totalRxBytes)} / TX ${formatBytes(target.totalTxBytes)}`,
    `- **Active Devices**: ${target.activeDevices} | **Observed Signals**: ${target.totalSignals}`,
    `- **Top Observable Category**: ${target.topCategory} | **Peak Window**: ${target.peakHour}`,
    '',
    '## Observable Domain Categories',
    '',
    '| Category | Signals | Share | Bandwidth | Top Domains |',
    '| --- | ---: | ---: | ---: | --- |',
    ...target.categories.map(
      (c) =>
        `| ${c.category} | ${c.queries} | ${c.sharePct.toFixed(1)}% | ${formatBytes(c.totalBytes)} | ${c.topDomains.join(', ')} |`,
    ),
    '',
    '## Mapped Devices',
    '',
    '| Device | Owner | IP | Top Category | Signals | Bandwidth |',
    '| --- | --- | --- | --- | ---: | ---: |',
    ...target.devices.map(
      (d) =>
        `| ${d.label} | ${d.owner} | \`${d.ip}\` | ${d.topCategory} | ${d.queryCount} | ${formatBytes(d.rxBytes + d.txBytes)} |`,
    ),
    '',
    '_Note: Classification uses observable router metadata and domain signals only; HTTPS traffic is not decrypted._',
  ]
  return {
    body: lines.join('\n'),
    contentType: 'text/markdown; charset=utf-8',
  }
}
