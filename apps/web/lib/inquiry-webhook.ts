import { cleanText } from '../../../packages/db/src/index'

export interface InquiryWebhookPayload {
  referenceCode: string
  category: string
  topic: string
  organization?: string
  locale: 'en' | 'id'
}

export interface WebhookDispatchResult {
  status: 'delivered' | 'unconfigured' | 'deduplicated' | 'failed'
  referenceCode: string
  attempts: number
  httpStatus?: number
  error?: string
}

export interface WebhookDeadLetterEntry {
  id: string
  referenceCode: string
  attempts: number
  lastError: string
  httpStatus?: number
  failedAt: string
}

export interface WebhookDispatcherOptions {
  webhookUrl?: string
  fetchImpl?: typeof fetch
  timeoutMs?: number
  backoffMs?: readonly number[]
  sleepFn?: (ms: number) => Promise<void>
}

const DEFAULT_BACKOFF_MS = [1000, 4000, 12000] as const
const DEFAULT_TIMEOUT_MS = 3000
const MAX_DEAD_LETTERS = 50
const MAX_DEDUPE_ENTRIES = 500
const DEDUPE_TTL_MS = 60 * 60 * 1000 // 1 hour

function defaultSleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

export class InquiryWebhookDispatcher {
  private readonly delivered = new Map<string, number>()
  private readonly deadLetters: WebhookDeadLetterEntry[] = []

  private pruneDedupe(nowMs: number): void {
    for (const [ref, ts] of this.delivered.entries()) {
      if (nowMs - ts > DEDUPE_TTL_MS) {
        this.delivered.delete(ref)
      }
    }
    while (this.delivered.size > MAX_DEDUPE_ENTRIES) {
      const oldest = this.delivered.keys().next().value
      if (!oldest) break
      this.delivered.delete(oldest)
    }
  }

  private pushDeadLetter(entry: WebhookDeadLetterEntry): void {
    this.deadLetters.unshift(entry)
    if (this.deadLetters.length > MAX_DEAD_LETTERS) {
      this.deadLetters.length = MAX_DEAD_LETTERS
    }
  }

  getDiagnostics(webhookUrl = process.env.AVATAR_ALERT_WEBHOOK_URL?.trim() || '') {
    return {
      configured: Boolean(webhookUrl),
      deduplicatedCacheSize: this.delivered.size,
      deadLetterCount: this.deadLetters.length,
      recentDeadLetters: this.deadLetters.slice(0, 5),
    }
  }

  async dispatch(
    raw: InquiryWebhookPayload,
    opts?: WebhookDispatcherOptions,
  ): Promise<WebhookDispatchResult> {
    const referenceCode = cleanText(raw.referenceCode, 32).toUpperCase()
    const webhookUrl = (opts?.webhookUrl ?? process.env.AVATAR_ALERT_WEBHOOK_URL ?? '').trim()

    if (!webhookUrl) {
      return {
        status: 'unconfigured',
        referenceCode,
        attempts: 0,
      }
    }

    // Basic SSRF defense: require http(s) URL
    let parsedUrl: URL
    try {
      parsedUrl = new URL(webhookUrl)
      if (parsedUrl.protocol !== 'https:' && parsedUrl.protocol !== 'http:') {
        return {
          status: 'failed',
          referenceCode,
          attempts: 0,
          error: 'Webhook URL must use http or https protocol.',
        }
      }
    } catch {
      return {
        status: 'failed',
        referenceCode,
        attempts: 0,
        error: 'Malformed AVATAR_ALERT_WEBHOOK_URL.',
      }
    }

    const nowMs = Date.now()
    this.pruneDedupe(nowMs)
    if (this.delivered.has(referenceCode)) {
      return {
        status: 'deduplicated',
        referenceCode,
        attempts: 0,
      }
    }

    const fetchImpl = opts?.fetchImpl ?? fetch
    const timeoutMs = opts?.timeoutMs ?? DEFAULT_TIMEOUT_MS
    const backoffMs = opts?.backoffMs ?? DEFAULT_BACKOFF_MS
    const sleepFn = opts?.sleepFn ?? defaultSleep

    // Strictly zero-PII notification body (no email, no raw message body)
    const body = JSON.stringify({
      event: 'avatar.inquiry.created',
      referenceCode,
      category: cleanText(raw.category, 40) || 'contact',
      topic: cleanText(raw.topic, 120) || 'General',
      organization: cleanText(raw.organization, 160) || 'Independent',
      locale: raw.locale === 'id' ? 'id' : 'en',
      text: `[AVATAR] New inquiry ${referenceCode} · ${cleanText(raw.topic, 80)} (${cleanText(raw.category, 32)})`,
      dispatchedAt: new Date().toISOString(),
    })

    let lastError = 'Unknown webhook error'
    let lastHttpStatus: number | undefined

    for (let attempt = 1; attempt <= backoffMs.length; attempt++) {
      const controller = new AbortController()
      const timer = setTimeout(() => controller.abort(), timeoutMs)
      try {
        const res = await fetchImpl(parsedUrl.toString(), {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            'User-Agent': 'AVATAR-Ops-Notifier/1.0',
            'X-Avatar-Event': 'inquiry.created',
            'Idempotency-Key': referenceCode,
          },
          body,
          signal: controller.signal,
        })
        clearTimeout(timer)
        lastHttpStatus = res.status
        if (res.ok) {
          this.delivered.set(referenceCode, Date.now())
          return {
            status: 'delivered',
            referenceCode,
            attempts: attempt,
            httpStatus: res.status,
          }
        }
        lastError = `HTTP ${res.status}`
        // Do not retry 4xx permanent client errors except 429
        if (res.status >= 400 && res.status < 500 && res.status !== 429) {
          break
        }
      } catch (err) {
        clearTimeout(timer)
        lastError = err instanceof Error ? err.message : 'Network error'
      }

      if (attempt < backoffMs.length) {
        const delay = backoffMs[attempt - 1] ?? 1000
        if (delay > 0) {
          await sleepFn(delay)
        }
      }
    }

    this.pushDeadLetter({
      id: `dlq_${Date.now().toString(36)}_${Math.random().toString(36).slice(2, 6)}`,
      referenceCode,
      attempts: backoffMs.length,
      lastError,
      httpStatus: lastHttpStatus,
      failedAt: new Date().toISOString(),
    })

    return {
      status: 'failed',
      referenceCode,
      attempts: backoffMs.length,
      httpStatus: lastHttpStatus,
      error: lastError,
    }
  }
}

const globalForWebhook = globalThis as typeof globalThis & {
  __avatarInquiryWebhookDispatcher?: InquiryWebhookDispatcher
}

export function getInquiryWebhookDispatcher(): InquiryWebhookDispatcher {
  if (!globalForWebhook.__avatarInquiryWebhookDispatcher) {
    globalForWebhook.__avatarInquiryWebhookDispatcher = new InquiryWebhookDispatcher()
  }
  return globalForWebhook.__avatarInquiryWebhookDispatcher
}
