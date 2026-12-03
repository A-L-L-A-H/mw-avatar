import { NextRequest, NextResponse } from 'next/server'
import { forwardCaloDaemonJson, tryCaloGoDaemon } from '@/lib/calo-daemon-bridge'
import { normalizeGuestKey } from '@/lib/calo-engine'
import {
  buildCaloHeaders,
  createOpenAICompletionPayload,
  executeCaloCompletion,
  executeCaloStream,
} from '@/lib/calo-server'

export const dynamic = 'force-dynamic'

interface OpenAIMessage {
  role?: string
  content?: unknown
}

function extractPromptFromMessages(messages: unknown): string {
  if (!Array.isArray(messages)) return ''
  const parts: string[] = []
  for (const item of messages as OpenAIMessage[]) {
    if (!item || typeof item !== 'object') continue
    if (typeof item.content === 'string' && item.content.trim()) {
      const role = typeof item.role === 'string' ? item.role : 'user'
      if (role === 'user' || role === 'system') {
        parts.push(item.content.trim())
      }
    }
  }
  return parts.join('\n\n').trim()
}

export async function POST(request: NextRequest) {
  let body: Record<string, unknown>
  try {
    const parsed = await request.json()
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return NextResponse.json(
        { error: { message: 'Invalid JSON request body.', type: 'invalid_request_error' } },
        { status: 400, headers: { 'Cache-Control': 'no-store, max-age=0' } },
      )
    }
    body = parsed as Record<string, unknown>
  } catch {
    return NextResponse.json(
      { error: { message: 'Invalid JSON request body.', type: 'invalid_request_error' } },
      { status: 400, headers: { 'Cache-Control': 'no-store, max-age=0' } },
    )
  }

  const authHeader = request.headers.get('authorization') || request.headers.get('x-calo-key') || ''
  const daemonAuthHeader = authHeader.startsWith('Bearer ') ? authHeader : ''
  const daemonKeyHeader = request.headers.get('x-calo-key') || ''
  const guestKey = normalizeGuestKey(authHeader)
  const model = typeof body.model === 'string' ? body.model : 'calo-kilat'
  const prompt =
    extractPromptFromMessages(body.messages) ||
    (typeof body.prompt === 'string' ? body.prompt.trim() : '')
  const simulateOutage = body.simulate_outage === true
  const wantStream = body.stream === true

  if (!wantStream) {
    const daemonRes = await tryCaloGoDaemon(
      '/v1/chat/completions',
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(daemonAuthHeader ? { Authorization: daemonAuthHeader } : {}),
          ...(daemonKeyHeader ? { 'X-Calo-Key': daemonKeyHeader } : {}),
        },
        body: JSON.stringify({
          model,
          messages: Array.isArray(body.messages) ? body.messages : [],
          simulate_outage: simulateOutage,
        }),
      },
      undefined,
      15_000,
    )
    if (daemonRes) {
      const forwarded = await forwardCaloDaemonJson(daemonRes, 'Failed to route CALO request.')
      return NextResponse.json(forwarded.body, {
        status: forwarded.status,
        headers: { 'Cache-Control': 'no-store, max-age=0' },
      })
    }
  }

  if (wantStream) {
    const streamResult = await executeCaloStream(
      {
        guestKey,
        aliasId: model,
        prompt,
        simulateOutage,
      },
      request.signal,
    )

    if (!streamResult.ok) {
      return NextResponse.json(
        {
          error: {
            message: streamResult.error,
            type: streamResult.status === 429 ? 'rate_limit_error' : 'api_error',
            code: streamResult.code,
          },
        },
        {
          status: streamResult.status,
          headers: buildCaloHeaders(streamResult.quota, { mode: streamResult.mode }),
        },
      )
    }

    return new Response(streamResult.stream, {
      status: 200,
      headers: {
        ...streamResult.headers,
        'Content-Type': 'text/event-stream; charset=utf-8',
        'Cache-Control': 'no-cache, no-transform',
        Connection: 'keep-alive',
      },
    })
  }

  const result = await executeCaloCompletion({
    guestKey,
    aliasId: model,
    prompt,
    simulateOutage,
  })

  if (!result.ok) {
    return NextResponse.json(
      {
        error: {
          message: result.error,
          type: result.status === 429 ? 'rate_limit_error' : 'api_error',
          code: result.code,
        },
      },
      {
        status: result.status,
        headers: buildCaloHeaders(result.quota, { mode: result.mode }),
      },
    )
  }

  return NextResponse.json(createOpenAICompletionPayload(result), {
    status: 200,
    headers: buildCaloHeaders(result.quota, {
      alias: result.alias.id,
      upstreamModel: result.upstreamModel,
      failover: result.failover,
      mode: result.mode,
    }),
  })
}
