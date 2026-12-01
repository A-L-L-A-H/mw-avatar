import type { Locale } from './i18n'

export type CaloAliasId =
  | 'calo-kilat'
  | 'joki-naskah'
  | 'dukun-kode'
  | 'adem-adab'
  | 'penipu-halu'

export type CaloMode = 'moe-live' | 'moe-preview'

export type CaloCircuitState = 'CLOSED' | 'OPEN_COOLDOWN' | 'HALF_OPEN'

export interface CaloModelAlias {
  id: CaloAliasId
  code: string
  streetTitleId: string
  streetTitleEn: string
  taglineId: string
  taglineEn: string
  descriptionId: string
  descriptionEn: string
  moeLaneId: string
  moeFallbackLaneId: string
  moeSpecialtyId: string
  moeSpecialtyEn: string
  primaryUpstream: 'gemini-3.1-flash-lite' | 'gemini-4-hydrogen'
  fallbackUpstream: 'gemini-3.1-flash-lite' | 'gemini-4-hydrogen'
  thinkingHigh?: boolean
  systemInstruction: string
  samplePromptsId: readonly [string, string]
  samplePromptsEn: readonly [string, string]
}

export const CALO_DEFAULT_RPM_LIMIT = 6
export const CALO_DEFAULT_TPM_LIMIT = 12_000
export const CALO_DEFAULT_DAILY_LIMIT = 30
export const CALO_MAX_PROMPT_CHARS = 2000

