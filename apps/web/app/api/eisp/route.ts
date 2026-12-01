import { NextRequest, NextResponse } from 'next/server'
import { extractSandboxSessionKey } from '@/lib/api-kit'
import {
  buildEispSnapshot,
  createEispSeedState,
  createQrisCheckout,
  EispDomainError,
  executePendingJobs,
  exportRouterOsBundle,
  generateMonthlyInvoices,
  isolateAllOverdue,
  previewIsolateOverdue,
  queueSubscriberAction,
  recordCashPayment,
  resolveQrisCheckout,
  settleTechnicianCash,
  syncRoutersFromRadar,
  type EispJobAction,
  type EispPresetId,
  type EispState,
} from '@/lib/eisp-engine'
import { forwardEispDaemonJson, tryEispGoDaemon } from '@/lib/eisp-daemon-bridge'
import { eispWriteRateLimiter, getRequestClientKey } from '@/lib/security/rate-limit'

export const dynamic = 'force-dynamic'

const MAX_SANDBOX_SESSIONS = 200
const SANDBOX_TTL_MS = 30 * 60 * 1000 // 30 minutes

const NO_STORE_HEADERS = {
  'Cache-Control': 'no-store, max-age=0',
} as const

function jsonNoStore(body: unknown, status = 200) {
  return NextResponse.json(body, { status, headers: NO_STORE_HEADERS })
}

function mapEispError(err: unknown, fallback: string) {
  if (err instanceof EispDomainError) {
    const status =
      err.code === 'DUPLICATE_PAYMENT_CONFLICT' || err.code === 'STALE_BATCH_SNAPSHOT'
        ? 409
        : err.code === 'NOT_FOUND'
          ? 404
          : 400
    return jsonNoStore({ error: err.message, code: err.code }, status)
  }
  return jsonNoStore({ error: err instanceof Error ? err.message : fallback }, 400)
}

interface EispSessionRecord {
  state: EispState
  lastAccessedAt: number
}

const globalForEisp = globalThis as typeof globalThis & {
  __avatarEispSessions?: Map<string, EispSessionRecord>
}

function getSessionMap(): Map<string, EispSessionRecord> {
  if (!globalForEisp.__avatarEispSessions) {
    globalForEisp.__avatarEispSessions = new Map()
  }
  return globalForEisp.__avatarEispSessions
}

function pruneSessions(map: Map<string, EispSessionRecord>, nowMs: number): void {
  for (const [key, entry] of map.entries()) {
    if (nowMs - entry.lastAccessedAt > SANDBOX_TTL_MS) {
      map.delete(key)
    }
  }
  while (map.size > MAX_SANDBOX_SESSIONS) {
    const oldest = map.keys().next().value
    if (!oldest) break
    map.delete(oldest)
  }
}

function getLocalEispState(sessionKey: string): EispState {
  const nowMs = Date.now()
  const map = getSessionMap()
  pruneSessions(map, nowMs)
  const existing = map.get(sessionKey)
  if (existing) {
    map.delete(sessionKey)
    existing.lastAccessedAt = nowMs
    map.set(sessionKey, existing)
    return existing.state
  }
  const fresh: EispSessionRecord = {
    state: createEispSeedState('rtrw-3pop', new Date(nowMs)),
    lastAccessedAt: nowMs,
  }
  map.set(sessionKey, fresh)
  return fresh.state
}

function resetLocalEispState(sessionKey: string, preset: EispPresetId = 'rtrw-3pop'): EispState {
  const nowMs = Date.now()
  const map = getSessionMap()
  const fresh: EispSessionRecord = {
    state: createEispSeedState(preset, new Date(nowMs)),
    lastAccessedAt: nowMs,
  }
  map.delete(sessionKey)
  map.set(sessionKey, fresh)
  return fresh.state
}

async function tryGoDaemon(path: string, init?: RequestInit): Promise<Response | null> {
  return tryEispGoDaemon(path, init)
}

async function forwardDaemonJson(
  daemonRes: Response,
  fallbackError: string,
): Promise<NextResponse> {
  const forwarded = await forwardEispDaemonJson(daemonRes, fallbackError)
  return jsonNoStore(forwarded.body, forwarded.status)
}

export async function GET(request: NextRequest) {
  const sessionKey = extractSandboxSessionKey(request)
  const scriptOnly = request.nextUrl.searchParams.get('export') === 'script'
  if (scriptOnly) {
    const daemonRes = await tryGoDaemon('/api/v1/eisp/script')
    if (daemonRes && daemonRes.ok) {
      const body = await daemonRes.text()
      return jsonNoStore({ source: 'go-daemon', script: body })
    }
    const state = getLocalEispState(sessionKey)
    return jsonNoStore({
      source: 'portable-simulator',
      script: exportRouterOsBundle(state, new Date()),
    })
  }

  const daemonRes = await tryGoDaemon('/api/v1/eisp/overview')
  if (daemonRes && daemonRes.ok) {
    const data = await daemonRes.json()
    return jsonNoStore({ source: 'go-daemon', snapshot: data.snapshot })
  }

  const state = getLocalEispState(sessionKey)
  return jsonNoStore({
    source: 'portable-simulator',
    snapshot: buildEispSnapshot(state, new Date()),
  })
}

