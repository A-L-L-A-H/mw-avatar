import { GoogleGenAI, ThinkingLevel } from '@google/genai'
import {
  buildSimulatedCaloReply,
  CALO_ALIASES,
  CALO_DEFAULT_DAILY_LIMIT,
  CALO_DEFAULT_RPM_LIMIT,
  CALO_DEFAULT_TPM_LIMIT,
  CALO_MAX_PROMPT_CHARS,
  CaloLaneCircuitBreaker,
  CaloRateLimiter,
  estimateTokens,
  findCaloAlias,
  maskGuestKey,
  mintGuestKey,
  normalizeGuestKey,
  sanitizeCaloOutput,
  type CaloAliasId,
  type CaloLaneCircuitSnapshot,
  type CaloMode,
  type CaloModelAlias,
  type CaloQuotaSnapshot,
  type CaloRoutingTrace,
} from './calo-engine'
import type { Locale } from './i18n'
import { SlidingWindowRateLimiter } from './security/rate-limit'

interface CaloRuntimeStore {
  limiter: CaloRateLimiter
  circuitBreaker: CaloLaneCircuitBreaker
  mintIpLimiter: SlidingWindowRateLimiter
  traces: CaloRoutingTrace[]
  seq: number
  inactiveUpstreamKey?: boolean
}

const globalForCalo = globalThis as typeof globalThis & {
  __avatarCaloStore?: CaloRuntimeStore
}

function parsePositiveInt(raw: string | undefined, fallback: number): number {
  const parsed = Number.parseInt((raw || '').trim(), 10)
  return Number.isFinite(parsed) && parsed > 0 ? parsed : fallback
}

function getUsableUpstreamApiKey(): string {
  const raw = (process.env.GEMINI_API_KEY || '').trim()
  if (!raw) return ''
  // Ignore common placeholder values so unconfigured environments enter transparent preview mode cleanly
  if (
    /^(MY_|YOUR_|PLACEHOLDER|DUMMY|TEST_|CHANGEME|REPLACE_ME|INSERT_|<)/i.test(raw) ||
    raw.length < 20
  ) {
    return ''
  }
  if (getCaloStore().inactiveUpstreamKey) {
    return ''
  }
  return raw
}

function isInvalidApiKeyError(err: unknown): boolean {
  const msg = err instanceof Error ? err.message : String(err || '')
  return /API_KEY_INVALID|API key not valid/i.test(msg)
}

export function getCaloStore(): CaloRuntimeStore {
  if (!globalForCalo.__avatarCaloStore) {
    const rpm = parsePositiveInt(process.env.CALO_RPM_LIMIT, CALO_DEFAULT_RPM_LIMIT)
    const daily = parsePositiveInt(process.env.CALO_DAILY_LIMIT, CALO_DEFAULT_DAILY_LIMIT)
    const tpm = parsePositiveInt(process.env.CALO_TPM_LIMIT, CALO_DEFAULT_TPM_LIMIT)
    globalForCalo.__avatarCaloStore = {
      limiter: new CaloRateLimiter(rpm, daily, tpm),
      circuitBreaker: new CaloLaneCircuitBreaker(3, 60_000, 45_000),
      // Cap guest key minting at 3 keys per hour per client IP to block quota-bypass farms
      mintIpLimiter: new SlidingWindowRateLimiter(3, 60 * 60 * 1000),
      traces: [],
      seq: 1,
    }
  }
  return globalForCalo.__avatarCaloStore
}

export function getActiveCaloMode(): CaloMode {
  if (getUsableUpstreamApiKey()) {
    return 'moe-live'
  }
  return 'moe-preview'
}

export function getCaloHealthSnapshot(): {
  mode: CaloMode
  architecture: 'mixture-of-experts'
  streaming: true
  limits: { rpm: number; tpm: number; daily: number; maxPromptChars: number }
  lanes: CaloLaneCircuitSnapshot[]
} {
  const store = getCaloStore()
  const laneIds = [
    ...new Set([
      ...CALO_ALIASES.map((a) => a.moeLaneId),
      ...CALO_ALIASES.map((a) => a.moeFallbackLaneId),
    ]),
  ]
  return {
    mode: getActiveCaloMode(),
    architecture: 'mixture-of-experts',
    streaming: true,
    limits: {
      rpm: store.limiter.rpmLimit,
      tpm: store.limiter.tpmLimit,
      daily: store.limiter.dailyLimit,
      maxPromptChars: CALO_MAX_PROMPT_CHARS,
    },
    lanes: store.circuitBreaker.getAllSnapshots(laneIds),
  }
}