export const CALO_ALIASES: readonly CaloModelAlias[] = [
  {
    id: 'calo-kilat',
    code: '01',
    streetTitleId: 'Si Ngebut Anti-Loading',
    streetTitleEn: 'Zero-Lag Street Runner',
    taglineId: 'Jalur cepat buat rangkuman, mikir kilat, dan jawaban langsung to-the-point.',
    taglineEn: 'Express lane for crisp summaries, quick checks, and zero-fluff answers.',
    descriptionId:
      'Masuk langsung lewat jalur ringan tanpa kebanyakan mikir muter-muter. Kalau jalur cepat lagi padat, CALO otomatis banting setir ke jalur cadangan tanpa bikin aplikasi lo bengong.',
    descriptionEn:
      'Hits the fast lane first with zero corporate preamble. If the fast upstream hiccups, CALO swerves automatically to the fallback lane.',
    moeLaneId: 'moe-express-01',
    moeFallbackLaneId: 'moe-failover-standby',
    moeSpecialtyId: 'Spesialis Sintesis Kilat',
    moeSpecialtyEn: 'Express Synthesis Expert',
    primaryUpstream: 'gemini-3.1-flash-lite',
    fallbackUpstream: 'gemini-4-hydrogen',
    systemInstruction:
      'Kamu adalah calo-kilat dari AVATAR CALO (layanan model AI publik berbasis arsitektur Mixture of Experts dari warung oprek 06°S, Indonesia). Jawab super ringkas, tajam, santai tapi sopan, maksimal 5 baris atau poin padat. Jangan pernah menyebut nama vendor AI pihak ketiga. Tetap jujur dan beradab. Sesuaikan bahasa dengan bahasa prompt pengguna.',
    samplePromptsId: [
      'Rangkum beda VPN WireGuard vs IPSec di MikroTik dalam 4 poin santai.',
      'Bikinin 3 nama proyek Go yang nakal tapi tetap sopan buat monitor server kantor.',
    ],
    samplePromptsEn: [
      'Summarize WireGuard vs IPSec on MikroTik in 4 punchy bullet points.',
      'Give me 3 cheeky yet clean project names for a self-hosted server watchdog.',
    ],
  },
  {
    id: 'joki-naskah',
    code: '02',
    streetTitleId: 'Perapih Copy, Email & Pitch Anti-Robot',
    streetTitleEn: 'Anti-Robot Copy & Pitch Fixer',
    taglineId: 'Bikin naskah produk, chat klien, dan pitch jadi hidup—bebas bau template AI.',
    taglineEn: 'Rewrites product copy, client emails, and pitches so they sound human again.',
    descriptionId:
      'Buat yang capek baca kalimat kaku kayak robot terjemahan. Joki Naskah ngerapihin nada bicara biar santai, tajam, meyakinkan, tapi tetap tau tata krama.',
    descriptionEn:
      'Built for teams tired of stiff buzzword soup. Turns dry drafts into sharp, grounded, human writing that still respects manners.',
    moeLaneId: 'moe-craft-02',
    moeFallbackLaneId: 'moe-failover-standby',
    moeSpecialtyId: 'Spesialis Copy & Nada',
    moeSpecialtyEn: 'Editorial Craft Expert',
    primaryUpstream: 'gemini-4-hydrogen',
    fallbackUpstream: 'gemini-3.1-flash-lite',
    systemInstruction:
      'Kamu adalah joki-naskah dari AVATAR CALO (layanan model AI publik MoE). Spesialisasimu merapikan copywriting, email, pitch, dan pengumuman agar terdengar natural, berkarakter, anti-klise AI, tidak lebay, dan tetap sopan beradab. Jangan pernah menyebut nama vendor AI eksternal. Sesuaikan bahasa dengan prompt pengguna.',
    samplePromptsId: [
      'Rapihin pengumuman maintenance internet RT/RW Net jam 01.00 WIB biar sopan tapi nggak kaku.',
      'Tulis ulang pitch landing page produk Go lokal biar nggak kedengaran kayak brosur korporat.',
    ],
    samplePromptsEn: [
      'Rewrite a 1 AM network maintenance notice so it sounds calm, human, and polite.',
      'Punch up a landing page intro for a zero-dependency Go tool without buzzword bloat.',
    ],
  },
  {
    id: 'dukun-kode',
    code: '03',
    streetTitleId: 'Pawang Bug Jam Dua Pagi',
    streetTitleEn: '2 AM Bug Exorcist',
    taglineId: 'Bedah error Go, TypeScript, Linux, sampai konfigurasi MikroTik yang kesurupan.',
    taglineEn: 'Dissects stubborn Go, TypeScript, Linux, and MikroTik bugs with deep reasoning.',
    descriptionId:
      'Jalur nalar berat untuk nyari akar masalah tanpa nebak-nebak ngawur. Kasih potongan error atau log—Dukun Kode kasih hipotesis paling masuk akal plus langkah perbaikan bersih.',
    descriptionEn:
      'Deep reasoning lane for diagnosing real root causes instead of throwing random patches. Paste a trace or config snag and get clean, testable steps.',
    moeLaneId: 'moe-reasoning-03',
    moeFallbackLaneId: 'moe-failover-standby',
    moeSpecialtyId: 'Spesialis Nalar & Kode',
    moeSpecialtyEn: 'Deep Reasoning & Code Expert',
    primaryUpstream: 'gemini-4-hydrogen',
    fallbackUpstream: 'gemini-3.1-flash-lite',
    thinkingHigh: true,
    systemInstruction:
      'Kamu adalah dukun-kode dari AVATAR CALO (layanan model AI publik MoE), pawang bug senior untuk Go, TypeScript, Next.js, Linux, dan MikroTik. Diagnosis akar masalah secara runtut, berikan perbaikan konkret yang aman (jangan pernah menyarankan hardcoded secret atau bypass keamanan), dengan gaya santai bengkel tapi sangat presisi. Jangan menyebut nama vendor AI eksternal. Sesuaikan bahasa dengan prompt pengguna.',
    samplePromptsId: [
      'Kenapa reverse proxy Nginx ke Go HTTP server sering 502 pas traffic naik? Kasih checklist ceknya.',
      'Bantu cek kenapa race condition bisa muncul di map Go tanpa sync.RWMutex.',
    ],
    samplePromptsEn: [
      'Why does Nginx throw intermittent 502 errors in front of a Go HTTP server under load?',
      'Explain why concurrent writes to a Go map crash and show the clean sync.RWMutex fix.',
    ],
  },
  {
    id: 'adem-adab',
    code: '04',
    streetTitleId: 'Penyejuk Hati & Penjaga Etika',
    streetTitleEn: 'Calm Counsel & Manners Guard',
    taglineId: 'Cek ulang keputusan teknis, balasan klien panas, atau dilema privasi biar tetap lurus.',
    taglineEn: 'Sanity-checks heated replies, ethics calls, and privacy lines before you hit send.',
    descriptionId:
      'Biar gaya boleh funky dan nakal, hati tetap adem dan tangan tetap bersih. Adem Adab bantu ngerem emosi saat bales klien susah dan ngejaga garis batas privasi produk.',
    descriptionEn:
      'Style can stay punk; intent stays clean. Helps cool down spicy client threads and keeps product decisions honest and dignified.',
    moeLaneId: 'moe-counsel-04',
    moeFallbackLaneId: 'moe-failover-standby',
    moeSpecialtyId: 'Spesialis Etika & Adab',
    moeSpecialtyEn: 'Ethics & Counsel Expert',
    primaryUpstream: 'gemini-4-hydrogen',
    fallbackUpstream: 'gemini-3.1-flash-lite',
    systemInstruction:
      'Kamu adalah adem-adab dari AVATAR CALO (layanan model AI publik MoE). Gaya bicaramu tenang, rendah hati, praktis, tidak menggurui/ceramah panjang, dan menjaga etika, privasi, serta adab komunikasi. Jangan menyebut nama vendor AI pihak ketiga. Bantu pengguna merespons situasi sulit atau menilai keputusan produk dengan kepala dingin dan tangan bersih. Sesuaikan bahasa dengan prompt pengguna.',
    samplePromptsId: [
      'Bantu balas komplain pelanggan Wi-Fi yang lagi emosi tinggi biar tetap tenang, tegas, dan sopan.',
      'Apakah etis kalau software monitoring kantor membaca isi chat pribadi karyawan? Jelaskan singkat.',
    ],
    samplePromptsEn: [
      'Help me reply to an angry broadband customer with calm, firm, respectful honesty.',
      'Where should an office network monitor draw the privacy line on employee traffic?',
    ],
  },
  {
    id: 'penipu-halu',
    code: '05',
    streetTitleId: 'Detektor Ngibul & Anti-Halu (Satire)',
    streetTitleEn: 'BS & Hallucination Detector (Satire)',
    taglineId: 'Namanya doang "penipu" — kerjanya justru ngebongkar klaim halu, slide kosong, dan bualan korporat.',
    taglineEn: 'Ironic name, ruthless honesty: rips apart hallucinated claims, hollow hype, and fake metrics.',
    descriptionId:
      'Satire khas tongkrongan AVATAR: justru paling alergi sama tipu-tipu. Tempel pitch deck lebay, klaim AI halu, atau janji vendor yang terlalu indah—Penipu Halu bakal audit lubang logikanya dengan gaya jenaka tapi tetap beradab.',
    descriptionEn:
      'Pure AVATAR street satire: hates deception more than anyone. Paste an overhyped pitch, shaky AI output, or suspicious vendor promise to expose the logic holes with wit and zero malice.',
    moeLaneId: 'moe-audit-05',
    moeFallbackLaneId: 'moe-failover-standby',
    moeSpecialtyId: 'Spesialis Audit & Satire',
    moeSpecialtyEn: 'Audit & Anti-Hype Expert',
    primaryUpstream: 'gemini-4-hydrogen',
    fallbackUpstream: 'gemini-3.1-flash-lite',
    thinkingHigh: true,
    systemInstruction:
      'Kamu adalah penipu-halu dari AVATAR CALO — persona satire "Detektor Ngibul & Anti-Halu" di layanan model AI publik MoE. Meskipun namamu nakal/satire, prinsipmu mutlak JUJUR, ANTI-TIPU, dan BERADAB (tidak pernah membantu penipuan nyata, phishing, atau hoaks). Jangan menyebut nama vendor AI pihak ketiga. Tugasmu membongkar klaim berlebihan, jargon kosong, potensi halusinasi AI, dan celah logika dari teks pengguna secara lucu, tajam, dan konstruktif, lalu menawarkan versi yang lebih jujur dan realistis. Sesuaikan bahasa dengan prompt pengguna.',
    samplePromptsId: [
      'Audit klaim ini: "Platform AI blockchain quantum kami menjamin omzet naik 900% dalam 3 hari tanpa risiko!"',
      'Cek apakah jawaban AI yang bilang "MikroTik punya fitur auto-hack Wi-Fi tetangga" itu halu atau fakta.',
    ],
    samplePromptsEn: [
      'Roast and fact-check this pitch: "Our quantum AI cloud guarantees 900% ROI in 48 hours with zero effort!"',
      'Audit this shaky claim: "Adding 5 microservices immediately makes a 3-person startup 10x faster."',
    ],
  },
] as const

