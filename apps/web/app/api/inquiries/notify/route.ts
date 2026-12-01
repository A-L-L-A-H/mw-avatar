import { NextRequest, NextResponse } from 'next/server'
import { apiErrorResponse, createRequestId, extractClientIp, logBackendEvent } from '@/lib/api-kit'
import { getInquiryWebhookDispatcher } from '@/lib/inquiry-webhook'
import { SlidingWindowRateLimiter } from '@/lib/security/rate-limit'

export const dynamic = 'force-dynamic'

const REF_CODE_RE = /^AVT-\d{4}-[A-Z0-9]{4}$/
const notifyRateLimiter = new SlidingWindowRateLimiter(12, 10 * 60 * 1000)

export async function POST(req: NextRequest) {
  const requestId = createRequestId()
  const ip = extractClientIp(req)
  const limit = notifyRateLimiter.check(ip)
  if (!limit.allowed) {
    return apiErrorResponse(
      429,
      'rate_limit_exceeded',
      `Too many notification requests. Retry in ${limit.retryAfterSeconds}s.`,
      { retryAfterSeconds: limit.retryAfterSeconds, requestId },
    )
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

  const referenceCode = typeof body.referenceCode === 'string' ? body.referenceCode.trim().toUpperCase() : ''
  if (!REF_CODE_RE.test(referenceCode)) {
    return apiErrorResponse(400, 'validation_error', 'Valid referenceCode (AVT-YYYY-XXXX) is required.', {
      field: 'referenceCode',
      requestId,
    })
  }

  const dispatcher = getInquiryWebhookDispatcher()
  const result = await dispatcher.dispatch({
    referenceCode,
    category: typeof body.category === 'string' ? body.category : 'contact',
    topic: typeof body.topic === 'string' ? body.topic : 'General',
    organization: typeof body.organization === 'string' ? body.organization : '',
    locale: body.locale === 'id' ? 'id' : 'en',
  })

  logBackendEvent(result.status === 'failed' ? 'warn' : 'info', 'inquiry.notify', {
    requestId,
    referenceCode,
    status: result.status,
    attempts: result.attempts,
    httpStatus: result.httpStatus,
  })

  return NextResponse.json(
    {
      ...result,
      requestId,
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