export function recordCaloTrace(entry: Omit<CaloRoutingTrace, 'id' | 'timestamp'>): CaloRoutingTrace {
  const store = getCaloStore()
  const trace: CaloRoutingTrace = {
    ...entry,
    id: `calo-tr-${String(store.seq++).padStart(4, '0')}`,
    timestamp: new Date().toISOString(),
  }
  store.traces = [trace, ...store.traces].slice(0, 25)
  return trace
}

export function getRecentCaloTraces(): CaloRoutingTrace[] {
  return getCaloStore().traces
}

export interface CaloCompletionInput {
  guestKey: string
  aliasId: string
  prompt: string
  simulateOutage?: boolean
  locale?: Locale
}

export interface CaloCompletionSuccess {
  ok: true
  status: 200
  id: string
  created: number
  alias: CaloModelAlias
  upstreamModel: string
  mode: CaloMode
  failover: boolean
  latencyMs: number
  content: string
  promptTokens: number
  completionTokens: number
  quota: CaloQuotaSnapshot
  trace: CaloRoutingTrace
}

export interface CaloCompletionError {
  ok: false
  status: 400 | 429 | 502
  code: string
  error: string
  mode: CaloMode
  quota?: CaloQuotaSnapshot
}

export type CaloCompletionResult = CaloCompletionSuccess | CaloCompletionError

export type CaloStreamResult =
  | {
      ok: true
      stream: ReadableStream<Uint8Array>
      headers: Record<string, string>
    }
  | CaloCompletionError

function createUpstreamClient(apiKey: string): GoogleGenAI {
  return new GoogleGenAI({
    apiKey,
    httpOptions: {
      headers: {
        'User-Agent': 'aistudio-build',
      },
    },
  })
}

async function invokeLiveLane(
  ai: GoogleGenAI,
  model: 'gemini-3.1-flash-lite' | 'gemini-4-hydrogen',
  alias: CaloModelAlias,
  prompt: string,
): Promise<string> {
  const config: Record<string, unknown> = {
    systemInstruction: alias.systemInstruction,
  }
  if (alias.thinkingHigh && model === 'gemini-4-hydrogen') {
    config.thinkingConfig = { thinkingLevel: ThinkingLevel.HIGH }
  }

  const response = await ai.models.generateContent({
    model,
    contents: prompt,
    config,
  })

  const text = sanitizeCaloOutput((response.text || '').trim())
  if (!text) {
    throw new Error('MoE specialist lane returned an empty completion.')
  }
  return text
}

function redactTracePreview(promptTokens: number, status: number): string {
  if (status === 429) return '[PRIVACY REDACTED · RATE LIMITED]'
  if (status >= 500) return '[PRIVACY REDACTED · LANE ERROR]'
  return `[PRIVACY REDACTED · ~${promptTokens} tok]`
}

function buildRateLimitMessage(
  reason: 'rpm_exceeded' | 'tpm_exceeded' | 'daily_exceeded' | undefined,
  quota: CaloQuotaSnapshot,
  locale: Locale,
): string {
  if (reason === 'daily_exceeded') {
    return locale === 'id'
      ? `Kuota harian gratis (${quota.dailyLimit} req/hari) untuk kunci ini sudah habis. Coba lagi besok (UTC) atau cetak kunci tamu baru.`
      : `Daily free cap (${quota.dailyLimit} req/day) exhausted for this guest key. Retry tomorrow (UTC) or mint a fresh key.`
  }
  if (reason === 'tpm_exceeded') {
    return locale === 'id'
      ? `Batas token per menit (${quota.tpmLimit} TPM) tercapai. Tunggu ${quota.retryAfterSec} detik sebelum kirim prompt berikutnya.`
      : `Token-per-minute limit (${quota.tpmLimit} TPM) reached. Retry in ${quota.retryAfterSec}s.`
  }
  return locale === 'id'
    ? `Woles bro—batas ${quota.rpmLimit} req/menit (RPM) kena! Tunggu ${quota.retryAfterSec} detik sebelum lempar prompt lagi.`
    : `Easy there—${quota.rpmLimit} RPM cap hit! Wait ${quota.retryAfterSec}s before firing again.`
}