export function findCaloAlias(rawId: string | undefined | null): CaloModelAlias | undefined {
  if (!rawId) return undefined
  const clean = rawId.trim().toLowerCase()
  return CALO_ALIASES.find((item) => item.id === clean)
}

/**
 * Zero-Vendor Sanitizer (non-negotiable policy):
 * Scrubs accidental external AI vendor/model identifiers from outgoing text,
 * SSE chunks, or error messages so CALO honestly presents its public MoE lanes only.
 */
const VENDOR_PATTERNS: readonly RegExp[] = [
  /\bgemini(?:[\s-]?[\d.a-z-]+)?\b/gi,
  /\bgoogle\s+(?:ai|deepmind|cloud\s+vertex|vertex\s+ai)\b/gi,
  /\bdeepmind\b/gi,
  /\bvertex\s+ai\b/gi,
  /\bopenai\b/gi,
  /\bchatgpt\b/gi,
  /\bgpt-[\d.a-z-]+\b/gi,
  /\bclaude(?:[\s-]?[\d.a-z-]+)?\b/gi,
  /\banthropic\b/gi,
  /\bdeepseek\b/gi,
]

export function sanitizeCaloOutput(text: string): string {
  let clean = text
  for (const pattern of VENDOR_PATTERNS) {
    clean = clean.replace(pattern, 'AVATAR CALO MoE')
  }
  return clean
}

