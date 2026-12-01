import test from 'node:test'
import assert from 'node:assert/strict'
import {
  buildMailtoBrief,
  filterQuickRoutes,
  generateMikrotikScript,
  RADAR_SCENARIO_PRESETS,
  resolveContactTopic,
  validateRadarDaemonUrl,
  type QuickJumpRoute,
} from './workshop-utils'
import { parseMikrotikLines } from './radar-engine'
import { SlidingWindowRateLimiter } from './security/rate-limit'

test('resolveContactTopic maps exact and cross-locale query params safely', () => {
  const enTopics = ['Products', 'RADAR × E-ISP', 'CALO AI Router', 'Networking', 'Hosting', 'Software development', 'Automation', 'Maintenance', 'Other']
  const idTopics = ['Produk', 'RADAR × E-ISP', 'CALO AI Router', 'Jaringan', 'Hosting', 'Pengembangan perangkat lunak', 'Otomasi', 'Pemeliharaan', 'Lainnya']

  assert.equal(resolveContactTopic('Products', enTopics, 'Other'), 'Products')
  assert.equal(resolveContactTopic('e-isp', idTopics, 'Lainnya'), 'RADAR × E-ISP')
  assert.equal(resolveContactTopic('billing', enTopics, 'Other'), 'RADAR × E-ISP')
  assert.equal(resolveContactTopic('calo', idTopics, 'Lainnya'), 'CALO AI Router')
  assert.equal(resolveContactTopic('joki', enTopics, 'Other'), 'CALO AI Router')
  assert.equal(resolveContactTopic('radar', idTopics, 'Lainnya'), 'Produk')
  assert.equal(resolveContactTopic('connect', idTopics, 'Lainnya'), 'Jaringan')
  assert.equal(resolveContactTopic('unknown-value', enTopics, 'Other'), 'Other')
  assert.equal(resolveContactTopic(null, idTopics, 'Lainnya'), 'Lainnya')
})

test('buildMailtoBrief formats encoded subject, body, and plain-text copy cleanly', () => {
  const out = buildMailtoBrief({
    email: 'hello@avatar.net.id',
    name: 'Raka',
    fromEmail: 'raka@studio.id',
    topic: 'Produk',
    message: 'Mau coba RADAR di RB5009 studio.',
    locale: 'id',
  })

  assert.match(out.mailtoUrl, /^mailto:hello%40avatar\.net\.id\?subject=/)
  assert.match(out.mailtoUrl, /&body=/)
  assert.equal(out.subject, '[AVATAR / Produk] Raka')
  assert.match(out.plainText, /Mau coba RADAR di RB5009 studio\./)
})

test('generateMikrotikScript sanitizes host/port/identity and emits valid RouterOS rules', () => {
  const script = generateMikrotikScript({
    targetHost: '192.168.88.10; /system reboot',
    syslogPort: 5514,
    routerIdentity: 'rb5009 studio\n/quit',
    includeDhcp: true,
  })

  assert.ok(!script.includes(';'))
  assert.ok(!script.includes('/system reboot'))
  assert.match(script, /remote=192\.168\.88\.10/)
  assert.match(script, /remote-port=5514/)
  assert.match(script, /topics=dns,!packet/)
  assert.match(script, /topics=dhcp,info/)
})

test('all RADAR_SCENARIO_PRESETS parse cleanly with zero skipped lines', () => {
  for (const preset of RADAR_SCENARIO_PRESETS) {
    const parsed = parseMikrotikLines(preset.rawLog, preset.router, new Date('2026-12-01T10:00:00Z'))
    assert.equal(parsed.skipped, 0, `Preset ${preset.id} had skipped lines`)
    assert.ok(parsed.devices.length >= 2, `Preset ${preset.id} should contain devices`)
    assert.ok(parsed.observations.length >= 5, `Preset ${preset.id} should contain observations`)
  }
})

test('validateRadarDaemonUrl blocks metadata, link-local, IPv6-mapped, and 0.0.0.0 SSRF targets', () => {
  assert.equal(validateRadarDaemonUrl('http://127.0.0.1:8787/api/v1'), 'http://127.0.0.1:8787')
  assert.equal(validateRadarDaemonUrl('https://radar.internal.example:9443'), 'https://radar.internal.example:9443')
  assert.equal(validateRadarDaemonUrl('http://169.254.169.254/latest/meta-data'), null)
  assert.equal(validateRadarDaemonUrl('http://metadata.google.internal'), null)
  assert.equal(validateRadarDaemonUrl('http://0.0.0.0:8787'), null)
  assert.equal(validateRadarDaemonUrl('http://[fe80::1]:8787'), null)
  assert.equal(validateRadarDaemonUrl('http://[::ffff:169.254.169.254]/latest'), null)
  assert.equal(validateRadarDaemonUrl('http://[::]:8787'), null)
  assert.equal(validateRadarDaemonUrl('http://user:pass@127.0.0.1:8787'), null)
  assert.equal(validateRadarDaemonUrl('ftp://127.0.0.1:8787'), null)
})

test('filterQuickRoutes supports multi-token search across code, label, group, and keywords', () => {
  const routes: QuickJumpRoute[] = [
    { code: '01', label: 'RADAR — Live Workbench', href: '/id/products/radar', group: 'Products', keywords: ['mikrotik', 'dns'] },
    { code: '02', label: 'E-ISP — Billing ISP Portabel', href: '/id/products/e-isp', group: 'Products', keywords: ['qris', 'pppoe'] },
    { code: '03', label: 'CALO — Layanan Model AI Publik MoE', href: '/id/products/calo', group: 'Products', keywords: ['moe', 'dukun-kode'] },
    { code: '6B', label: 'Brand Kit & Paket Aset PNG', href: '/id/about#asset-pack', group: 'About', keywords: ['png', 'risograph', 'logo'] },
  ]

  assert.equal(filterQuickRoutes(routes, '').length, 4)
  assert.deepEqual(filterQuickRoutes(routes, 'qris').map((r) => r.code), ['02'])
  assert.deepEqual(filterQuickRoutes(routes, 'dukun moe').map((r) => r.code), ['03'])
  assert.deepEqual(filterQuickRoutes(routes, '6b png').map((r) => r.code), ['6B'])
  assert.equal(filterQuickRoutes(routes, 'nonexistent-route-xyz').length, 0)
})

test('SlidingWindowRateLimiter enforces request ceiling and recovers after window expiry', () => {
  const limiter = new SlidingWindowRateLimiter(2, 10_000)
  const r1 = limiter.check('10.0.0.1', 1_000)
  const r2 = limiter.check('10.0.0.1', 2_000)
  const r3 = limiter.check('10.0.0.1', 3_000)
  const r4 = limiter.check('10.0.0.1', 12_500)

  assert.equal(r1.allowed, true)
  assert.equal(r1.remaining, 1)
  assert.equal(r2.allowed, true)
  assert.equal(r2.remaining, 0)
  assert.equal(r3.allowed, false)
  assert.ok(r3.retryAfterSeconds >= 8)
  assert.equal(r4.allowed, true)
})
