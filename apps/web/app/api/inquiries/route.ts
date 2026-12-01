import { NextRequest, NextResponse } from 'next/server'
import {
  computeInquiryLookupHash,
  generateLookupToken,
  validatePublicInquiryInput,
  type ValidatedPublicInquiry,
} from '@avatar/db'
import { apiErrorResponse, createRequestId, extractClientIp, logBackendEvent } from '@/lib/api-kit'
import { inquiryIntakeRateLimiter } from '@/lib/security/rate-limit'

export const dynamic = 'force-dynamic'

interface CachedInquiryValidation {
  validated: ValidatedPublicInquiry
  lookupToken: string
  lookupHash: string
  expiresAt: number
}

const IDEMPOTENCY_TTL_MS = 10 * 60 * 1000 // 10 minutes
const MAX_IDEMPOTENCY_ENTRIES = 500

const globalForIdempotency = globalThis as typeof globalThis & {
  __avatarInquiryIdempotency?: Map<string, CachedInquiryValidation>
}

function getIdempotencyCache(): Map<string, CachedInquiryValidation> {
  if (!globalForIdempotency.__avatarInquiryIdempotency) {
    globalForIdempotency.__avatarInquiryIdempotency = new Map()
  }
  return globalForIdempotency.__avatarInquiryIdempotency
}

function pruneIdempotencyCache(cache: Map<string, CachedInquiryValidation>, now: number): void {
  for (const [key, entry] of cache.entries()) {
    if (entry.expiresAt <= now) cache.delete(key)
  }
  while (cache.size > MAX_IDEMPOTENCY_ENTRIES) {
    const oldest = cache.keys().next().value
    if (!oldest) break
    cache.delete(oldest)
  }
}

export async function POST(req: NextRequest) {
  const requestId = createRequestId()
  const clientKey = extractClientIp(req)
  const limit = inquiryIntakeRateLimiter.check(clientKey)
  if (!limit.allowed) {
    logBackendEvent('warn', 'inquiry.rate_limited', { requestId, retryAfterSeconds: limit.retryAfterSeconds })
    return apiErrorResponse(
      429,
      'rate_limit_exceeded',
      `Too many inquiry attempts. Please retry in ${limit.retryAfterSeconds}s.`,
      { retryAfterSeconds: limit.retryAfterSeconds, requestId },
    )
  }

  const rawIdemKey = req.headers.get('idempotency-key')?.trim()
  const scopedIdemKey =
    rawIdemKey && /^[a-zA-Z0-9_.:-]{8,128}$/.test(rawIdemKey)
      ? `${clientKey}:${rawIdemKey}`
      : null

  if (scopedIdemKey) {
    const cache = getIdempotencyCache()
    pruneIdempotencyCache(cache, Date.now())
    const cached = cache.get(scopedIdemKey)
    if (cached) {
      return NextResponse.json(
        {
          validated: cached.validated,
          lookupToken: cached.lookupToken,
          lookupHash: cached.lookupHash,
          idempotentReplay: true,
          rateLimitRemaining: limit.remaining,
        },
        {
          status: 200,
          headers: {
            'Cache-Control': 'no-store',
            'X-Request-Id': requestId,
            'X-Idempotent-Replay': 'true',
          },
        },
      )
    }
  }

  let body: Record<string, unknown>
  try {
    const parsed = await req.json()
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return apiErrorResponse(400, 'bad_request', 'Invalid JSON payload.', { requestId })
    }
    body = parsed as Record<string, unknown>
  } catch {
    return apiErrorResponse(400, 'bad_request', 'Malformed JSON body.', { requestId })
  }

  const validated = validatePublicInquiryInput(body)
  if (!validated.ok) {
    return apiErrorResponse(400, 'validation_error', validated.error, {
      field: validated.field,
      requestId,
    })
  }

  const lookupToken = generateLookupToken(16)
  const lookupHash = await computeInquiryLookupHash(validated.data.referenceCode, lookupToken)

  if (scopedIdemKey) {
    const cache = getIdempotencyCache()
    cache.set(scopedIdemKey, {
      validated: validated.data,
      lookupToken,
      lookupHash,
      expiresAt: Date.now() + IDEMPOTENCY_TTL_MS,
    })
  }

  logBackendEvent('info', 'inquiry.validated', {
    requestId,
    referenceCode: validated.data.referenceCode,
    category: validated.data.category,
    locale: validated.data.locale,
  })

  return NextResponse.json(
    {
      validated: validated.data,
      lookupToken,
      lookupHash,
      idempotentReplay: false,
      rateLimitRemaining: limit.remaining,
    },
    {
      status: 200,
      headers: {
        'Cache-Control': 'no-store',
        'X-Request-Id': requestId,
      },
    },
  )
}