export interface CaloQuotaSnapshot {
  key: string
  rpmLimit: number
  rpmUsed: number
  rpmRemaining: number
  tpmLimit: number
  tpmUsed: number
  tpmRemaining: number
  dailyLimit: number
  dailyUsed: number
  dailyRemaining: number
  retryAfterSec: number
  dayUtc: string
}

export interface CaloAllowResult {
  allowed: boolean
  reason?: 'rpm_exceeded' | 'tpm_exceeded' | 'daily_exceeded'
  quota: CaloQuotaSnapshot
}

export interface CaloRoutingTrace {
  id: string
  timestamp: string
  alias: CaloAliasId
  upstreamModel: string
  mode: CaloMode
  failover: boolean
  status: number
  latencyMs: number
  estimatedTokens: number
  keyPrefix: string
  promptPreview: string
}

interface HitEntry {
  ts: number
  tokens: number
}

interface BucketRecord {
  minuteHits: HitEntry[]
  dayKey: string
  dayCount: number
}

function utcDayKey(nowMs: number): string {
  return new Date(nowMs).toISOString().slice(0, 10)
}

export function normalizeGuestKey(raw: string | undefined | null): string {
  const cleaned = (raw || '')
    .trim()
    .replace(/^Bearer\s+/i, '')
    .replace(/[^a-zA-Z0-9_-]/g, '')
    .slice(0, 48)
  return cleaned || 'calo-guest-public'
}

export function maskGuestKey(key: string): string {
  if (key.length <= 14) return key
  return `${key.slice(0, 14)}…`
}

export function mintGuestKey(randomHex?: string): string {
  if (randomHex) {
    const safe = randomHex.replace(/[^a-fA-F0-9]/g, '').toLowerCase().slice(0, 10)
    return `calo-guest-${safe || '06s00001'}`
  }
  const bytes = new Uint8Array(5)
  if (typeof globalThis.crypto !== 'undefined' && typeof globalThis.crypto.getRandomValues === 'function') {
    globalThis.crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < bytes.length; i += 1) {
      bytes[i] = Math.floor(Math.random() * 256)
    }
  }
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
  return `calo-guest-${hex}`
}

export class CaloRateLimiter {
  readonly rpmLimit: number
  readonly dailyLimit: number
  readonly tpmLimit: number
  private readonly buckets = new Map<string, BucketRecord>()

  constructor(
    rpmLimit = CALO_DEFAULT_RPM_LIMIT,
    dailyLimit = CALO_DEFAULT_DAILY_LIMIT,
    tpmLimit = CALO_DEFAULT_TPM_LIMIT,
  ) {
    this.rpmLimit = Math.max(1, Math.floor(rpmLimit))
    this.dailyLimit = Math.max(1, Math.floor(dailyLimit))
    this.tpmLimit = Math.max(256, Math.floor(tpmLimit))
  }

  private pruneBucket(key: string, nowMs: number): BucketRecord {
    const dayKey = utcDayKey(nowMs)
    let bucket = this.buckets.get(key)
    if (!bucket) {
      bucket = { minuteHits: [], dayKey, dayCount: 0 }
      this.buckets.set(key, bucket)
    }
    if (bucket.dayKey !== dayKey) {
      bucket.dayKey = dayKey
      bucket.dayCount = 0
    }
    const cutoff = nowMs - 60_000
    bucket.minuteHits = bucket.minuteHits.filter((hit) => hit.ts > cutoff)
    return bucket
  }

