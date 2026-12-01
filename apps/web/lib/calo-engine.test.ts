import test from 'node:test'
import assert from 'node:assert/strict'
import {
  buildCaloSnippets,
  buildSimulatedCaloReply,
  CALO_ALIASES,
  CaloRateLimiter,
  estimateTokens,
  findCaloAlias,
  mintGuestKey,
} from './calo-engine'

test('CALO_ALIASES defines all 5 tongkrongan aliases including penipu-halu satire detector', () => {
  const ids = CALO_ALIASES.map((a) => a.id)
  assert.deepEqual(ids, [
    'calo-kilat',
    'joki-naskah',
    'dukun-kode',
    'adem-adab',
    'penipu-halu',
  ])

  const satire = findCaloAlias('penipu-halu')
  assert.ok(satire)
  assert.equal(satire.moeLaneId, 'moe-audit-05')
  assert.equal(satire.moeFallbackLaneId, 'moe-failover-standby')
  assert.equal(satire.thinkingHigh, true)
  assert.match(satire.systemInstruction, /ANTI-TIPU|JUJUR/i)
})

test('mintGuestKey generates clean prefixed guest keys', () => {
  const key = mintGuestKey()
  assert.match(key, /^calo-guest-[a-f0-9]{10}$/)
  assert.equal(mintGuestKey('DEADBEEF99'), 'calo-guest-deadbeef99')
})

test('CaloRateLimiter enforces 6 RPM sliding window and returns 429 retryAfterSec on 7th hit', () => {
  const limiter = new CaloRateLimiter(6, 30)
  const key = 'calo-guest-aabbccdd01'
  const baseTime = Date.UTC(2026, 11, 1, 10, 0, 0)

  for (let i = 0; i < 6; i += 1) {
    const res = limiter.allow(key, baseTime + i * 2000)
    assert.equal(res.allowed, true, `request #${i + 1} should pass`)
    assert.equal(res.quota.rpmRemaining, 6 - (i + 1))
    assert.equal(res.quota.dailyRemaining, 30 - (i + 1))
  }

  const blocked = limiter.allow(key, baseTime + 15_000)
  assert.equal(blocked.allowed, false)
  assert.equal(blocked.reason, 'rpm_exceeded')
  assert.equal(blocked.quota.rpmRemaining, 0)
  assert.ok(blocked.quota.retryAfterSec >= 40 && blocked.quota.retryAfterSec <= 60)

  // After 61 seconds from the first request, the sliding window opens again
  const recovered = limiter.allow(key, baseTime + 61_000)
  assert.equal(recovered.allowed, true)
  assert.equal(recovered.quota.dailyUsed, 7)
})

test('CaloRateLimiter enforces daily cap and resets across UTC day boundary', () => {
  const limiter = new CaloRateLimiter(100, 3)
  const key = 'calo-guest-daycap0001'
  const day1 = Date.UTC(2026, 11, 1, 23, 55, 0)

  assert.equal(limiter.allow(key, day1).allowed, true)
  assert.equal(limiter.allow(key, day1 + 1000).allowed, true)
  assert.equal(limiter.allow(key, day1 + 2000).allowed, true)

  const blocked = limiter.allow(key, day1 + 3000)
  assert.equal(blocked.allowed, false)
  assert.equal(blocked.reason, 'daily_exceeded')
  assert.equal(blocked.quota.dailyRemaining, 0)
  assert.ok(blocked.quota.retryAfterSec > 0)

  // Next UTC day resets daily counter cleanly
  const day2 = Date.UTC(2026, 11, 2, 0, 1, 0)
  const freshDay = limiter.allow(key, day2)
  assert.equal(freshDay.allowed, true)
  assert.equal(freshDay.quota.dailyUsed, 1)
  assert.equal(freshDay.quota.dailyRemaining, 2)
})

test('buildSimulatedCaloReply labels MoE preview and failover cleanly with zero vendor leaks', () => {
  const alias = findCaloAlias('penipu-halu')!
  const normal = buildSimulatedCaloReply(alias, 'Audit klaim AI 900% omzet', false, 'id')
  assert.match(normal, /MoE/i)
  assert.match(normal, /penipu-halu/i)
  assert.match(normal, /moe-audit-05/)
  assert.doesNotMatch(normal, /FAILOVER MoE AKTIF/)
  assert.doesNotMatch(normal, /gemini|apps\/calo/i)

  const failover = buildSimulatedCaloReply(alias, 'Audit klaim AI 900% omzet', true, 'id')
  assert.match(failover, /FAILOVER MoE AKTIF/)
  assert.match(failover, /moe-failover-standby/)
  assert.doesNotMatch(failover, /gemini|apps\/calo/i)
})

test('buildCaloSnippets outputs valid OpenAI-compatible cURL, TS, and Python snippets', () => {
  const snippets = buildCaloSnippets('https://avatar.net.id/', 'calo-guest-1234567890', 'dukun-kode')
  assert.match(snippets.curl, /https:\/\/avatar\.net\.id\/api\/calo\/v1\/chat\/completions/)
  assert.match(snippets.curl, /Authorization: Bearer calo-guest-1234567890/)
  assert.match(snippets.curl, /"model": "dukun-kode"/)
  assert.match(snippets.typescript, /baseURL: "https:\/\/avatar\.net\.id\/api\/calo\/v1"/)
  assert.match(snippets.python, /base_url="https:\/\/avatar\.net\.id\/api\/calo\/v1"/)
  assert.ok(estimateTokens(snippets.curl) > 10)
})