function validateAndGateRequest(input: CaloCompletionInput):
  | {
      ok: true
      startedAt: number
      store: CaloRuntimeStore
      guestKey: string
      prompt: string
      promptTokens: number
      locale: Locale
      alias: CaloModelAlias
      quota: CaloQuotaSnapshot
    }
  | CaloCompletionError {
  const startedAt = Date.now()
  const store = getCaloStore()
  const guestKey = normalizeGuestKey(input.guestKey)
  const prompt = (input.prompt || '').trim()
  const locale: Locale = input.locale === 'en' ? 'en' : 'id'

  const alias = findCaloAlias(input.aliasId)
  if (!alias) {
    return {
      ok: false,
      status: 400,
      code: 'unknown_alias',
      error: `Unknown CALO model alias "${input.aliasId}". Available: ${CALO_ALIASES.map((a) => a.id).join(', ')}.`,
      mode: getActiveCaloMode(),
      quota: store.limiter.inspect(guestKey),
    }
  }

  if (!prompt) {
    return {
      ok: false,
      status: 400,
      code: 'empty_prompt',
      error: locale === 'id' ? 'Prompt tidak boleh kosong.' : 'Prompt cannot be empty.',
      mode: getActiveCaloMode(),
      quota: store.limiter.inspect(guestKey),
    }
  }

  if (prompt.length > CALO_MAX_PROMPT_CHARS) {
    return {
      ok: false,
      status: 400,
      code: 'prompt_too_long',
      error:
        locale === 'id'
          ? `Prompt terlalu panjang (maksimal ${CALO_MAX_PROMPT_CHARS} karakter untuk jalur tamu publik).`
          : `Prompt exceeds the ${CALO_MAX_PROMPT_CHARS}-character public guest limit.`,
      mode: getActiveCaloMode(),
      quota: store.limiter.inspect(guestKey),
    }
  }

  const promptTokens = estimateTokens(prompt)
  const gate = store.limiter.allow(guestKey, startedAt, promptTokens + 128)
  if (!gate.allowed) {
    const mode = getActiveCaloMode()
    recordCaloTrace({
      alias: alias.id,
      upstreamModel: 'rate-limiter',
      mode,
      failover: false,
      status: 429,
      latencyMs: Math.max(1, Date.now() - startedAt),
      estimatedTokens: 0,
      keyPrefix: maskGuestKey(guestKey),
      promptPreview: redactTracePreview(promptTokens, 429),
    })

    return {
      ok: false,
      status: 429,
      code: gate.reason || 'rate_limit_exceeded',
      error: buildRateLimitMessage(gate.reason, gate.quota, locale),
      mode,
      quota: gate.quota,
    }
  }

  return {
    ok: true,
    startedAt,
    store,
    guestKey,
    prompt,
    promptTokens,
    locale,
    alias,
    quota: gate.quota,
  }
}