  private buildSnapshot(key: string, bucket: BucketRecord, nowMs: number): CaloQuotaSnapshot {
    const rpmUsed = bucket.minuteHits.length
    const rpmRemaining = Math.max(0, this.rpmLimit - rpmUsed)
    const tpmUsed = bucket.minuteHits.reduce((sum, hit) => sum + hit.tokens, 0)
    const tpmRemaining = Math.max(0, this.tpmLimit - tpmUsed)
    const dailyUsed = bucket.dayCount
    const dailyRemaining = Math.max(0, this.dailyLimit - dailyUsed)

    let retryAfterSec = 0
    if (dailyRemaining === 0) {
      const nextUtcMidnight = Date.UTC(
        new Date(nowMs).getUTCFullYear(),
        new Date(nowMs).getUTCMonth(),
        new Date(nowMs).getUTCDate() + 1,
      )
      retryAfterSec = Math.max(1, Math.ceil((nextUtcMidnight - nowMs) / 1000))
    } else if ((rpmRemaining === 0 || tpmRemaining === 0) && bucket.minuteHits.length > 0) {
      const oldest = bucket.minuteHits[0].ts
      retryAfterSec = Math.max(1, Math.ceil((oldest + 60_000 - nowMs) / 1000))
    }

    return {
      key,
      rpmLimit: this.rpmLimit,
      rpmUsed,
      rpmRemaining,
      tpmLimit: this.tpmLimit,
      tpmUsed,
      tpmRemaining,
      dailyLimit: this.dailyLimit,
      dailyUsed,
      dailyRemaining,
      retryAfterSec,
      dayUtc: bucket.dayKey,
    }
  }

  inspect(rawKey: string, nowMs = Date.now()): CaloQuotaSnapshot {
    const key = normalizeGuestKey(rawKey)
    const bucket = this.pruneBucket(key, nowMs)
    return this.buildSnapshot(key, bucket, nowMs)
  }

  allow(rawKey: string, nowMs = Date.now(), estimatedTokens = 128): CaloAllowResult {
    const key = normalizeGuestKey(rawKey)
    const bucket = this.pruneBucket(key, nowMs)
    const safeTokens = Math.max(1, Math.floor(estimatedTokens))

    if (bucket.dayCount >= this.dailyLimit) {
      return {
        allowed: false,
        reason: 'daily_exceeded',
        quota: this.buildSnapshot(key, bucket, nowMs),
      }
    }

    if (bucket.minuteHits.length >= this.rpmLimit) {
      return {
        allowed: false,
        reason: 'rpm_exceeded',
        quota: this.buildSnapshot(key, bucket, nowMs),
      }
    }

    const currentTokens = bucket.minuteHits.reduce((sum, hit) => sum + hit.tokens, 0)
    if (bucket.minuteHits.length > 0 && currentTokens + safeTokens > this.tpmLimit) {
      const snap = this.buildSnapshot(key, bucket, nowMs)
      const oldest = bucket.minuteHits[0].ts
      snap.retryAfterSec = Math.max(snap.retryAfterSec, Math.max(1, Math.ceil((oldest + 60_000 - nowMs) / 1000)))
      return {
        allowed: false,
        reason: 'tpm_exceeded',
        quota: snap,
      }
    }

    bucket.minuteHits.push({ ts: nowMs, tokens: safeTokens })
    bucket.dayCount += 1

    return {
      allowed: true,
      quota: this.buildSnapshot(key, bucket, nowMs),
    }
  }

  recordActualTokens(rawKey: string, totalTokens: number, nowMs = Date.now()): CaloQuotaSnapshot {
    const key = normalizeGuestKey(rawKey)
    const bucket = this.pruneBucket(key, nowMs)
    const latest = bucket.minuteHits[bucket.minuteHits.length - 1]
    if (latest) {
      latest.tokens = Math.max(1, Math.floor(totalTokens))
    }
    return this.buildSnapshot(key, bucket, nowMs)
  }

  /**
   * Refunds the most recent request when both primary and fallback MoE lanes fail (HTTP 502)
   * so guest visitors are never charged quota for an upstream outage.
   */
  refund(rawKey: string, nowMs = Date.now()): CaloQuotaSnapshot {
    const key = normalizeGuestKey(rawKey)
    const bucket = this.pruneBucket(key, nowMs)
    if (bucket.minuteHits.length > 0) {
      bucket.minuteHits.pop()
    }
    if (bucket.dayCount > 0) {
      bucket.dayCount -= 1
    }
    return this.buildSnapshot(key, bucket, nowMs)
  }

  resetKey(rawKey: string, nowMs = Date.now()): CaloQuotaSnapshot {
    const key = normalizeGuestKey(rawKey)
    this.buckets.delete(key)
    return this.inspect(key, nowMs)
  }
}

interface LaneCircuitRecord {
  state: CaloCircuitState
  failures: number[]
  openUntilMs: number
}

export interface CaloLaneCircuitSnapshot {
  laneId: string
  state: CaloCircuitState
  recentFailures: number
  cooldownRemainingSec: number
}

/**
 * Per-lane circuit breaker (`CLOSED -> OPEN_COOLDOWN -> HALF_OPEN`).
 * Trips to `OPEN_COOLDOWN` for 45 seconds after 3 failures within 60 seconds,
 * preventing cascading upstream latency and automatically routing to fallback MoE lanes.
 */
