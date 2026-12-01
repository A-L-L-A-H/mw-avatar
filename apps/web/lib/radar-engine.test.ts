import test from 'node:test'
import assert from 'node:assert/strict'
import {
  buildRadarOverview,
  classifyDomain,
  createSeedDataset,
  formatUsageReport,
  normalizeDomain,
  parseMikrotikLines,
  sanitizeCsvCell,
} from './radar-engine'

test('normalizeDomain strips schemes, ports, paths, and trailing dots', () => {
  assert.equal(normalizeDomain('  API.GitHub.COM. '), 'api.github.com')
  assert.equal(normalizeDomain('https://rr1.googlevideo.com/videoplayback'), 'rr1.googlevideo.com')
  assert.equal(normalizeDomain('http://router.lan:8080/rest'), 'router.lan')
  assert.equal(normalizeDomain('   '), '')
})

test('classifyDomain categorizes observable domains accurately without HTTPS decryption', () => {
  assert.equal(classifyDomain('api.github.com').category, 'Dev & Cloud')
  assert.equal(classifyDomain('rr4---sn.googlevideo.com').category, 'Streaming')
  assert.equal(classifyDomain('graph.instagram.com').category, 'Social')
  assert.equal(classifyDomain('g.whatsapp.net').category, 'Messaging')
  assert.equal(classifyDomain('docs.google.com').category, 'Productivity')
  assert.equal(classifyDomain('doubleclick.net').category, 'Telemetry & Ads')
  assert.equal(classifyDomain('nas.lan').category, 'Local Network')
  assert.equal(classifyDomain('unknown-domain.example').category, 'Unclassified')
})

test('parseMikrotikLines parses DNS, DHCP, syslog KV, and CSV lines while tracking skipped rows', () => {
  const sample = [
    '# comment line',
    'dhcp,info defconf assigned 192.168.88.64 for E4:8D:8C:22:19:01 bench-pc',
    'dns,packet query from 192.168.88.64: #9921 api.github.com. A',
    '2026-12-01T10:12:00Z rb5009 src=192.168.88.47 domain=rr3---sn.googlevideo.com rx=18432000 tx=420000',
    '192.168.88.21,www.figma.com,19200000,4800000',
    'unparseable gibberish line',
  ].join('\n')

  const fixed = new Date('2026-12-01T12:00:00Z')
  const parsed = parseMikrotikLines(sample, 'rb5009-hq', fixed)

  assert.equal(parsed.devices.length, 1)
  assert.equal(parsed.devices[0].hostname, 'bench-pc')
  assert.equal(parsed.devices[0].mac, 'E4:8D:8C:22:19:01')

  assert.equal(parsed.observations.length, 3)
  assert.equal(parsed.observations[0].category, 'Dev & Cloud')
  assert.equal(parsed.observations[1].category, 'Streaming')
  assert.equal(parsed.observations[1].rxBytes, 18432000)
  assert.equal(parsed.observations[2].category, 'Productivity')
  assert.equal(parsed.skipped, 1)
})

test('buildRadarOverview aggregates totals, devices, categories, and 12-hour traffic buckets', () => {
  const fixed = new Date('2026-12-01T12:00:00Z')
  const { devices, observations } = createSeedDataset(fixed)
  const overview = buildRadarOverview(devices, observations, fixed)

  assert.equal(overview.activeDevices, 5)
  assert.equal(overview.totalSignals, 20)
  assert.ok(overview.totalRxBytes > 0)
  assert.ok(overview.totalTxBytes > 0)
  assert.equal(overview.trafficSeries.length, 12)
  assert.ok(overview.categories.length >= 5)
})

test('formatUsageReport generates markdown, json, and CSV with formula injection protection', () => {
  assert.equal(sanitizeCsvCell('=CMD()'), "'=CMD()")
  assert.equal(sanitizeCsvCell('+123'), "'+123")
  assert.equal(sanitizeCsvCell('Normal Label'), 'Normal Label')

  const fixed = new Date('2026-12-01T12:00:00Z')
  const { devices, observations } = createSeedDataset(fixed)
  const overview = buildRadarOverview(devices, observations, fixed)

  const md = formatUsageReport(overview, 'markdown')
  assert.ok(md.body.includes('# RADAR Usage Report'))
  assert.ok(md.body.includes('HTTPS traffic is not decrypted'))

  const csv = formatUsageReport(overview, 'csv')
  assert.ok(csv.body.startsWith('device_label,owner,group,ip,mac'))

  const json = formatUsageReport(overview, 'json')
  const parsed = JSON.parse(json.body)
  assert.equal(parsed.activeDevices, 5)
})