export async function executeCaloCompletion(
  input: CaloCompletionInput,
): Promise<CaloCompletionResult> {
  const gated = validateAndGateRequest(input)
  if (!gated.ok) return gated

  const { startedAt, store, guestKey, prompt, promptTokens, locale, alias } = gated
  const apiKey = getUsableUpstreamApiKey()

  if (apiKey) {
    const ai = createUpstreamClient(apiKey)
    const primaryOpen = !store.circuitBreaker.canAttempt(alias.moeLaneId)
    let failover = Boolean(input.simulateOutage) || primaryOpen
    let publicLane = failover ? alias.moeFallbackLaneId : alias.moeLaneId
    let content = ''
    let keyInactive = false

    try {
      if (failover) {
        if (!store.circuitBreaker.canAttempt(alias.moeFallbackLaneId)) {
          throw new Error('Fallback MoE lane circuit is in cooldown.')
        }
        content = await invokeLiveLane(ai, alias.fallbackUpstream, alias, prompt)
        store.circuitBreaker.recordSuccess(alias.moeFallbackLaneId)
      } else {
        try {
          content = await invokeLiveLane(ai, alias.primaryUpstream, alias, prompt)
          store.circuitBreaker.recordSuccess(alias.moeLaneId)
        } catch (primaryErr) {
          if (isInvalidApiKeyError(primaryErr)) {
            throw primaryErr
          }
          store.circuitBreaker.recordFailure(alias.moeLaneId)
          failover = true
          publicLane = alias.moeFallbackLaneId
          if (!store.circuitBreaker.canAttempt(alias.moeFallbackLaneId)) {
            throw new Error('Fallback MoE lane circuit is in cooldown.')
          }
          content = await invokeLiveLane(ai, alias.fallbackUpstream, alias, prompt)
          store.circuitBreaker.recordSuccess(alias.moeFallbackLaneId)
        }
      }
    } catch (err) {
      if (isInvalidApiKeyError(err)) {
        store.inactiveUpstreamKey = true
        keyInactive = true
      } else {
        store.circuitBreaker.recordFailure(publicLane)
        // Refund guest quota so dual-lane 502 never penalizes visitor
        const refundedQuota = store.limiter.refund(guestKey)
        recordCaloTrace({
          alias: alias.id,
          upstreamModel: publicLane,
          mode: 'moe-live',
          failover,
          status: 502,
          latencyMs: Math.max(1, Date.now() - startedAt),
          estimatedTokens: 0,
          keyPrefix: maskGuestKey(guestKey),
          promptPreview: redactTracePreview(promptTokens, 502),
        })
        return {
          ok: false,
          status: 502,
          code: 'moe_lane_error',
          error: sanitizeCaloOutput(
            locale === 'id'
              ? `Jalur spesialis MoE (${publicLane}) sedang padat. Kuota kamu sudah dikembalikan otomatis—coba lagi sebentar.`
              : `MoE specialist lane (${publicLane}) is temporarily busy. Your quota was refunded—please retry shortly.`,
          ),
          mode: 'moe-live',
          quota: refundedQuota,
        }
      }
    }

    if (!keyInactive) {
      const latencyMs = Math.max(1, Date.now() - startedAt)
      const completionTokens = estimateTokens(content)
      const updatedQuota = store.limiter.recordActualTokens(
        guestKey,
        promptTokens + completionTokens,
      )
      const trace = recordCaloTrace({
        alias: alias.id,
        upstreamModel: publicLane,
        mode: 'moe-live',
        failover,
        status: 200,
        latencyMs,
        estimatedTokens: promptTokens + completionTokens,
        keyPrefix: maskGuestKey(guestKey),
        promptPreview: redactTracePreview(promptTokens, 200),
      })

      return {
        ok: true,
        status: 200,
        id: `chatcmpl-${trace.id}`,
        created: Math.floor(Date.now() / 1000),
        alias,
        upstreamModel: publicLane,
        mode: 'moe-live',
        failover,
        latencyMs,
        content,
        promptTokens,
        completionTokens,
        quota: updatedQuota,
        trace,
      }
    }
  }

  // Deterministic public MoE preview mode when live inference capacity is offline
  const failover = Boolean(input.simulateOutage)
  const publicLane = failover ? alias.moeFallbackLaneId : alias.moeLaneId
  const content = sanitizeCaloOutput(buildSimulatedCaloReply(alias, prompt, failover, locale))
  const latencyMs = Math.max(18, Date.now() - startedAt + (failover ? 64 : 28))
  const completionTokens = estimateTokens(content)
  const updatedQuota = store.limiter.recordActualTokens(
    guestKey,
    promptTokens + completionTokens,
  )
  const trace = recordCaloTrace({
    alias: alias.id,
    upstreamModel: publicLane,
    mode: 'moe-preview',
    failover,
    status: 200,
    latencyMs,
    estimatedTokens: promptTokens + completionTokens,
    keyPrefix: maskGuestKey(guestKey),
    promptPreview: redactTracePreview(promptTokens, 200),
  })

  return {
    ok: true,
    status: 200,
    id: `chatcmpl-${trace.id}`,
    created: Math.floor(Date.now() / 1000),
    alias,
    upstreamModel: publicLane,
    mode: 'moe-preview',
    failover,
    latencyMs,
    content,
    promptTokens,
    completionTokens,
    quota: updatedQuota,
    trace,
  }
}

function encodeSseChunk(
  completionId: string,
  created: number,
  aliasId: CaloAliasId,
  delta: Record<string, unknown>,
  finishReason: string | null = null,
): Uint8Array {
  const payload = {
    id: completionId,
    object: 'chat.completion.chunk',
    created,
    model: aliasId,
    choices: [
      {
        index: 0,
        delta,
        finish_reason: finishReason,
      },
    ],
  }
  return new TextEncoder().encode(`data: ${JSON.stringify(payload)}\n\n`)
}

/**
 * OpenAI-compatible Server-Sent Events (`text/event-stream`) streamer (`stream: true`).
 * Uses native streaming in live MoE mode and deterministic word chunking in preview mode,
 * sanitizing every emitted delta chunk through the zero-vendor filter.
 */
