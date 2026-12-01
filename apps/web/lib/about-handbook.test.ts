import test from 'node:test'
import assert from 'node:assert/strict'
import {
  ADMIN_ONBOARDING_STEPS,
  AVATAR_RED_LINES,
  BRAND_ASSET_MANIFEST,
  BRAND_COLOR_TOKENS,
  CALO_MOE_PROFILES,
  ECOSYSTEM_CARDS,
  HANDBOOK_CHAPTERS,
  USER_ONBOARDING_STEPS,
  calculateChecklistProgress,
  countAssetsByCategory,
  filterBrandAssets,
  getHandbookHeroCopy,
  parseOnboardingProgress,
  serializeOnboardingProgress,
} from './about-handbook'

test('HANDBOOK_CHAPTERS covers all 5 ordered narrative and onboarding chapters', () => {
  assert.deepEqual(
    HANDBOOK_CHAPTERS.map((c) => c.id),
    ['story', 'ecosystem', 'user-onboarding', 'admin-onboarding', 'asset-pack'],
  )
  assert.equal(AVATAR_RED_LINES.id.length, AVATAR_RED_LINES.en.length)
  assert.equal(getHandbookHeroCopy('id').summaryStrip.length, 4)
  assert.equal(getHandbookHeroCopy('en').summaryStrip.length, 4)
})

test('CALO MoE narrative and handbook never disclose external AI vendor names or local CALO app promises', () => {
  const serialized = JSON.stringify({
    redLines: AVATAR_RED_LINES,
    ecosystem: ECOSYSTEM_CARDS,
    caloProfiles: CALO_MOE_PROFILES,
    userSteps: USER_ONBOARDING_STEPS,
    adminSteps: ADMIN_ONBOARDING_STEPS,
    assets: BRAND_ASSET_MANIFEST,
  })
  assert.doesNotMatch(serialized, /gemini|claude|anthropic|llama|mistral|deepseek/i)
  assert.doesNotMatch(serialized, /apps\/calo|go run \.\/cmd\/calo/i)
  assert.equal(CALO_MOE_PROFILES.length, 5)
  assert.deepEqual(
    CALO_MOE_PROFILES.map((p) => p.alias),
    ['calo-kilat', 'joki-naskah', 'dukun-kode', 'adem-adab', 'penipu-halu'],
  )
})

test('BRAND_ASSET_MANIFEST defines valid downloadable PNG paths and dimensions across all categories', () => {
  assert.equal(BRAND_ASSET_MANIFEST.length, 18)
  const counts = countAssetsByCategory(BRAND_ASSET_MANIFEST)
  assert.equal(counts.all, 18)
  assert.equal(counts.logos, 6)
  assert.equal(counts.editorial, 6)
  assert.equal(counts.apps, 4)
  assert.equal(counts.social, 2)

  for (const asset of BRAND_ASSET_MANIFEST) {
    assert.match(asset.src, /^\/brand\/pack\/[a-z0-9-]+\.png$/)
    assert.match(asset.filename, /^[a-z0-9-]+\.png$/)
    assert.ok(asset.width > 0 && asset.height > 0)
  }
  assert.equal(BRAND_COLOR_TOKENS.length, 4)
})

test('filterBrandAssets filters cleanly by category and product', () => {
  assert.equal(filterBrandAssets(BRAND_ASSET_MANIFEST, 'all', 'all').length, 18)
  assert.equal(filterBrandAssets(BRAND_ASSET_MANIFEST, 'apps', 'all').length, 4)
  assert.equal(filterBrandAssets(BRAND_ASSET_MANIFEST, 'all', 'calo').length, 2)
  assert.equal(filterBrandAssets(BRAND_ASSET_MANIFEST, 'editorial', 'radar').length, 1)
  assert.equal(filterBrandAssets(BRAND_ASSET_MANIFEST, 'logos', 'e-isp').length, 0)
})

test('onboarding checklist progress math and JSON serialization round-trip cleanly', () => {
  const empty = calculateChecklistProgress(USER_ONBOARDING_STEPS, {})
  assert.deepEqual(empty, { completed: 0, total: 5, percent: 0 })

  const partialMap = {
    [USER_ONBOARDING_STEPS[0].id]: true,
    [USER_ONBOARDING_STEPS[2].id]: true,
    [ADMIN_ONBOARDING_STEPS[0].id]: true,
  }
  const userProgress = calculateChecklistProgress(USER_ONBOARDING_STEPS, partialMap)
  assert.deepEqual(userProgress, { completed: 2, total: 5, percent: 40 })

  const adminProgress = calculateChecklistProgress(ADMIN_ONBOARDING_STEPS, partialMap)
  assert.deepEqual(adminProgress, { completed: 1, total: 5, percent: 20 })

  const encoded = serializeOnboardingProgress({ a: true, b: false, c: true })
  assert.deepEqual(parseOnboardingProgress(encoded), { a: true, c: true })
  assert.deepEqual(parseOnboardingProgress('not-json'), {})
  assert.deepEqual(parseOnboardingProgress(null), {})
})
