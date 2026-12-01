#!/usr/bin/env node
/**
 * AVATAR Design Token Compiler (W3C DTCG 2025.10 -> CSS Custom Properties + Typed TS)
 * Single source of truth: packages/ui/tokens.json
 *
 * Usage:
 *   node scripts/build-tokens.mjs         # Compile packages/ui/tokens.css and packages/ui/src/tokens.ts
 *   node scripts/build-tokens.mjs --check # Verify generated outputs match tokens.json (CI drift guard)
 */

import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.resolve(__dirname, '..')
const TOKENS_JSON_PATH = path.join(ROOT, 'packages/ui/tokens.json')
const TOKENS_CSS_PATH = path.join(ROOT, 'packages/ui/tokens.css')
const TOKENS_TS_PATH = path.join(ROOT, 'packages/ui/src/tokens.ts')

const raw = JSON.parse(fs.readFileSync(TOKENS_JSON_PATH, 'utf8'))

function lookupPath(obj, dotPath) {
  return dotPath.split('.').reduce((acc, part) => (acc && part in acc ? acc[part] : undefined), obj)
}

function resolveValue(val, depth = 0) {
  if (depth > 12) {
    throw new Error(`Circular design token reference detected: ${String(val)}`)
  }
  if (typeof val === 'string') {
    const match = val.match(/^\{([a-zA-Z0-9._-]+)\}$/)
    if (match) {
      const target = lookupPath(raw, match[1])
      if (!target || typeof target !== 'object' || !('$value' in target)) {
        throw new Error(`Unresolved design token reference: ${val}`)
      }
      return resolveValue(target.$value, depth + 1)
    }
  }
  return val
}

function resolveGroup(group) {
  const out = {}
  for (const [key, entry] of Object.entries(group)) {
    if (entry && typeof entry === 'object' && '$value' in entry) {
      out[key] = resolveValue(entry.$value)
    } else if (entry && typeof entry === 'object') {
      out[key] = resolveGroup(entry)
    }
  }
  return out
}

function camelToKebab(str) {
  return str.replace(/([a-z0-9])([A-Z])/g, '$1-$2').toLowerCase()
}

function formatCssValue(val) {
  if (Array.isArray(val) && val.length === 4 && val.every((n) => typeof n === 'number')) {
    return `cubic-bezier(${val.join(', ')})`
  }
  return String(val)
}

const resolved = {
  meta: raw.meta,
  brand: resolveGroup(raw.brand),
  primitive: resolveGroup(raw.primitive),
  semantic: resolveGroup(raw.semantic),
  component: resolveGroup(raw.component),
  experience: raw.experience,
}