export async function executeCaloStream(
  input: CaloCompletionInput,
  abortSignal?: AbortSignal,
): Promise<CaloStreamResult> {
  const gated = validateAndGateRequest(input)
  if (!gated.ok) return gated

  const { startedAt, store, guestKey, prompt, promptTokens, locale, alias, quota } = gated
  const apiKey = getUsableUpstreamApiKey()
  const created = Math.floor(Date.now() / 1000)
  const completionId = `chatcmpl-stream-${Date.now().toString(36)}`
  const primaryOpen = !store.circuitBreaker.canAttempt(alias.moeLaneId)
  const initialFailover = Boolean(input.simulateOutage) || primaryOpen
  const initialLane = initialFailover ? alias.moeFallbackLaneId : alias.moeLaneId

  if (apiKey) {
    const ai = createUpstreamClient(apiKey)
    const activeUpstream = initialFailover ? alias.fallbackUpstream : alias.primaryUpstream
    const config: Record<string, unknown> = {
      systemInstruction: alias.systemInstruction,
    }
    if (alias.thinkingHigh && activeUpstream === 'gemini-4-hydrogen') {
      config.thinkingConfig = { thinkingLevel: ThinkingLevel.HIGH }
    }

    try {
      const responseStream = await ai.models.generateContentStream({
        model: activeUpstream,
        contents: prompt,
        config,
      })

      const headers = buildCaloHeaders(quota, {
        alias: alias.id,
        upstreamModel: initialLane,
        failover: initialFailover,
        mode: 'moe-live',
      })

      const stream = new ReadableStream<Uint8Array>({
        async start(controller) {
          let emittedText = ''
          try {
            controller.enqueue(encodeSseChunk(completionId, created, alias.id, { role: 'assistant' }))
            for await (const chunk of responseStream) {
              if (abortSignal?.aborted) break
              const piece = sanitizeCaloOutput(chunk.text || '')
              if (piece) {
                emittedText += piece
                controller.enqueue(
                  encodeSseChunk(completionId, created, alias.id, { content: piece }),
                )
              }
            }
            if (!abortSignal?.aborted) {
              controller.enqueue(encodeSseChunk(completionId, created, alias.id, {}, 'stop'))
              controller.enqueue(new TextEncoder().encode('data: [DONE]\n\n'))
            }
            store.circuitBreaker.recordSuccess(initialLane)
            const completionTokens = estimateTokens(emittedText)
            store.limiter.recordActualTokens(guestKey, promptTokens + completionTokens)
            recordCaloTrace({
              alias: alias.id,
              upstreamModel: initialLane,
              mode: 'moe-live',
              failover: initialFailover,
              status: 200,
              latencyMs: Math.max(1, Date.now() - startedAt),
              estimatedTokens: promptTokens + completionTokens,
              keyPrefix: maskGuestKey(guestKey),
              promptPreview: redactTracePreview(promptTokens, 200),
            })
            controller.close()
          } catch (err) {
            store.circuitBreaker.recordFailure(initialLane)
            if (!emittedText) {
              store.limiter.refund(guestKey)
            }
            controller.error(err)
          }
        },
      })

      return { ok: true, stream, headers }
    } catch (err) {
      if (isInvalidApiKeyError(err)) {
        store.inactiveUpstreamKey = true
      } else {
        store.circuitBreaker.recordFailure(initialLane)
        const refundedQuota = store.limiter.refund(guestKey)
        return {
          ok: false,
          status: 502,
          code: 'moe_lane_error',
          error: sanitizeCaloOutput(
            locale === 'id'
              ? `Jalur streaming MoE (${initialLane}) sedang padat. Kuota dikembalikan—coba lagi sebentar.`
              : `MoE streaming lane (${initialLane}) is temporarily busy. Quota refunded—please retry shortly.`,
          ),
          mode: 'moe-live',
          quota: refundedQuota,
        }
      }
    }
  }

  // Deterministic SSE preview stream
  const failover = Boolean(input.simulateOutage)
  const publicLane = failover ? alias.moeFallbackLaneId : alias.moeLaneId
  const fullText = sanitizeCaloOutput(buildSimulatedCaloReply(alias, prompt, failover, locale))
  const completionTokens = estimateTokens(fullText)
  const updatedQuota = store.limiter.recordActualTokens(
    guestKey,
    promptTokens + completionTokens,
  )
  const trace = recordCaloTrace({
    alias: alias.id,
    upstreamModel: publicLane,
    mode: 'moe-preview',
    failover,
    status: 200,
    latencyMs: Math.max(18, Date.now() - startedAt + 24),
    estimatedTokens: promptTokens + completionTokens,
    keyPrefix: maskGuestKey(guestKey),
    promptPreview: redactTracePreview(promptTokens, 200),
  })

  const headers = buildCaloHeaders(updatedQuota, {
    alias: alias.id,
    upstreamModel: publicLane,
    failover,
    mode: 'moe-preview',
  })

  const tokens = fullText.match(/\S+\s*/g) ?? [fullText]
  const stream = new ReadableStream<Uint8Array>({
    start(controller) {
      const id = `chatcmpl-${trace.id}`
      controller.enqueue(encodeSseChunk(id, created, alias.id, { role: 'assistant' }))
      for (let i = 0; i < tokens.length; i += 4) {
        if (abortSignal?.aborted) break
        const slice = tokens.slice(i, i + 4).join('')
        controller.enqueue(encodeSseChunk(id, created, alias.id, { content: slice }))
      }
      if (!abortSignal?.aborted) {
        controller.enqueue(encodeSseChunk(id, created, alias.id, {}, 'stop'))
        controller.enqueue(new TextEncoder().encode('data: [DONE]\n\n'))
      }
      controller.close()
    },
  })

  return { ok: true, stream, headers }
}