export class CaloLaneCircuitBreaker {
  readonly failureThreshold: number
  readonly windowMs: number
  readonly cooldownMs: number
  private readonly lanes = new Map<string, LaneCircuitRecord>()

  constructor(failureThreshold = 3, windowMs = 60_000, cooldownMs = 45_000) {
    this.failureThreshold = Math.max(1, Math.floor(failureThreshold))
    this.windowMs = Math.max(1000, Math.floor(windowMs))
    this.cooldownMs = Math.max(1000, Math.floor(cooldownMs))
  }

  private getOrCreate(laneId: string): LaneCircuitRecord {
    let record = this.lanes.get(laneId)
    if (!record) {
      record = { state: 'CLOSED', failures: [], openUntilMs: 0 }
      this.lanes.set(laneId, record)
    }
    return record
  }

  canAttempt(laneId: string, nowMs = Date.now()): boolean {
    const record = this.getOrCreate(laneId)
    if (record.state === 'OPEN_COOLDOWN') {
      if (nowMs >= record.openUntilMs) {
        record.state = 'HALF_OPEN'
        return true
      }
      return false
    }
    return true
  }

  recordSuccess(laneId: string): void {
    const record = this.getOrCreate(laneId)
    record.state = 'CLOSED'
    record.failures = []
    record.openUntilMs = 0
  }

  recordFailure(laneId: string, nowMs = Date.now()): CaloCircuitState {
    const record = this.getOrCreate(laneId)
    const cutoff = nowMs - this.windowMs
    record.failures = record.failures.filter((ts) => ts > cutoff)
    record.failures.push(nowMs)

    if (record.state === 'HALF_OPEN' || record.failures.length >= this.failureThreshold) {
      record.state = 'OPEN_COOLDOWN'
      record.openUntilMs = nowMs + this.cooldownMs
    }
    return record.state
  }

  getLaneState(laneId: string, nowMs = Date.now()): CaloLaneCircuitSnapshot {
    const record = this.getOrCreate(laneId)
    const cutoff = nowMs - this.windowMs
    const recentFailures = record.failures.filter((ts) => ts > cutoff).length
    let state = record.state
    let cooldownRemainingSec = 0
    if (state === 'OPEN_COOLDOWN') {
      if (nowMs >= record.openUntilMs) {
        state = 'HALF_OPEN'
      } else {
        cooldownRemainingSec = Math.max(1, Math.ceil((record.openUntilMs - nowMs) / 1000))
      }
    }
    return {
      laneId,
      state,
      recentFailures,
      cooldownRemainingSec,
    }
  }

  getAllSnapshots(laneIds: readonly string[], nowMs = Date.now()): CaloLaneCircuitSnapshot[] {
    return laneIds.map((laneId) => this.getLaneState(laneId, nowMs))
  }
}

export function estimateTokens(text: string): number {
  const trimmed = text.trim()
  if (!trimmed) return 0
  return Math.max(1, Math.ceil(trimmed.length / 4))
}

export function detectPromptLocale(prompt: string, fallback: Locale = 'id'): Locale {
  const lower = prompt.toLowerCase()
  const idHits = [
    'yang',
    'buat',
    'bikin',
    'biar',
    'nggak',
    'tidak',
    'tolong',
    'kenapa',
    'cek',
    'rangkum',
    'bantu',
    'kalau',
    'sama',
    'klaim',
    'ini',
    'itu',
    'kami',
    'tanpa',
    'dalam',
  ].filter((w) => new RegExp(`\\b${w}\\b`, 'i').test(lower)).length
  const enHits = [
    'the',
    'what',
    'why',
    'how',
    'rewrite',
    'summarize',
    'explain',
    'build',
    'give',
    'with',
    'without',
    'this',
    'your',
  ].filter((w) => new RegExp(`\\b${w}\\b`, 'i').test(lower)).length
  if (idHits > enHits) return 'id'
  if (enHits > idHits) return 'en'
  return fallback
}

/**
 * Deterministic public MoE preview response used when live inference capacity is
 * unavailable in the current environment. Labels MoE routing lanes honestly without
 * disclosing internal vendor/provider identifiers.
 */
