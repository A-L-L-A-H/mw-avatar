import { NextRequest, NextResponse } from 'next/server'

export type ApiErrorCode =
  | 'bad_request'
  | 'validation_error'
  | 'unauthorized'
  | 'forbidden'
  | 'not_found'
  | 'conflict'
  | 'endpoint_retired'
  | 'rate_limit_exceeded'
  | 'upstream_unavailable'
  | 'upstream_error'
  | 'internal_error'

export interface ApiErrorEnvelope {
  error: {
    code: ApiErrorCode
    message: string
    field?: string
    retryAfterSeconds?: number
    details?: Record<string, unknown>
  }
  requestId: string
}

const SECRET_KEY_RE = /(api[_-]?key|token|secret|password|authorization|cookie|email|prompt|message)/i

export function createRequestId(): string {
  const ts = Date.now().toString(36)
  const rand = Math.random().toString(36).slice(2, 8)
  return `req_${ts}_${rand}`
}

export function extractClientIp(req: NextRequest): string {
  const forwarded = req.headers.get('x-forwarded-for')
  if (forwarded) {
    const first = forwarded.split(',')[0]?.trim()
    if (first) return first.slice(0, 64)
  }
  const realIp = req.headers.get('x-real-ip')?.trim()
  if (realIp) return realIp.slice(0, 64)
  return 'unknown'
}

export function extractSandboxSessionKey(req: NextRequest): string {
  const headerKey = req.headers.get('x-avatar-sandbox-session')?.trim()
  if (headerKey && /^[a-zA-Z0-9_-]{4,64}$/.test(headerKey)) {
    return `sess:${headerKey}`
  }
  const cookieKey = req.cookies.get('avatar_sandbox_sid')?.value?.trim()
  if (cookieKey && /^[a-zA-Z0-9_-]{4,64}$/.test(cookieKey)) {
    return `sess:${cookieKey}`
  }
  return `ip:${extractClientIp(req)}`
}

export function apiErrorResponse(
  status: number,
  code: ApiErrorCode,
  message: string,
  options?: {
    field?: string
    retryAfterSeconds?: number
    details?: Record<string, unknown>
    headers?: Record<string, string>
    requestId?: string
  },
): NextResponse<ApiErrorEnvelope> {
  const requestId = options?.requestId ?? createRequestId()
  const headers: Record<string, string> = {
    'Cache-Control': 'no-store',
    'X-Request-Id': requestId,
    ...(options?.headers ?? {}),
  }
  if (options?.retryAfterSeconds !== undefined) {
    headers['Retry-After'] = String(options.retryAfterSeconds)
  }
  return NextResponse.json<ApiErrorEnvelope>(
    {
      error: {
        code,
        message,
        ...(options?.field ? { field: options.field } : {}),
        ...(options?.retryAfterSeconds !== undefined
          ? { retryAfterSeconds: options.retryAfterSeconds }
          : {}),
        ...(options?.details ? { details: options.details } : {}),
      },
      requestId,
    },
    { status, headers },
  )
}

export function scrubLogFields(meta: Record<string, unknown>): Record<string, unknown> {
  const clean: Record<string, unknown> = {}
  for (const [k, v] of Object.entries(meta)) {
    if (SECRET_KEY_RE.test(k)) {
      clean[k] = '[REDACTED]'
    } else if (typeof v === 'string' && v.length > 240) {
      clean[k] = `${v.slice(0, 240)}…`
    } else {
      clean[k] = v
    }
  }
  return clean
}

export function logBackendEvent(
  level: 'info' | 'warn' | 'error',
  event: string,
  meta: Record<string, unknown> = {},
): void {
  const entry = {
    ts: new Date().toISOString(),
    level,
    service: 'avatar-web-api',
    event,
    ...scrubLogFields(meta),
  }
  if (level === 'error') {
    console.error(JSON.stringify(entry))
  } else if (level === 'warn') {
    console.warn(JSON.stringify(entry))
  } else {
    console.info(JSON.stringify(entry))
  }
}