function buildCss() {
  const light = resolved.semantic.light
  const dark = resolved.semantic.dark
  const space = resolved.primitive.space
  const size = resolved.primitive.size
  const border = resolved.primitive.borderWidth
  const shadow = resolved.primitive.shadow
  const typo = resolved.primitive.typography
  const opacity = resolved.primitive.opacity
  const zIndex = resolved.primitive.zIndex
  const motion = resolved.primitive.motion
  const comp = resolved.component

  const spaceLines = Object.entries(space)
    .map(([k, v]) => `  --space-${k}: ${v};`)
    .join('\n')

  const zLines = Object.entries(zIndex)
    .map(([k, v]) => `  --z-${camelToKebab(k)}: ${v};`)
    .join('\n')

  const compLines = [
    `  --btn-radius: ${comp.button.radius};`,
    `  --btn-min-height: ${comp.button.minHeight};`,
    `  --btn-pad-x: ${comp.button.paddingX};`,
    `  --btn-pad-y: ${comp.button.paddingY};`,
    `  --btn-press-offset: ${comp.button.pressOffset};`,
    `  --input-radius: ${comp.input.radius};`,
    `  --input-min-height: ${comp.input.minHeight};`,
    `  --input-pad-x: ${comp.input.paddingX};`,
    `  --plate-radius: ${comp.plate.radius};`,
    `  --plate-pad: ${comp.plate.padding};`,
    `  --plate-top-rule: ${comp.plate.topRuleWidth};`,
    `  --nav-height: ${comp.nav.height};`,
    `  --nav-horizon: ${comp.nav.horizonWidth};`,
    `  --table-cell-x: ${comp.table.cellPaddingX};`,
    `  --table-cell-y: ${comp.table.cellPaddingY};`,
  ].join('\n')

  return `/* ==========================================================================
   AVATAR Shared Design Tokens (@avatar/ui) — AUTO-GENERATED
   Source: packages/ui/tokens.json (W3C DTCG 2025.10, v${resolved.meta.version})
   Direction: ${resolved.meta.direction}
   DO NOT EDIT MANUALLY — run \`npm run tokens:build\` after editing tokens.json
   ========================================================================== */

:root {
  /* Layer 1 & 3: Semantic Sang Saka Merah Putih + Archival Paper (Light) */
  --merah: ${light.merah};
  --merah-deep: ${light.merahDeep};
  --merah-on-dark: ${light.merahOnDark};
  --putih: ${light.putih};
  --perak: ${light.perak};
  --perak-deep: ${light.perakDeep};

  --ink: ${light.ink};
  --paper: ${light.paper};
  --surface: ${light.surface};
  --surface-strong: ${light.surfaceStrong};
  --accent-fg: ${light.accentFg};

  --dust: ${light.dust};
  --muted: ${light.muted};
  --line: ${light.line};
  --line-strong: ${light.lineStrong};

  /* Obsidian Instrument Chassis Tokens */
  --surface-obsidian: ${light.surfaceObsidian};
  --surface-obsidian-elevated: ${light.surfaceObsidianElevated};
  --ink-on-dark: ${light.inkOnDark};
  --muted-on-dark: ${light.mutedOnDark};
  --line-on-dark: ${light.lineOnDark};
  --focus-ring: ${light.focusRing};

  /* Operational Semantic Accents (always paired with explicit label + 22deg bar) */
  --status-ok: ${light.statusOk};
  --status-warn: ${light.statusWarn};
  --status-alert: ${light.statusAlert};
  --status-info: ${light.statusInfo};

  /* @deprecated Legacy accent aliases retained strictly for external compatibility */
  --acid: var(--merah);
  --orange: var(--merah);

  /* Layer 2: Signature 22deg Split-A Geometry & Tactile Press Primitives */
  --split-angle: ${resolved.brand.geometry.splitAngle};
  --split-slash-angle: ${resolved.brand.geometry.slashAngle};
  --radius-strict: ${resolved.brand.geometry.borderRadius};
  --border-hairline: ${border.hairline};
  --border-structural: ${border.structural};
  --border-horizon: ${border.horizon};
  --shadow-press-sm: ${shadow.pressSm};
  --shadow-press-md: ${shadow.pressMd};
  --shadow-press-merah: ${shadow.pressMerah};
  --shadow-press-light: ${shadow.pressLight};

  /* Spacing Scale (4px Base) */
${spaceLines}

  /* Layout & Touch Constraints */
  --size-touch-min: ${size.touchMin};
  --size-header-height: ${size.headerHeight};
  --size-container-max: ${size.containerMax};
  --size-measure-max: ${size.measureMax};

  /* Typography Families, Scale & Optical Rhythm */
  --display: ${typo.family.display};
  --sans: ${typo.family.sans};
  --mono: ${typo.family.mono};
  --type-micro: ${typo.scale.micro};
  --type-caption: ${typo.scale.caption};
  --type-label: ${typo.scale.label};
  --type-body-sm: ${typo.scale.bodySm};
  --type-body: ${typo.scale.body};
  --type-lead: ${typo.scale.lead};
  --type-h3: ${typo.scale.h3};
  --type-h2: ${typo.scale.h2};
  --type-h1: ${typo.scale.h1};
  --type-hero: ${typo.scale.hero};
  --leading-display: ${typo.lineHeight.display};
  --leading-heading: ${typo.lineHeight.heading};
  --leading-snug: ${typo.lineHeight.snug};
  --leading-body: ${typo.lineHeight.body};
  --leading-mono: ${typo.lineHeight.mono};
  --tracking-display: ${typo.tracking.display};
  --tracking-body: ${light.trackingBody};
  --tracking-kicker: ${typo.tracking.kicker};
  --tracking-serial: ${typo.tracking.serial};

  /* Opacity & Elevation Z-Index */
  --opacity-disabled: ${opacity.disabled};
  --opacity-subtle: ${opacity.subtle};
${zLines}

  /* Motion Cadence (Mechanical Detent & Shutter) */
  --motion-instant: ${motion.duration.instant};
  --motion-snap: ${motion.duration.snap};
  --motion-press: ${motion.duration.press};
  --motion-shutter: ${motion.duration.shutter};
  --motion-editorial: ${motion.duration.editorial};
  --ease-mechanical: ${formatCssValue(motion.easing.mechanical)};
  --ease-detent: ${formatCssValue(motion.easing.detent)};
  --ease-exit: ${formatCssValue(motion.easing.exit)};

  /* Layer 4: Component Tokens */
${compLines}

  color-scheme: light;
}

:root[data-theme='dark'],
:root.dark {
  --merah: ${dark.merah};
  --merah-deep: ${dark.merahDeep};
  --merah-on-dark: ${dark.merahOnDark};
  --putih: ${dark.putih};
  --perak: ${dark.perak};
  --perak-deep: ${dark.perakDeep};

  --ink: ${dark.ink};
  --paper: ${dark.paper};
  --surface: ${dark.surface};
  --surface-strong: ${dark.surfaceStrong};
  --accent-fg: ${dark.accentFg};

  --dust: ${dark.dust};
  --muted: ${dark.muted};
  --line: ${dark.line};
  --line-strong: ${dark.lineStrong};

  --surface-obsidian: ${dark.surfaceObsidian};
  --surface-obsidian-elevated: ${dark.surfaceObsidianElevated};
  --ink-on-dark: ${dark.inkOnDark};
  --muted-on-dark: ${dark.mutedOnDark};
  --line-on-dark: ${dark.lineOnDark};
  --focus-ring: ${dark.focusRing};

  --status-ok: ${dark.statusOk};
  --status-warn: ${dark.statusWarn};
  --status-alert: ${dark.statusAlert};
  --status-info: ${dark.statusInfo};

  /* @deprecated Legacy accent aliases */
  --acid: var(--merah);
  --orange: var(--merah-on-dark);

  /* APCA optical compensation for light text on dark obsidian */
  --tracking-body: ${dark.trackingBody};

  color-scheme: dark;
}
`
}

