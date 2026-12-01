import { execFileSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'
import { createRequire } from 'node:module'

const require = createRequire(import.meta.url)
const { ImageResponse } = require('next/dist/compiled/@vercel/og/index.node.js')

const ROOT = process.cwd()
const OUT_DIR = path.join(ROOT, 'apps/web/public/brand/pack')
const SRC_ART_DIR = path.join(ROOT, 'src/assets/images')

fs.mkdirSync(OUT_DIR, { recursive: true })

const fontDisplayBold = fs.readFileSync('/usr/share/fonts/truetype/liberation/LiberationSansNarrow-Bold.ttf')
const fontSansReg = fs.readFileSync('/usr/share/fonts/truetype/liberation/LiberationSans-Regular.ttf')
const fontSansBold = fs.readFileSync('/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf')
const fontMonoBold = fs.readFileSync('/usr/share/fonts/truetype/jetbrains-mono/JetBrainsMono-Bold.ttf')
const fontMonoMed = fs.readFileSync('/usr/share/fonts/truetype/jetbrains-mono/JetBrainsMono-Medium.ttf')

const fonts = [
  { name: 'AvatarDisplay', data: fontDisplayBold, weight: 700, style: 'normal' },
  { name: 'AvatarSans', data: fontSansReg, weight: 400, style: 'normal' },
  { name: 'AvatarSans', data: fontSansBold, weight: 700, style: 'normal' },
  { name: 'AvatarMono', data: fontMonoMed, weight: 500, style: 'normal' },
  { name: 'AvatarMono', data: fontMonoBold, weight: 700, style: 'normal' },
]

function h(type, props, ...children) {
  const flat = children.flat().filter((c) => c !== null && c !== undefined && c !== false)
  return {
    type,
    props: {
      ...(props || {}),
      children: flat.length === 0 ? undefined : flat.length === 1 ? flat[0] : flat,
    },
  }
}

function splitASvg(size, { topMerah, bottomPerak, contour, routeBar, strokeWidth = 1.45, mono = false }) {
  if (mono) {
    return h(
      'svg',
      { width: size, height: size, viewBox: '0 0 48 48', fill: 'none' },
      h('path', { d: 'M7 41 L23.3 6 L31.4 6 L15.1 41 Z', fill: contour }),
      h('path', { d: 'M25.1 6 L34 6 L47 41 L38 41 Z', fill: contour }),
      h('path', { d: 'M16.1 26.8 L36.5 26.8 L36.5 33.6 L12.9 33.6 Z', fill: routeBar }),
      h('rect', { x: '33.5', y: '26.8', width: '4.4', height: '6.8', fill: topMerah }),
    )
  }
  return h(
    'svg',
    { width: size, height: size, viewBox: '0 0 48 48', fill: 'none' },
    h('path', { d: 'M14.92 24 L23.3 6 L31.4 6 L23.02 24 Z', fill: topMerah }),
    h('path', { d: 'M31.73 24 L25.1 6 L34 6 L40.69 24 Z', fill: topMerah }),
    h('path', { d: 'M7 41 L14.92 24 L23.02 24 L15.1 41 Z', fill: bottomPerak }),
    h('path', { d: 'M38 41 L31.73 24 L40.69 24 L47 41 Z', fill: bottomPerak }),
    h('path', {
      d: 'M7 41 L23.3 6 L31.4 6 L15.1 41 Z',
      stroke: contour,
      strokeWidth: String(strokeWidth),
      strokeLinejoin: 'miter',
    }),
    h('path', {
      d: 'M25.1 6 L34 6 L47 41 L38 41 Z',
      stroke: contour,
      strokeWidth: String(strokeWidth),
      strokeLinejoin: 'miter',
    }),
    h('path', { d: 'M16.1 26.8 L36.5 26.8 L36.5 33.6 L12.9 33.6 Z', fill: routeBar }),
    h('rect', { x: '33.5', y: '26.8', width: '4.4', height: '6.8', fill: topMerah }),
  )
}

async function writePng(filename, element, width, height) {
  const res = new ImageResponse(element, { width, height, fonts })
  const buf = Buffer.from(await res.arrayBuffer())
  fs.writeFileSync(path.join(OUT_DIR, filename), buf)
  console.log(`Generated ${filename} (${width}x${height}, ${(buf.length / 1024).toFixed(1)} KB)`)
}

const stdPalette = { topMerah: '#CE1126', bottomPerak: '#E6E2D8', contour: '#111214', routeBar: '#111214', strokeWidth: 1.45 }
const darkPalette = { topMerah: '#E51932', bottomPerak: '#ECE8DF', contour: '#0D0E10', routeBar: '#FFFFFF', strokeWidth: 0.95 }
const monoPalette = { topMerah: '#111214', bottomPerak: '#111214', contour: '#111214', routeBar: '#FAF9F7', mono: true }

// 1. LOGOS & MARKS (Transparent PNGs)
await writePng(
  'avatar-mark-merah-perak-512.png',
  h(
    'div',
    { style: { width: '100%', height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center', background: 'transparent' } },
    splitASvg(430, stdPalette),
  ),
  512,
  512,
)

await writePng(
  'avatar-mark-dark-512.png',
  h(
    'div',
    { style: { width: '100%', height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center', background: 'transparent' } },
    splitASvg(430, darkPalette),
  ),
  512,
  512,
)

await writePng(
  'avatar-mark-mono-ink-512.png',
  h(
    'div',
    { style: { width: '100%', height: '100%', display: 'flex', alignItems: 'center', justifyContent: 'center', background: 'transparent' } },
    splitASvg(430, monoPalette),
  ),
  512,
  512,
)

// Horizontal Lockups (Light & Dark, transparent)
function buildHorizontalLockup(reversed) {
  const pal = reversed ? darkPalette : stdPalette
  const wordColor = reversed ? '#F7F6F4' : '#111214'
  const red = reversed ? '#E51932' : '#CE1126'
  const subColor = reversed ? '#C6C8CE' : '#4A4C52'
  return h(
    'div',
    {
      style: {
        width: '100%',
        height: '100%',
        display: 'flex',
        alignItems: 'center',
        padding: '0 64px',
        gap: '44px',
        background: 'transparent',
      },
    },
    splitASvg(210, pal),
    h(
      'div',
      { style: { display: 'flex', flexDirection: 'column', justifyContent: 'center' } },
      h(
        'div',
        {
          style: {
            display: 'flex',
            alignItems: 'baseline',
            fontFamily: 'AvatarDisplay',
            fontWeight: 700,
            fontSize: '158px',
            lineHeight: 0.88,
            letterSpacing: '-3px',
            color: wordColor,
          },
        },
        'AVATAR',
        h('span', { style: { color: red, marginLeft: '-2px' } }, '.'),
      ),
      h('div', { style: { width: '490px', height: '4px', background: red, marginTop: '14px', marginBottom: '12px' } }),
      h(
        'div',
        {
          style: {
            fontFamily: 'AvatarMono',
            fontWeight: 700,
            fontSize: '21px',
            letterSpacing: '4px',
            color: subColor,
          },
        },
        'INDEPENDENT SYSTEMS WORKSHOP · 06°S',
      ),
    ),
  )
}

await writePng('avatar-lockup-horizontal-light.png', buildHorizontalLockup(false), 1200, 320)
await writePng('avatar-lockup-horizontal-dark.png', buildHorizontalLockup(true), 1200, 320)

// Stacked Collector Lockup (800x800)
await writePng(
  'avatar-lockup-stacked-800.png',
  h(
    'div',
    {
      style: {
        width: '100%',
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'center',
        background: '#FAF9F7',
        borderTop: '16px solid #CE1126',
        padding: '44px',
      },
    },
    h(
      'div',
      {
        style: {
          width: '100%',
          height: '100%',
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          border: '2px solid rgba(17,18,20,0.16)',
          padding: '48px',
        },
      },
      splitASvg(320, stdPalette),
      h(
        'div',
        {
          style: {
            display: 'flex',
            fontFamily: 'AvatarDisplay',
            fontWeight: 700,
            fontSize: '124px',
            lineHeight: 0.9,
            letterSpacing: '-2px',
            color: '#111214',
            marginTop: '34px',
          },
        },
        'AVATAR',
        h('span', { style: { color: '#CE1126' } }, '.'),
      ),
      h('div', { style: { width: '420px', height: '2px', background: 'rgba(17,18,20,0.2)', margin: '22px 0' } }),
      h(
        'div',
        {
          style: {
            fontFamily: 'AvatarMono',
            fontWeight: 700,
            fontSize: '18px',
            letterSpacing: '3.5px',
            color: '#4A4C52',
          },
        },
        'WARUNG OPREK INDEPENDEN · 06°S',
      ),
      h(
        'div',
        {
          style: {
            fontFamily: 'AvatarMono',
            fontWeight: 700,
            fontSize: '15px',
            letterSpacing: '3px',
            color: '#CE1126',
            marginTop: '10px',
          },
        },
        'AGAK NAKAL, KERJA KELAR',
      ),
    ),
  ),
  800,
  800,
)

// 2. APP & SERVICE ICONS (512x512 + 192x192 PWA)
function buildAvatarAppIcon(size) {
  const r = Math.round(size * 0.1875)
  const pad = Math.round(size * 0.055)
  return h(
    'div',
    {
      style: {
        width: '100%',
        height: '100%',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        background: '#111214',
        borderRadius: `${r}px`,
        borderTop: `${Math.max(8, Math.round(size * 0.042))}px solid #CE1126`,
        padding: `${pad}px`,
      },
    },
    h(
      'div',
      {
        style: {
          width: '100%',
          height: '100%',
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          border: '2px solid rgba(255,255,255,0.14)',
          borderRadius: `${Math.round(r * 0.72)}px`,
        },
      },
      splitASvg(Math.round(size * 0.62), darkPalette),
      h('div', {
        style: {
          width: `${Math.round(size * 0.24)}px`,
          height: `${Math.max(4, Math.round(size * 0.016))}px`,
          background: '#E51932',
          marginTop: `${Math.round(size * 0.045)}px`,
        },
      }),
    ),
  )
}

await writePng('app-icon-avatar-512.png', buildAvatarAppIcon(512), 512, 512)
await writePng('app-icon-avatar-192.png', buildAvatarAppIcon(192), 192, 192)

// RADAR App Icon (512x512)
await writePng(
  'app-icon-radar-512.png',
  h(
    'div',
    {
      style: {
        width: '100%',
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'space-between',
        background: '#111214',
        borderRadius: '96px',
        padding: '34px',
        border: '2px solid rgba(255,255,255,0.14)',
      },
    },
    h(
      'svg',
      { width: 372, height: 372, viewBox: '0 0 380 380', fill: 'none' },
      h('circle', { cx: '190', cy: '190', r: '164', stroke: '#E6E2D8', strokeOpacity: '0.24', strokeWidth: '2' }),
      h('circle', { cx: '190', cy: '190', r: '116', stroke: '#E6E2D8', strokeOpacity: '0.36', strokeWidth: '2' }),
      h('circle', { cx: '190', cy: '190', r: '66', stroke: '#E6E2D8', strokeOpacity: '0.48', strokeWidth: '2' }),
      h('line', { x1: '18', y1: '190', x2: '362', y2: '190', stroke: '#E6E2D8', strokeOpacity: '0.22', strokeWidth: '2' }),
      h('line', { x1: '190', y1: '18', x2: '190', y2: '362', stroke: '#E6E2D8', strokeOpacity: '0.22', strokeWidth: '2' }),
      h('path', { d: 'M190 190 L328 96 L350 158 Z', fill: '#E51932', fillOpacity: '0.9' }),
      h('line', { x1: '190', y1: '190', x2: '336', y2: '90', stroke: '#FF5A6A', strokeWidth: '5' }),
      h('circle', { cx: '272', cy: '134', r: '10', fill: '#FAF9F7' }),
      h('circle', { cx: '114', cy: '146', r: '7', fill: '#E6E2D8' }),
      h('circle', { cx: '238', cy: '264', r: '7', fill: '#E6E2D8' }),
      h('circle', { cx: '190', cy: '190', r: '14', fill: '#E51932', stroke: '#FAF9F7', strokeWidth: '4' }),
    ),
    h(
      'div',
      {
        style: {
          fontFamily: 'AvatarMono',
          fontWeight: 700,
          fontSize: '28px',
          letterSpacing: '8px',
          color: '#FAF9F7',
          marginBottom: '6px',
        },
      },
      'RADAR',
    ),
  ),
  512,
  512,
)

// E-ISP App Icon (512x512)
await writePng(
  'app-icon-eisp-512.png',
  h(
    'div',
    {
      style: {
        width: '100%',
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'space-between',
        background: '#FAF9F7',
        borderRadius: '96px',
        padding: '34px',
        border: '6px solid #111214',
      },
    },
    h(
      'svg',
      { width: 372, height: 372, viewBox: '0 0 400 400', fill: 'none' },
      h('polygon', { points: '8,278 392,118 392,178 8,338', fill: '#CE1126' }),
      h('rect', { x: '34', y: '34', width: '106', height: '106', fill: '#111214' }),
      h('rect', { x: '54', y: '54', width: '66', height: '66', fill: '#FAF9F7' }),
      h('rect', { x: '72', y: '72', width: '30', height: '30', fill: '#111214' }),
      h('rect', { x: '260', y: '34', width: '106', height: '106', fill: '#111214' }),
      h('rect', { x: '280', y: '54', width: '66', height: '66', fill: '#FAF9F7' }),
      h('rect', { x: '298', y: '72', width: '30', height: '30', fill: '#111214' }),
      h('rect', { x: '34', y: '248', width: '106', height: '106', fill: '#111214' }),
      h('rect', { x: '54', y: '268', width: '66', height: '66', fill: '#FAF9F7' }),
      h('rect', { x: '72', y: '286', width: '30', height: '30', fill: '#111214' }),
      h('rect', { x: '176', y: '48', width: '28', height: '28', fill: '#111214' }),
      h('rect', { x: '176', y: '104', width: '28', height: '28', fill: '#111214' }),
      h('rect', { x: '220', y: '254', width: '38', height: '38', fill: '#111214' }),
      h('rect', { x: '282', y: '254', width: '38', height: '38', fill: '#111214' }),
      h('rect', { x: '328', y: '310', width: '38', height: '38', fill: '#111214' }),
      h('rect', { x: '220', y: '310', width: '92', height: '38', fill: '#CE1126' }),
    ),
    h(
      'div',
      {
        style: {
          fontFamily: 'AvatarMono',
          fontWeight: 700,
          fontSize: '28px',
          letterSpacing: '8px',
          color: '#111214',
          marginBottom: '6px',
        },
      },
      'E-ISP',
    ),
  ),
  512,
  512,
)

// CALO Public MoE AI Icon (512x512)
await writePng(
  'app-icon-calo-512.png',
  h(
    'div',
    {
      style: {
        width: '100%',
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        justifyContent: 'space-between',
        background: '#111214',
        borderRadius: '96px',
        padding: '44px 44px 36px 44px',
        border: '2px solid rgba(255,255,255,0.14)',
      },
    },
    h(
      'svg',
      { width: 380, height: 300, viewBox: '0 0 380 300', fill: 'none' },
      h('rect', { x: '20', y: '16', width: '340', height: '32', fill: '#E6E2D8', fillOpacity: '0.2' }),
      h('rect', { x: '20', y: '16', width: '256', height: '32', fill: '#E51932' }),
      h('rect', { x: '20', y: '72', width: '340', height: '32', fill: '#E6E2D8', fillOpacity: '0.2' }),
      h('rect', { x: '20', y: '72', width: '196', height: '32', fill: '#ECE8DF' }),
      h('rect', { x: '20', y: '128', width: '340', height: '32', fill: '#E6E2D8', fillOpacity: '0.2' }),
      h('rect', { x: '20', y: '128', width: '306', height: '32', fill: '#E51932' }),
      h('rect', { x: '20', y: '184', width: '340', height: '32', fill: '#E6E2D8', fillOpacity: '0.2' }),
      h('rect', { x: '20', y: '184', width: '228', height: '32', fill: '#ECE8DF' }),
      h('rect', { x: '20', y: '240', width: '340', height: '32', fill: '#E6E2D8', fillOpacity: '0.2' }),
      h('rect', { x: '20', y: '240', width: '282', height: '32', fill: '#E51932' }),
      h('line', { x1: '276', y1: '32', x2: '326', y2: '144', stroke: '#FFFFFF', strokeWidth: '6' }),
      h('circle', { cx: '276', cy: '32', r: '9', fill: '#FFFFFF' }),
      h('circle', { cx: '326', cy: '144', r: '9', fill: '#FFFFFF' }),
    ),
    h(
      'div',
      { style: { display: 'flex', flexDirection: 'column', alignItems: 'center', gap: '4px' } },
      h(
        'div',
        { style: { fontFamily: 'AvatarMono', fontWeight: 700, fontSize: '28px', letterSpacing: '6px', color: '#FAF9F7' } },
        'CALO MoE',
      ),
      h(
        'div',
        { style: { fontFamily: 'AvatarMono', fontWeight: 500, fontSize: '14px', letterSpacing: '4px', color: '#9EA0A6' } },
        'PUBLIC AI GATEWAY',
      ),
    ),
  ),
  512,
  512,
)

// 3. SOCIAL & OPENGRAPH BANNERS (1200x630)
await writePng(
  'og-avatar-main-1200x630.png',
  h(
    'div',
    {
      style: {
        width: '100%',
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'space-between',
        background: '#FAF9F7',
        borderTop: '14px solid #CE1126',
        padding: '44px 64px 38px 64px',
      },
    },
    h(
      'div',
      {
        style: {
          display: 'flex',
          justifyContent: 'space-between',
          borderBottom: '1px solid rgba(17,18,20,0.18)',
          paddingBottom: '18px',
          fontFamily: 'AvatarMono',
          fontWeight: 700,
          fontSize: '15px',
          letterSpacing: '3px',
        },
      },
      h('span', { style: { color: '#4A4C52' } }, 'AVATAR · WARUNG OPREK INDEPENDEN · 06°S'),
      h('span', { style: { color: '#CE1126' } }, 'AVATAR.NET.ID'),
    ),
    h(
      'div',
      { style: { display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: '44px' } },
      h(
        'div',
        { style: { display: 'flex', flexDirection: 'column', maxWidth: '680px' } },
        h(
          'div',
          { style: { fontFamily: 'AvatarDisplay', fontWeight: 700, fontSize: '92px', lineHeight: 0.94, color: '#111214', letterSpacing: '-2px' } },
          'AGAK NAKAL,',
        ),
        h(
          'div',
          { style: { fontFamily: 'AvatarDisplay', fontWeight: 700, fontSize: '92px', lineHeight: 0.94, color: '#111214', letterSpacing: '-2px' } },
          'TAPI KERJAAN',
        ),
        h(
          'div',
          {
            style: {
              display: 'flex',
              background: '#CE1126',
              color: '#FFFFFF',
              padding: '6px 22px 10px 18px',
              marginTop: '8px',
              fontFamily: 'AvatarDisplay',
              fontWeight: 700,
              fontSize: '88px',
              lineHeight: 0.94,
              letterSpacing: '-2px',
            },
          },
          'BENERAN KELAR.',
        ),
        h(
          'div',
          { style: { fontFamily: 'AvatarSans', fontWeight: 400, fontSize: '18px', color: '#4A4C52', marginTop: '24px', whiteSpace: 'nowrap' } },
          'Networks · Private Servers · Custom Software · RADAR · E-ISP · CALO MoE',
        ),
      ),
      h(
        'div',
        {
          style: {
            width: '320px',
            height: '360px',
            background: '#111214',
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
            gap: '24px',
            padding: '28px',
          },
        },
        splitASvg(220, darkPalette),
        h(
          'div',
          { style: { fontFamily: 'AvatarMono', fontWeight: 700, fontSize: '14px', letterSpacing: '3px', color: '#ECE8DF' } },
          'MERAH · PERAK · 22°',
        ),
      ),
    ),
    h(
      'div',
      {
        style: {
          display: 'flex',
          justifyContent: 'space-between',
          borderTop: '1px solid rgba(17,18,20,0.18)',
          paddingTop: '16px',
          fontFamily: 'AvatarMono',
          fontWeight: 700,
          fontSize: '14px',
          letterSpacing: '2px',
        },
      },
      h('span', { style: { color: '#66686E' } }, 'CHEEKY IN STYLE · CLEAN HANDS IN THE WORK'),
      h('span', { style: { color: '#111214' } }, 'CONNECT / HOST / BUILD / RUN'),
    ),
  ),
  1200,
  630,
)

// Ecosystem Suite OG Banner (1200x630)
function suiteCard(kicker, title, body, foot, barColor) {
  return h(
    'div',
    {
      style: {
        flex: 1,
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'space-between',
        background: '#18191D',
        border: '1px solid rgba(255,255,255,0.16)',
        borderTop: `6px solid ${barColor}`,
        padding: '26px',
        height: '310px',
      },
    },
    h(
      'div',
      { style: { display: 'flex', flexDirection: 'column' } },
      h('div', { style: { fontFamily: 'AvatarMono', fontWeight: 700, fontSize: '13px', letterSpacing: '2px', color: '#9EA0A6' } }, kicker),
      h(
        'div',
        { style: { display: 'flex', fontFamily: 'AvatarDisplay', fontWeight: 700, fontSize: '60px', lineHeight: 1, color: '#FFFFFF', marginTop: '14px' } },
        title,
        h('span', { style: { color: '#E51932' } }, '.'),
      ),
      h('div', { style: { fontFamily: 'AvatarSans', fontWeight: 400, fontSize: '19px', lineHeight: 1.45, color: '#C6C8CE', marginTop: '14px' } }, body),
    ),
    h('div', { style: { fontFamily: 'AvatarMono', fontWeight: 700, fontSize: '13px', letterSpacing: '1.5px', color: barColor } }, foot),
  )
}

await writePng(
  'og-products-suite-1200x630.png',
  h(
    'div',
    {
      style: {
        width: '100%',
        height: '100%',
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'space-between',
        background: '#111214',
        borderTop: '14px solid #E51932',
        padding: '40px 58px 34px 58px',
      },
    },
    h(
      'div',
      {
        style: {
          display: 'flex',
          justifyContent: 'space-between',
          borderBottom: '1px solid rgba(255,255,255,0.16)',
          paddingBottom: '16px',
          fontFamily: 'AvatarMono',
          fontWeight: 700,
          fontSize: '15px',
          letterSpacing: '3px',
        },
      },
      h('span', { style: { color: '#E51932' } }, 'AVATAR ECOSYSTEM · PRODUCT & SERVICE SUITE'),
      h('span', { style: { color: '#9EA0A6' } }, '06°S · WIB'),
    ),
    h(
      'div',
      { style: { fontFamily: 'AvatarDisplay', fontWeight: 700, fontSize: '64px', lineHeight: 0.96, color: '#F7F6F4', letterSpacing: '-1px' } },
      'TWO LOCAL FIELD TOOLS. ONE PUBLIC MoE AI GATEWAY.',
    ),
    h(
      'div',
      { style: { display: 'flex', gap: '24px' } },
      suiteCard('FILE 001 · LOCAL TOOL', 'RADAR', 'MikroTik-first offline network activity analytics with zero HTTPS snooping.', 'RUNS ON YOUR OWN GEAR', '#E51932'),
      suiteCard('FILE 002 · RIDES ON RADAR', 'E-ISP', 'Portable RT/RW Net & ISP billing, QRIS auto-restore, and polite WA receipts.', 'PORTABLE · ZERO VPS TAX', '#ECE8DF'),
      suiteCard('FILE 003 · PUBLIC MoE AI', 'CALO', 'Hosted public Mixture-of-Experts AI gateway with 5 specialist personas.', 'PUBLIC API · NO LOCAL APP', '#E51932'),
    ),
    h(
      'div',
      { style: { fontFamily: 'AvatarMono', fontWeight: 500, fontSize: '13px', letterSpacing: '2px', color: '#9EA0A6' } },
      'AVATAR.NET.ID/ABOUT · COMPLETE HANDBOOK, ONBOARDING & PNG BRAND PACK',
    ),
  ),
  1200,
  630,
)

// 4. Convert the 6 generated Risograph Editorial Artworks to crisp downloadable PNGs
const artConversions = [
  ['avatar_workshop_risograph_1796144254542.jpg', 'art-avatar-workshop-16x9.png'],
  ['radar_sonar_risograph_1796144265076.jpg', 'art-radar-sonar-4x3.png'],
  ['eisp_billing_risograph_1796144264818.jpg', 'art-eisp-billing-4x3.png'],
  ['calo_moe_risograph_1796144265821.jpg', 'art-calo-moe-switchboard-4x3.png'],
  ['avatar_journey_risograph_1796144265691.jpg', 'art-avatar-journey-16x9.png'],
  ['avatar_emblem_risograph_1796144265832.jpg', 'art-avatar-collector-emblem-1x1.png'],
]

for (const [srcName, dstName] of artConversions) {
  const srcPath = path.join(SRC_ART_DIR, srcName)
  const dstPath = path.join(OUT_DIR, dstName)
  if (fs.existsSync(dstPath)) continue
  execFileSync('convert', [srcPath, '-strip', 'PNG:' + dstPath], { stdio: 'pipe' })
  console.log(`Converted risograph art PNG: ${dstName}`)
}

console.log('Done! Total PNGs in pack:', fs.readdirSync(OUT_DIR).filter((f) => f.endsWith('.png')).length)
