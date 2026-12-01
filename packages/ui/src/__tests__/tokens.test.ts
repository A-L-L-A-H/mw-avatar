import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { AVATAR_BRAND_HEX, AVATAR_TOKENS } from '../tokens'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const UI_DIR = path.resolve(__dirname, '../..')

function hexToRgb(hex: string): [number, number, number] {
  const clean = hex.replace('#', '')
  const r = Number.parseInt(clean.slice(0, 2), 16)
  const g = Number.parseInt(clean.slice(2, 4), 16)
  const b = Number.parseInt(clean.slice(4, 6), 16)
  return [r, g, b]
}

function relativeLuminance(hex: string): number {
  const [r, g, b] = hexToRgb(hex).map((channel) => {
    const s = channel / 255
    return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

function contrastRatio(fg: string, bg: string): number {
  const l1 = relativeLuminance(fg)
  const l2 = relativeLuminance(bg)
  const lighter = Math.max(l1, l2)
  const darker = Math.min(l1, l2)
  return (lighter + 0.05) / (darker + 0.05)
}

test('W3C DTCG 2025.10 schema contains all 5 architecture layers', () => {
  const raw = JSON.parse(fs.readFileSync(path.join(UI_DIR, 'tokens.json'), 'utf8'))
  assert.match(raw.$schema, /designtokens\.org\/tr\/2025\.10/)
  assert.ok(raw.brand, 'Layer 1 (brand) missing')
  assert.ok(raw.primitive, 'Layer 2 (primitive) missing')
  assert.ok(raw.semantic, 'Layer 3 (semantic) missing')
  assert.ok(raw.component, 'Layer 4 (component) missing')
  assert.ok(raw.experience, 'Layer 5 (experience) missing')
})

test('Canonical AVATAR heritage invariants are strictly enforced', () => {
  assert.equal(AVATAR_BRAND_HEX.merah, '#CE1126')
  assert.equal(AVATAR_BRAND_HEX.perak, '#E6E2D8', 'Perak Kapur must remain canonical #E6E2D8')
  assert.equal(AVATAR_BRAND_HEX.obsidian, '#111214')
  assert.equal(AVATAR_BRAND_HEX.paper, '#FAF9F7')
  assert.equal(AVATAR_TOKENS.brand.geometry.splitAngle, '-22deg')
  assert.equal(AVATAR_TOKENS.brand.geometry.slashAngle, '-68deg')
  assert.equal(AVATAR_TOKENS.brand.geometry.borderRadius, '0px')
  assert.equal(AVATAR_TOKENS.component.button.radius, '0px')
  assert.equal(AVATAR_TOKENS.component.input.radius, '0px')
  assert.equal(AVATAR_TOKENS.component.plate.radius, '0px')
})

test('Light and dark semantic token layers have exact key parity', () => {
  const lightKeys = Object.keys(AVATAR_TOKENS.semantic.light).sort()
  const darkKeys = Object.keys(AVATAR_TOKENS.semantic.dark).sort()
  assert.deepEqual(lightKeys, darkKeys)
  assert.ok(lightKeys.length >= 20, 'Expected comprehensive semantic token coverage')
})

test('Generated tokens.css has zero unresolved DTCG braces and defines both themes', () => {
  const css = fs.readFileSync(path.join(UI_DIR, 'tokens.css'), 'utf8')
  assert.doesNotMatch(css, /\{[a-zA-Z0-9._-]+\}/, 'Unresolved token reference leaked into tokens.css')
  assert.match(css, /:root\s*\{/)
  assert.match(css, /:root\[data-theme='dark'\]/)
  assert.match(css, /--merah:\s*#CE1126;/i)
  assert.match(css, /--perak:\s*#E6E2D8;/i)
})

test('WCAG 2.1 contrast ratios pass AA/AAA targets across light and dark modes', () => {
  const { light, dark } = AVATAR_TOKENS.semantic

  // Light mode core pairs
  assert.ok(contrastRatio(light.ink, light.paper) >= 14, 'Light ink on paper must exceed AAA (14:1+)')
  assert.ok(contrastRatio(light.muted, light.paper) >= 7.0, 'Light muted text on paper must exceed AAA (7:1+)')
  assert.ok(contrastRatio(light.dust, light.paper) >= 5.0, 'Light dust label on paper must exceed AA (5:1+)')
  assert.ok(contrastRatio(light.merah, light.paper) >= 5.0, 'Sang Saka Merah on paper must exceed AA (5:1+)')
  assert.ok(contrastRatio(light.putih, light.merah) >= 5.0, 'Putih on Sang Saka Merah CTA must exceed AA')
  assert.ok(contrastRatio(light.statusOk, light.paper) >= 6.0, 'Light status-ok on paper must exceed AA')
  assert.ok(contrastRatio(light.statusWarn, light.paper) >= 5.0, 'Light status-warn on paper must exceed AA')
  assert.ok(contrastRatio(light.statusAlert, light.paper) >= 5.0, 'Light status-alert on paper must exceed AA')
  assert.ok(contrastRatio(light.statusInfo, light.paper) >= 7.0, 'Light status-info on paper must exceed AA')

  // Dark mode core pairs
  assert.ok(contrastRatio(dark.ink, dark.paper) >= 14, 'Dark ink on obsidian paper must exceed AAA')
  assert.ok(contrastRatio(dark.muted, dark.paper) >= 10.0, 'Dark muted text on obsidian paper must exceed AAA')
  assert.ok(contrastRatio(dark.dust, dark.paper) >= 7.0, 'Dark dust text on obsidian paper must exceed AAA')
  assert.ok(contrastRatio(dark.merahOnDark, dark.paper) >= 5.5, 'Lifted Merah on dark must exceed AA (5.5:1+)')
  assert.ok(contrastRatio(dark.merahOnDark, dark.surface) >= 5.0, 'Lifted Merah on dark surface must exceed AA')
  assert.ok(contrastRatio(dark.putih, dark.merah) >= 4.5, 'Putih on dark Merah CTA must pass WCAG AA')
  assert.ok(contrastRatio(dark.statusOk, dark.paper) >= 9.0, 'Dark status-ok on paper must exceed AAA')
  assert.ok(contrastRatio(dark.statusWarn, dark.paper) >= 9.0, 'Dark status-warn on paper must exceed AAA')
  assert.ok(contrastRatio(dark.statusAlert, dark.paper) >= 5.5, 'Dark status-alert on paper must exceed AA')
  assert.ok(contrastRatio(dark.statusInfo, dark.paper) >= 10.0, 'Dark status-info on paper must exceed AAA')
})