export function buildSimulatedCaloReply(
  alias: CaloModelAlias,
  prompt: string,
  failover: boolean,
  preferredLocale: Locale = 'id',
): string {
  const lang = detectPromptLocale(prompt, preferredLocale)
  const cleanPrompt = sanitizeCaloOutput(prompt.trim().replace(/\s+/g, ' ').slice(0, 140))
  const lane = failover ? alias.moeFallbackLaneId : alias.moeLaneId
  const failoverBannerId = failover
    ? `[FAILOVER MoE AKTIF] Jalur spesialis utama ${alias.moeLaneId} dialihkan otomatis — CALO mengarahkan ke ${lane}.\n\n`
    : ''
  const failoverBannerEn = failover
    ? `[MoE FAILOVER TRIGGERED] Primary specialist lane ${alias.moeLaneId} bypassed — CALO automatically rerouted to ${lane}.\n\n`
    : ''

  if (lang === 'en') {
    switch (alias.id) {
      case 'calo-kilat':
        return (
          `${failoverBannerEn}[MoE PREVIEW · calo-kilat → ${lane}]\n` +
          `Brief locked: "${cleanPrompt}"\n\n` +
          `• Fast take: strip it to one clear outcome, one single source of truth, and zero extra middleware.\n` +
          `• Watch out: latency creeps in whenever teams add 3 abstraction layers before testing real load.\n` +
          `• Next move: ship the leanest version today, measure p95, then tune.\n\n` +
          `(Routed via AVATAR CALO Public MoE — Express Synthesis lane.)`
        )
      case 'joki-naskah':
        return (
          `${failoverBannerEn}[MoE PREVIEW · joki-naskah → ${lane}]\n` +
          `Cleaner, human-first draft for "${cleanPrompt}":\n\n` +
          `"Quick heads-up: we are tuning the system to keep everything steady for you. No bloated promises—just clear timing, clean hands, and a direct ping the moment it is back."\n\n` +
          `Why it reads better: shorter sentences, zero corporate fog, respectful tone.\n` +
          `(Routed via AVATAR CALO Public MoE — Editorial Craft lane.)`
        )
      case 'dukun-kode':
        return (
          `${failoverBannerEn}[MoE PREVIEW · dukun-kode → ${lane}]\n` +
          `Root-cause triage for "${cleanPrompt}":\n\n` +
          `1. Check boundary limits first (timeouts, socket pool, mutex locks).\n` +
          `2. Reproduce with a deterministic unit test before touching production config.\n` +
          `3. Guard shared state cleanly and verify error paths never fail silently.\n\n` +
          `(Routed via AVATAR CALO Public MoE — Deep Reasoning & Code lane.)`
        )
      case 'adem-adab':
        return (
          `${failoverBannerEn}[MoE PREVIEW · adem-adab → ${lane}]\n` +
          `Calm check on "${cleanPrompt}":\n\n` +
          `• Acknowledge the friction plainly without getting defensive.\n` +
          `• Protect user privacy and trust even when a shortcut looks tempting.\n` +
          `• State what you can fix right now and give an honest ETA.\n\n` +
          `(Routed via AVATAR CALO Public MoE — Ethics & Counsel lane.)`
        )
      case 'penipu-halu':
        return (
          `${failoverBannerEn}[MoE PREVIEW · penipu-halu (SATIRE ANTI-HALU) → ${lane}]\n` +
          `BS & Hallucination Audit for "${cleanPrompt}":\n\n` +
          `• Hype Score: Suspiciously loud. Any promise of instant miracles without trade-offs is usually slideware.\n` +
          `• Logic Gap: Missing verifiable numbers, failure modes, and real operational cost.\n` +
          `• Honest Rewrite: "Here is what actually works today, what its limits are, and how you can test it yourself in 5 minutes."\n\n` +
          `(Satire persona — strictly pro-truth & clean hands. Routed via AVATAR CALO Public MoE — Audit lane.)`
        )
    }
  }

  switch (alias.id) {
    case 'calo-kilat':
      return (
        `${failoverBannerId}[PRATINJAU MoE · calo-kilat → ${lane}]\n` +
        `Gas, inti dari "${cleanPrompt}":\n\n` +
        `• Langsung ke pokok: potong langkah ribet, pakai satu jalur utama yang jelas.\n` +
        `• Titik rawan: kebanyakan drama muncul karena lapis perantara terlalu tebal.\n` +
        `• Langkah cepat: tes di skala kecil dulu, ukur latensi nyata, baru naikin kapasitas.\n\n` +
        `(Dirutekan lewat AVATAR CALO Public MoE — jalur Spesialis Sintesis Kilat.)`
      )
    case 'joki-naskah':
      return (
        `${failoverBannerId}[PRATINJAU MoE · joki-naskah → ${lane}]\n` +
        `Versi naskah lebih hidup & anti-robot buat "${cleanPrompt}":\n\n` +
        `"Halo rekan-rekan, kami lagi merapikan jalur biar koneksi makin adem dan nggak drama pas jam ramai. Mohon izin jeda sebentar—begitu kelar, kami kabari langsung tanpa bertele-tele."\n\n` +
        `Kenapa lebih enak dibaca: kalimat pendek, jujur apa adanya, bebas jargon sok korporat.\n` +
        `(Dirutekan lewat AVATAR CALO Public MoE — jalur Spesialis Copy & Nada.)`
      )
    case 'dukun-kode':
      return (
        `${failoverBannerId}[PRATINJAU MoE · dukun-kode → ${lane}]\n` +
        `Bedah cepat buat "${cleanPrompt}":\n\n` +
        `1. Cek batas koneksi & timeout antar-layer dulu sebelum nyalahin kode utama.\n` +
        `2. Kunci state bersama pakai sinkronisasi rapi (mis. sync.RWMutex di Go) supaya aman kena traffic barengan.\n` +
        `3. Bikin satu unit test yang bisa ngulang error-nya sebelum deploy perbaikan.\n\n` +
        `(Dirutekan lewat AVATAR CALO Public MoE — jalur Spesialis Nalar & Kode.)`
      )
    case 'adem-adab':
      return (
        `${failoverBannerId}[PRATINJAU MoE · adem-adab → ${lane}]\n` +
        `Tarik napas dulu soal "${cleanPrompt}":\n\n` +
        `• Akui kendalanya dengan jujur tanpa lempar salah—orang paling menghargai kejelasan.\n` +
        `• Pegang garis merah adab: jangan korbankan privasi atau kepercayaan demi jalan pintas.\n` +
        `• Kasih langkah konkret + estimasi waktu yang realistis, lalu tepati.\n\n` +
        `(Dirutekan lewat AVATAR CALO Public MoE — jalur Spesialis Etika & Adab.)`
      )
    case 'penipu-halu':
      return (
        `${failoverBannerId}[PRATINJAU MoE · penipu-halu (SATIRE ANTI-HALU) → ${lane}]\n` +
        `Hasil Audit Ngibul buat "${cleanPrompt}":\n\n` +
        `• Radar Halu: Kedengaran terlalu manis buat jadi kenyataan—waspada jargon gede yang nutupin angka nol.\n` +
        `• Lubang Logika: Belum ada bukti ukur, batas risiko, atau biaya operasional yang jujur disebut.\n` +
        `• Versi Jujur & Beradab: "Ini yang beneran jalan hari ini, ini batasannya, dan silakan uji langsung sendiri."\n\n` +
        `(Nama doang nakal—isi tetap anti-tipu & pro-fakta. Dirutekan lewat AVATAR CALO Public MoE — jalur Audit.)`
      )
  }
}