export async function POST(request: NextRequest) {
  const sessionKey = extractSandboxSessionKey(request)
  const rate = eispWriteRateLimiter.check(getRequestClientKey(request.headers))
  if (!rate.allowed) {
    return NextResponse.json(
      { error: 'Too many E-ISP workbench actions. Please wait a few seconds and retry.' },
      {
        status: 429,
        headers: {
          ...NO_STORE_HEADERS,
          'Retry-After': String(rate.retryAfterSeconds),
        },
      },
    )
  }

  let payload: Record<string, unknown>
  try {
    const parsed = await request.json()
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      return jsonNoStore({ error: 'Invalid JSON request body.' }, 400)
    }
    payload = parsed as Record<string, unknown>
  } catch {
    return jsonNoStore({ error: 'Invalid JSON request body.' }, 400)
  }

  const action = typeof payload.action === 'string' ? payload.action.trim() : ''
  const now = new Date()

  if (action === 'preset' || action === 'reset') {
    const rawPreset = typeof payload.preset === 'string' ? payload.preset.trim() : 'rtrw-3pop'
    const preset: EispPresetId =
      rawPreset === 'kos-hotspot' || rawPreset === 'tanggal-20' ? rawPreset : 'rtrw-3pop'
    const state = resetLocalEispState(sessionKey, preset)
    return jsonNoStore({
      source: 'portable-simulator',
      snapshot: buildEispSnapshot(state, now),
    })
  }

  if (action === 'sync') {
    const routerId = typeof payload.routerId === 'string' ? payload.routerId.trim() : undefined
    const daemonRes = await tryGoDaemon('/api/v1/eisp/sync', { method: 'POST' })
    if (daemonRes && daemonRes.ok) {
      const data = await daemonRes.json()
      return jsonNoStore({ source: 'go-daemon', ...data })
    }
    const state = getLocalEispState(sessionKey)
    const result = syncRoutersFromRadar(state, routerId || undefined, now)
    return jsonNoStore({ source: 'portable-simulator', ...result })
  }

  if (action === 'generate-invoices') {
    const daemonRes = await tryGoDaemon('/api/v1/eisp/invoices/generate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({}),
    })
    if (daemonRes && daemonRes.ok) {
      const data = await daemonRes.json()
      return jsonNoStore({ source: 'go-daemon', ...data })
    }
    const state = getLocalEispState(sessionKey)
    const result = generateMonthlyInvoices(state, now)
    return jsonNoStore({ source: 'portable-simulator', ...result })
  }

  if (action === 'qris-create') {
    const invoiceId = typeof payload.invoiceId === 'string' ? payload.invoiceId.trim() : ''
    if (!invoiceId) {
      return jsonNoStore({ error: 'invoiceId is required.' }, 400)
    }
    const daemonRes = await tryGoDaemon('/api/v1/eisp/qris', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mode: 'create', invoiceId }),
    })
    if (daemonRes) {
      return forwardDaemonJson(daemonRes, 'Failed to create QRIS session.')
    }
    try {
      const state = getLocalEispState(sessionKey)
      const result = createQrisCheckout(state, invoiceId, now)
      return jsonNoStore({ source: 'portable-simulator', ...result })
    } catch (err) {
      return mapEispError(err, 'Failed to create QRIS checkout.')
    }
  }

  if (action === 'qris-resolve') {
    const refId = typeof payload.refId === 'string' ? payload.refId.trim() : ''
    const rawOutcome = typeof payload.outcome === 'string' ? payload.outcome.trim().toUpperCase() : ''
    if (!refId || (rawOutcome !== 'PAID' && rawOutcome !== 'FAILED' && rawOutcome !== 'EXPIRED')) {
      return jsonNoStore({ error: 'Valid refId and outcome (PAID, FAILED, EXPIRED) are required.' }, 400)
    }
    const daemonRes = await tryGoDaemon('/api/v1/eisp/qris', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mode: 'resolve', refId, outcome: rawOutcome }),
    })
    if (daemonRes) {
      return forwardDaemonJson(daemonRes, 'Failed to resolve QRIS session.')
    }
    try {
      const state = getLocalEispState(sessionKey)
      const result = resolveQrisCheckout(state, refId, rawOutcome, now)
      return jsonNoStore({ source: 'portable-simulator', ...result })
    } catch (err) {
      return mapEispError(err, 'Failed to resolve QRIS session.')
    }
  }

  if (action === 'record-cash-payment') {
    const invoiceId = typeof payload.invoiceId === 'string' ? payload.invoiceId.trim() : ''
    const collectedBy = typeof payload.collectedBy === 'string' ? payload.collectedBy.trim() : ''
    if (!invoiceId || !collectedBy) {
      return jsonNoStore({ error: 'invoiceId and collectedBy are required.' }, 400)
    }
    const daemonRes = await tryGoDaemon('/api/v1/eisp/cash/pay', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ invoiceId, collectedBy }),
    })
    if (daemonRes) {
      return forwardDaemonJson(daemonRes, 'Failed to record cash payment.')
    }
    try {
      const state = getLocalEispState(sessionKey)
      const result = recordCashPayment(state, invoiceId, collectedBy, now)
      return jsonNoStore({ source: 'portable-simulator', ...result })
    } catch (err) {
      return mapEispError(err, 'Failed to record cash payment.')
    }
  }

  if (action === 'settle-technician-cash') {
    const technicianName =
      typeof payload.technicianName === 'string' ? payload.technicianName.trim() : ''
    if (!technicianName) {
      return jsonNoStore({ error: 'technicianName is required.' }, 400)
    }
    const daemonRes = await tryGoDaemon('/api/v1/eisp/cash/settle', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ technicianName }),
    })
    if (daemonRes) {
      return forwardDaemonJson(daemonRes, 'Failed to settle technician cash.')
    }
    try {
      const state = getLocalEispState(sessionKey)
      const result = settleTechnicianCash(state, technicianName, now)
      return jsonNoStore({ source: 'portable-simulator', ...result })
    } catch (err) {
      return mapEispError(err, 'Failed to settle technician cash.')
    }
  }

  if (action === 'subscriber-action') {
    const subscriberId = typeof payload.subscriberId === 'string' ? payload.subscriberId.trim() : ''
    const rawJobAction =
      typeof payload.jobAction === 'string' ? payload.jobAction.trim().toUpperCase() : ''
    const executeNow = payload.executeNow !== false
    if (
      !subscriberId ||
      (rawJobAction !== 'ISOLATE' && rawJobAction !== 'RESTORE' && rawJobAction !== 'SYNC_PROFILE')
    ) {
      return jsonNoStore({ error: 'Valid subscriberId and jobAction are required.' }, 400)
    }
    const daemonRes = await tryGoDaemon('/api/v1/eisp/execute', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        mode: 'single',
        subscriberId,
        action: rawJobAction,
        executeNow,
      }),
    })
    if (daemonRes) {
      return forwardDaemonJson(daemonRes, 'Failed to execute router action.')
    }
    try {
      const state = getLocalEispState(sessionKey)
      const result = queueSubscriberAction(
        state,
        subscriberId,
        rawJobAction as EispJobAction,
        executeNow,
        now,
      )
      return jsonNoStore({ source: 'portable-simulator', ...result })
    } catch (err) {
      return mapEispError(err, 'Failed to run router action.')
    }
  }

  if (action === 'preview-isolate-overdue') {
    const daemonRes = await tryGoDaemon('/api/v1/eisp/execute', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mode: 'preview-isolate-overdue' }),
    })
    if (daemonRes) {
      return forwardDaemonJson(daemonRes, 'Failed to preview overdue isolation.')
    }
    const state = getLocalEispState(sessionKey)
    const preview = previewIsolateOverdue(state, now)
    return jsonNoStore({
      source: 'portable-simulator',
      preview,
      snapshot: buildEispSnapshot(state, now),
    })
  }

  if (action === 'isolate-overdue') {
    const executeNow = payload.executeNow === true
    const confirmBatchToken =
      typeof payload.confirmBatchToken === 'string' && payload.confirmBatchToken.trim()
        ? payload.confirmBatchToken.trim()
        : undefined
    const daemonRes = await tryGoDaemon('/api/v1/eisp/execute', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mode: 'isolate-overdue', executeNow, confirmBatchToken }),
    })
    if (daemonRes) {
      return forwardDaemonJson(daemonRes, 'Failed to isolate overdue subscribers.')
    }
    try {
      const state = getLocalEispState(sessionKey)
      const result = isolateAllOverdue(state, executeNow, now, confirmBatchToken)
      return jsonNoStore({ source: 'portable-simulator', ...result })
    } catch (err) {
      return mapEispError(err, 'Failed to isolate overdue subscribers.')
    }
  }

  if (action === 'run-queue') {
    const daemonRes = await tryGoDaemon('/api/v1/eisp/execute', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ mode: 'run-queue' }),
    })
    if (daemonRes && daemonRes.ok) {
      const data = await daemonRes.json()
      return jsonNoStore({ source: 'go-daemon', ...data })
    }
    const state = getLocalEispState(sessionKey)
    const result = executePendingJobs(state, now)
    return jsonNoStore({ source: 'portable-simulator', ...result })
  }

  return jsonNoStore({ error: 'Unsupported E-ISP action.' }, 400)
}