export function buildCaloHeaders(
  quota: CaloQuotaSnapshot | undefined,
  extra?: {
    alias?: CaloAliasId
    upstreamModel?: string
    failover?: boolean
    mode?: CaloMode
  },
): Record<string, string> {
  const headers: Record<string, string> = {
    'Cache-Control': 'no-store, max-age=0',
  }
  if (extra?.alias) headers['X-Calo-Alias'] = extra.alias
  if (extra?.upstreamModel) {
    headers['X-Calo-Expert-Lane'] = extra.upstreamModel
    headers['X-Calo-Upstream'] = extra.upstreamModel
  }
  if (typeof extra?.failover === 'boolean') headers['X-Calo-Failover'] = String(extra.failover)
  if (extra?.mode) headers['X-Calo-Mode'] = extra.mode

  if (quota) {
    headers['X-RateLimit-Limit-RPM'] = String(quota.rpmLimit)
    headers['X-RateLimit-Remaining-RPM'] = String(quota.rpmRemaining)
    headers['X-RateLimit-Limit-TPM'] = String(quota.tpmLimit)
    headers['X-RateLimit-Remaining-TPM'] = String(quota.tpmRemaining)
    headers['X-RateLimit-Limit-Daily'] = String(quota.dailyLimit)
    headers['X-RateLimit-Remaining-Daily'] = String(quota.dailyRemaining)
    if (quota.retryAfterSec > 0) {
      headers['Retry-After'] = String(quota.retryAfterSec)
    }
  }
  return headers
}

export function createOpenAICompletionPayload(result: CaloCompletionSuccess) {
  return {
    id: result.id,
    object: 'chat.completion',
    created: result.created,
    model: result.alias.id,
    choices: [
      {
        index: 0,
        message: {
          role: 'assistant',
          content: result.content,
        },
        finish_reason: 'stop',
      },
    ],
    usage: {
      prompt_tokens: result.promptTokens,
      completion_tokens: result.completionTokens,
      total_tokens: result.promptTokens + result.completionTokens,
    },
    calo: {
      alias: result.alias.id,
      architecture: 'mixture-of-experts',
      expert_lane: result.upstreamModel,
      failover: result.failover,
      mode: result.mode,
      latency_ms: result.latencyMs,
    },
  }
}

export function mintServerGuestKey(): { key: string; quota: CaloQuotaSnapshot } {
  const key = mintGuestKey()
  const quota = getCaloStore().limiter.inspect(key)
  return { key, quota }
}

export function mintServerGuestKeyWithIpCap(
  clientIp: string,
):
  | { ok: true; key: string; quota: CaloQuotaSnapshot }
  | { ok: false; retryAfterSeconds: number } {
  const store = getCaloStore()
  const check = store.mintIpLimiter.check(clientIp)
  if (!check.allowed) {
    return { ok: false, retryAfterSeconds: check.retryAfterSeconds }
  }
  const key = mintGuestKey()
  const quota = store.limiter.inspect(key)
  return { ok: true, key, quota }
}