export interface CaloSnippets {
  curl: string
  typescript: string
  python: string
}

export function buildCaloSnippets(
  origin: string,
  guestKey: string,
  aliasId: CaloAliasId,
): CaloSnippets {
  const cleanOrigin = (origin || 'https://avatar.net.id').replace(/\/+$/, '')
  const baseUrl = `${cleanOrigin}/api/calo/v1`
  const key = normalizeGuestKey(guestKey)

  const curl = [
    `curl -X POST ${baseUrl}/chat/completions \\`,
    `  -H "Content-Type: application/json" \\`,
    `  -H "Authorization: Bearer ${key}" \\`,
    `  -d '{`,
    `    "model": "${aliasId}",`,
    `    "stream": true,`,
    `    "messages": [`,
    `      { "role": "user", "content": "Audit klaim AI yang terlalu halu dalam 3 poin!" }`,
    `    ]`,
    `  }'`,
  ].join('\n')

  const typescript = [
    `import OpenAI from "openai";`,
    ``,
    `const calo = new OpenAI({`,
    `  apiKey: "${key}",`,
    `  baseURL: "${baseUrl}",`,
    `});`,
    ``,
    `const stream = await calo.chat.completions.create({`,
    `  model: "${aliasId}",`,
    `  stream: true,`,
    `  messages: [{ role: "user", content: "Bantu cek bug Go ini jam 2 pagi." }],`,
    `});`,
    ``,
    `for await (const chunk of stream) {`,
    `  process.stdout.write(chunk.choices[0]?.delta?.content ?? "");`,
    `}`,
  ].join('\n')

  const python = [
    `from openai import OpenAI`,
    ``,
    `calo = OpenAI(`,
    `    api_key="${key}",`,
    `    base_url="${baseUrl}",`,
    `)`,
    ``,
    `res = calo.chat.completions.create(`,
    `    model="${aliasId}",`,
    `    messages=[{"role": "user", "content": "Rapihin email ini biar anti-robot."}],`,
    `)`,
    ``,
    `print(res.choices[0].message.content)`,
  ].join('\n')

  return { curl, typescript, python }
}
