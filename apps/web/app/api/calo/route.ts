import { NextRequest, NextResponse } from 'next/server'
import { apiErrorResponse, createRequestId, extractClientIp } from '@/lib/api-kit'
import { forwardCaloDaemonJson, tryCaloGoDaemon } from '@/lib/calo-daemon-bridge'
import { CALO_ALIASES, normalizeGuestKey } from '@/lib/calo-engine'
import {
  buildCaloHeaders,
  executeCaloCompletion,
  getActiveCaloMode,
  getCaloStore,
  getRecentCaloTraces,
  mintServerGuestKey,
  mintServerGuestKeyWithIpCap,
} from '@/lib/calo-server'

export const dynamic = 'force-dynamic'

const PUBLIC_CALO_ALIASES = CALO_ALIASES.map((alias) => ({
  id: alias.id,
  code: alias.code,
  streetTitleId: alias.streetTitleId,
  streetTitleEn: alias.streetTitleEn,
  taglineId: alias.taglineId,
  taglineEn: alias.taglineEn,
  descriptionId: alias.descriptionId,
  descriptionEn: alias.descriptionEn,
  moeLaneId: alias.moeLaneId,
  moeFallbackLaneId: alias.moeFallbackLaneId,
  moeSpecialtyId: alias.moeSpecialtyId,
  moeSpecialtyEn: alias.moeSpecialtyEn,
  samplePromptsId: alias.samplePromptsId,
  samplePromptsEn: alias.samplePromptsEn,
}))

export async function GET(request: NextRequest) {
  const daemonRes = await tryCaloGoDaemon('/v1/keys/quota', undefined, undefined, 2500)
  if (daemonRes && daemonRes.ok) {
    const daemonQuota = (await daemonRes.json().catch(() => null)) as Record<string, unknown> | null
    return NextResponse.json(
      {
        mode: 'go-daemon',
        architecture: 'mixture-of-experts',
        streaming: true,
        aliases: PUBLIC_CALO_ALIASES,
        quota: daemonQuota?.quota ?? daemonQuota,
        traces: daemonQuota?.traces ?? [],
      },
      { headers: { 'Cache-Control': 'no-store, max-age=0', 'X-Calo-Mode': 'go-daemon' } },
    )
  }

  const rawKey = request.nextUrl.searchParams.get('key')
  const store = getCaloStore()
  const key = rawKey ? normalizeGuestKey(rawKey) : mintServerGuestKey().key
  const mode = getActiveCaloMode()

  const quota = store.limiter.inspect(key)
  return NextResponse.json(
    {
      mode,
      architecture: 'mixture-of-experts',
      streaming: true,
      aliases: PUBLIC_CALO_ALIASES,
      quota,
      traces: getRecentCaloTraces(),
    },
    { headers: buildCaloHeaders(quota, { mode }) },
  )
}

export async function POST(request: NextRequest) {
  const requestId = createRequestId()
  let payload: Record<string, unknown>
  try {
    const parsed = await request.json()
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return apiErrorResponse(400, 'bad_request', 'Invalid JSON request body.', { requestId })
    }
    payload = parsed as Record<string, unknown>
  } catch {
    return apiErrorResponse(400, 'bad_request', 'Invalid JSON request body.', { requestId })
  }

  const action = typeof payload.action === 'string' ? payload.action.trim() : 'chat'
  const mode = getActiveCaloMode()

  if (action === 'mint-key') {
    const clientIp = extractClientIp(request)
    const minted = mintServerGuestKeyWithIpCap(clientIp)
    if (!minted.ok) {
      return apiErrorResponse(
        429,
        'rate_limit_exceeded',
        `Guest key minting is capped at 3 keys per hour per IP. Retry in ${minted.retryAfterSeconds}s.`,
        { retryAfterSeconds: minted.retryAfterSeconds, requestId },
      )
    }
    return NextResponse.json(
      {
        mode,
        key: minted.key,
        quota: minted.quota,
        traces: getRecentCaloTraces(),
      },
      { headers: buildCaloHeaders(minted.quota, { mode }) },
    )
  }

  if (action === 'reset-key') {
    return apiErrorResponse(
      410,
      'endpoint_retired',
      'Unauthenticated guest key quota reset has been retired to protect fair-use capacity.',
      { requestId },
    )
  }

  if (action === 'chat') {
    const guestKey = normalizeGuestKey(typeof payload.guestKey === 'string' ? payload.guestKey : '')
    const aliasId = typeof payload.alias === 'string' ? payload.alias : 'calo-kilat'
    const prompt = typeof payload.prompt === 'string' ? payload.prompt : ''
    const simulateOutage = payload.simulateOutage === true
    const locale = payload.locale === 'en' ? 'en' : 'id'

    const daemonRes = await tryCaloGoDaemon(
      '/v1/chat/completions',
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(guestKey && guestKey !== 'calo-guest-public'
            ? { Authorization: `Bearer ${guestKey}` }
            : {}),
        },
        body: JSON.stringify({
          model: aliasId,
          messages: prompt ? [{ role: 'user', content: prompt }] : [],
          simulate_outage: simulateOutage,
        }),
      },
      undefined,
      15_000,
    )
    if (daemonRes) {
      const forwarded = await forwardCaloDaemonJson(daemonRes, 'Failed to route CALO request.')
      return NextResponse.json(
        {
          ...forwarded.body,
          requestId,
          ...(forwarded.status === 200 ? { traces: getRecentCaloTraces() } : {}),
        },
        {
          status: forwarded.status,
          headers: { 'Cache-Control': 'no-store, max-age=0', 'X-Request-Id': requestId },
        },
      )
    }

    const result = await executeCaloCompletion({
      guestKey,
      aliasId,
      prompt,
      simulateOutage,
      locale,
    })

    if (!result.ok) {
      return NextResponse.json(
        {
          error: result.error,
          code: result.code,
          mode: result.mode,
          quota: result.quota,
          traces: getRecentCaloTraces(),
          requestId,
        },
        {
          status: result.status,
          headers: buildCaloHeaders(result.quota, { mode: result.mode }),
        },
      )
    }

    return NextResponse.json(
      {
        id: result.id,
        alias: result.alias.id,
        upstreamModel: result.upstreamModel,
        mode: result.mode,
        failover: result.failover,
        latencyMs: result.latencyMs,
        content: result.content,
        usage: {
          promptTokens: result.promptTokens,
          completionTokens: result.completionTokens,
          totalTokens: result.promptTokens + result.completionTokens,
        },
        quota: result.quota,
        trace: result.trace,
        traces: getRecentCaloTraces(),
      },
      {
        status: 200,
        headers: buildCaloHeaders(result.quota, {
          alias: result.alias.id,
          upstreamModel: result.upstreamModel,
          failover: result.failover,
          mode: result.mode,
        }),
      },
    )
  }

  return apiErrorResponse(400, 'bad_request', 'Unsupported CALO action.', { requestId })
}