function buildTs() {
  return `// AUTO-GENERATED by scripts/build-tokens.mjs from packages/ui/tokens.json
// Do not edit manually — run \`npm run tokens:build\` after modifying tokens.json.

export const AVATAR_TOKENS = ${JSON.stringify(resolved, null, 2)} as const

export type AvatarTokenSchema = typeof AVATAR_TOKENS
export type AvatarThemeMode = keyof typeof AVATAR_TOKENS.semantic
export type AvatarSemanticTokens = (typeof AVATAR_TOKENS.semantic)[AvatarThemeMode]

/**
 * Canonical brand hexes for contexts that cannot evaluate CSS custom properties
 * (e.g. PNG/SVG asset exports, OpenGraph images, print plates).
 */
export const AVATAR_BRAND_HEX = {
  merah: AVATAR_TOKENS.brand.color.merah,
  merahDark: AVATAR_TOKENS.brand.color.merahDark,
  merahDeep: AVATAR_TOKENS.brand.color.merahDeep,
  merahOnDark: AVATAR_TOKENS.brand.color.merahOnDark,
  perak: AVATAR_TOKENS.brand.color.perak,
  perakBright: AVATAR_TOKENS.brand.color.perakBright,
  perakDeep: AVATAR_TOKENS.brand.color.perakDeep,
  paper: AVATAR_TOKENS.brand.color.paper,
  surface: AVATAR_TOKENS.brand.color.surface,
  obsidian: AVATAR_TOKENS.brand.color.obsidian,
  obsidianPaper: AVATAR_TOKENS.brand.color.obsidianPaper,
  obsidianElevated: AVATAR_TOKENS.brand.color.obsidianElevated,
  putih: AVATAR_TOKENS.brand.color.putih,
} as const
`
}

const nextCss = buildCss()
const nextTs = buildTs()
const checkOnly = process.argv.includes('--check')

if (checkOnly) {
  const curCss = fs.existsSync(TOKENS_CSS_PATH) ? fs.readFileSync(TOKENS_CSS_PATH, 'utf8') : ''
  const curTs = fs.existsSync(TOKENS_TS_PATH) ? fs.readFileSync(TOKENS_TS_PATH, 'utf8') : ''
  const drifted = []
  if (curCss !== nextCss) drifted.push('packages/ui/tokens.css')
  if (curTs !== nextTs) drifted.push('packages/ui/src/tokens.ts')
  if (drifted.length > 0) {
    console.error(`Design token drift detected in: ${drifted.join(', ')}. Run \`npm run tokens:build\`.`)
    process.exit(1)
  }
  console.log('AVATAR design tokens verified: packages/ui/tokens.css & packages/ui/src/tokens.ts are in sync.')
  process.exit(0)
}

fs.writeFileSync(TOKENS_CSS_PATH, nextCss, 'utf8')
fs.writeFileSync(TOKENS_TS_PATH, nextTs, 'utf8')
console.log('Compiled AVATAR W3C DTCG 2025.10 tokens -> packages/ui/tokens.css & packages/ui/src/tokens.ts')
